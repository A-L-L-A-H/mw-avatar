package netflow

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

const (
	// NetFlow v5 header size
	netflowV5HeaderSize = 24
	// NetFlow v5 record size
	netflowV5RecordSize = 48
	// NetFlow v9 header: version, count, sysUptime, unix_secs, sequence, source_id
	netflowV9HeaderSize = 20
	// NetFlow v9 template flowset ID
	templateFlowsetID = 0
	// NetFlow v9 options template flowset ID
	optionsTemplateFlowsetID = 1
	// NetFlow v9 data flowset IDs start from 256
	dataFlowsetIDStart = 256

	// Common NetFlow v9 field types
	fieldInBytes            = 1
	fieldInPackets          = 2
	fieldInProtocol         = 4
	fieldSrcIPv4            = 8
	fieldDstIPv4            = 12
	fieldSrcPort            = 7
	fieldDstPort            = 11
	fieldTCPFlags           = 6
	fieldInputIface         = 10
	fieldOutputIface        = 14
	fieldFlowStartSysUptime = 22
	fieldFlowEndSysUptime   = 21
	fieldSamplingInterval   = 34
	fieldSamplingAlgorithm  = 35
	fieldExporterIPv4       = 32
)

// FlowTemplate holds a NetFlow v9/IPFIX template definition
type FlowTemplate struct {
	TemplateID  uint16
	FieldCount  uint16
	Fields      []TemplateField
	ScopeFields []TemplateField // for options templates
}

type TemplateField struct {
	Type   uint16
	Length uint16
}

// ExporterState tracks template state per exporter
type ExporterState struct {
	Templates map[uint16]*FlowTemplate
	Uptime    uint32 // system uptime when templates were received
}

// NetFlowCollector handles NetFlow v5/v9/IPFIX packet ingestion
type NetFlowCollector struct {
	store        interface{} // will be store.Store at runtime
	routerID     string
	exporters    map[string]*ExporterState // key: exporter IP:port
	exporterIDFn func(net.Addr) string
}

// NewNetFlowCollector creates a new NetFlow collector
func NewNetFlowCollector(routerID string, exporterIDFn func(net.Addr) string) *NetFlowCollector {
	if exporterIDFn == nil {
		exporterIDFn = defaultExporterID
	}
	return &NetFlowCollector{
		routerID:     routerID,
		exporters:    make(map[string]*ExporterState),
		exporterIDFn: exporterIDFn,
	}
}

func defaultExporterID(addr net.Addr) string {
	// Use only the source host: a UDP exporter's ephemeral source port changes between
	// datagrams, while its templates and identity remain tied to the host address.
	host, _, err := net.SplitHostPort(addr.String())
	if err != nil {
		return addr.String()
	}
	return host
}

// SetStore sets the store for persisting flow records
func (c *NetFlowCollector) SetStore(store interface{}) {
	c.store = store
}

// ProcessPacket parses and stores a NetFlow packet
func (c *NetFlowCollector) ProcessPacket(data []byte, addr net.Addr) (int, error) {
	if len(data) < 4 {
		return 0, fmt.Errorf("packet too small for NetFlow header")
	}

	version := binary.BigEndian.Uint16(data[0:2])
	count := binary.BigEndian.Uint16(data[2:4])

	exporterID := c.exporterIDFn(addr)
	exporter, ok := c.exporters[exporterID]
	if !ok {
		exporter = &ExporterState{Templates: make(map[uint16]*FlowTemplate)}
		c.exporters[exporterID] = exporter
	}

	switch version {
	case 5:
		return c.processV5(data, count, exporterID, exporter)
	case 9:
		return c.processV9(data, count, exporterID, exporter)
	case 10: // IPFIX
		return c.processIPFIX(data, count, exporterID, exporter)
	default:
		return 0, fmt.Errorf("unsupported NetFlow version: %d", version)
	}
}

// processV5 handles NetFlow v5 (fixed format)
func (c *NetFlowCollector) processV5(data []byte, count uint16, exporterID string, exporter *ExporterState) (int, error) {
	if len(data) < netflowV5HeaderSize+int(count)*netflowV5RecordSize {
		return 0, fmt.Errorf("v5 packet truncated: need %d bytes, got %d", netflowV5HeaderSize+int(count)*netflowV5RecordSize, len(data))
	}

	// Parse header
	sysUptime := binary.BigEndian.Uint32(data[4:8])
	unixSecs := binary.BigEndian.Uint32(data[8:12])
	unixNsecs := binary.BigEndian.Uint32(data[12:16])
	_ = sysUptime // not used for v5 absolute timestamps
	_ = unixNsecs

	baseTime := time.Unix(int64(unixSecs), 0).UTC()
	records := 0

	offset := netflowV5HeaderSize
	for i := 0; i < int(count); i++ {
		if offset+netflowV5RecordSize > len(data) {
			break
		}
		rec := data[offset : offset+netflowV5RecordSize]
		offset += netflowV5RecordSize

		// NetFlow v5 record layout (RFC 3954 / 48 bytes):
		// src[0:4] dst[4:8] nexthop[8:12] input[12:14] output[14:16]
		// dPkts[16:20] dOctets[20:24] First[24:28] Last[28:32]
		// srcPort[32:34] dstPort[34:36] pad[36] flags[37] proto[38] tos[39]
		// srcAS[40:42] dstAS[42:44] srcMask[44] dstMask[45] pad[46:48]
		srcIP := net.IP(rec[0:4]).String()
		dstIP := net.IP(rec[4:8]).String()
		inputIf := binary.BigEndian.Uint16(rec[12:14])
		outputIf := binary.BigEndian.Uint16(rec[14:16])
		packets := binary.BigEndian.Uint32(rec[16:20])
		bytes_ := binary.BigEndian.Uint32(rec[20:24])
		start := binary.BigEndian.Uint32(rec[24:28])
		end := binary.BigEndian.Uint32(rec[28:32])
		srcPort := binary.BigEndian.Uint16(rec[32:34])
		dstPort := binary.BigEndian.Uint16(rec[34:36])
		tcpFlags := rec[37]
		proto := rec[38]
		// v5 has no explicit sampling interval in the flow record; sampling is
		// exporter configuration. Leave it unset unless configured elsewhere.
		samplingInterval := uint16(0)

		flowStart := baseTime.Add(time.Duration(start) * time.Millisecond)
		flowEnd := baseTime.Add(time.Duration(end) * time.Millisecond)

		fr := model.FlowRecord{
			ID:              fmt.Sprintf("fl-%s-%d-%d-%s-%s-%d-%d-%d", c.routerID, flowStart.UnixMilli(), i, srcIP, dstIP, srcPort, dstPort, proto),
			RouterID:        c.routerID,
			ExporterID:      exporterID,
			TemplateID:      0, // v5 has implicit template
			FlowStart:       flowStart,
			FlowEnd:         flowEnd,
			SrcIP:           srcIP,
			DstIP:           dstIP,
			SrcPort:         int(srcPort),
			DstPort:         int(dstPort),
			Protocol:        int(proto),
			TCPFlags:        int(tcpFlags),
			BytesIn:         int64(bytes_),
			BytesOut:        0, // v5 doesn't distinguish direction
			PacketsIn:       int64(packets),
			PacketsOut:      0,
			InputIface:      int(inputIf),
			OutputIface:     int(outputIf),
			IsSampled:       samplingInterval > 1,
			SamplingRate:    int(samplingInterval),
			ObservationTime: time.Now().UTC(),
			CreatedAt:       time.Now().UTC(),
		}

		c.persistFlowRecord(fr)
		records++
	}

	return records, nil
}

// processV9 handles NetFlow v9
func (c *NetFlowCollector) processV9(data []byte, count uint16, exporterID string, exporter *ExporterState) (int, error) {
	if len(data) < netflowV9HeaderSize {
		return 0, fmt.Errorf("v9 packet too small for header")
	}

	sysUptime := binary.BigEndian.Uint32(data[4:8])
	unixSecs := binary.BigEndian.Uint32(data[8:12])
	_ = count // flow sequences not strictly sequential in v9

	baseTime := time.Unix(int64(unixSecs), 0).UTC()
	exporter.Uptime = sysUptime

	records := 0
	offset := netflowV9HeaderSize

	for offset+4 <= len(data) {
		flowsetID := binary.BigEndian.Uint16(data[offset : offset+2])
		flowsetLen := binary.BigEndian.Uint16(data[offset+2 : offset+4])

		if offset+int(flowsetLen) > len(data) {
			break // truncated
		}

		flowsetData := data[offset : offset+int(flowsetLen)]
		offset += int(flowsetLen)

		switch flowsetID {
		case templateFlowsetID:
			c.parseTemplateFlowset(flowsetData[4:], exporter)
		case optionsTemplateFlowsetID:
			c.parseOptionsTemplateFlowset(flowsetData[4:], exporter)
		default:
			if flowsetID >= dataFlowsetIDStart {
				template, ok := exporter.Templates[flowsetID]
				if !ok {
					continue // template not yet received
				}
				recs := c.parseDataFlowset(flowsetData[4:], template, baseTime, sysUptime, exporterID)
				records += recs
			}
		}
	}

	return records, nil
}

// processIPFIX handles IPFIX (NetFlow v10)
func (c *NetFlowCollector) processIPFIX(data []byte, count uint16, exporterID string, exporter *ExporterState) (int, error) {
	if len(data) < 16 {
		return 0, fmt.Errorf("IPFIX packet too small for header")
	}

	version := binary.BigEndian.Uint16(data[0:2])
	if version != 10 {
		return 0, fmt.Errorf("not an IPFIX packet")
	}
	msgLen := binary.BigEndian.Uint16(data[2:4])
	exportTime := binary.BigEndian.Uint32(data[4:8])
	sequence := binary.BigEndian.Uint32(data[8:12])
	obsDomain := binary.BigEndian.Uint32(data[12:16])
	_ = sequence
	_ = obsDomain

	if int(msgLen) != len(data) {
		return 0, fmt.Errorf("IPFIX message length mismatch: header says %d, got %d", msgLen, len(data))
	}

	baseTime := time.Unix(int64(exportTime), 0).UTC()
	exporter.Uptime = exportTime

	records := 0
	offset := 16

	for offset+4 <= len(data) {
		if offset+4 > len(data) {
			break
		}
		setID := binary.BigEndian.Uint16(data[offset : offset+2])
		setLen := binary.BigEndian.Uint16(data[offset+2 : offset+4])

		if offset+int(setLen) > len(data) {
			break
		}

		setData := data[offset : offset+int(setLen)]
		offset += int(setLen)

		switch setID {
		case 2: // Template Set
			c.parseIPFIXTemplateSet(setData[4:], exporter)
		case 3: // Options Template Set
			c.parseIPFIXOptionsTemplateSet(setData[4:], exporter)
		default:
			if setID >= 256 {
				template, ok := exporter.Templates[setID]
				if !ok {
					continue
				}
				recs := c.parseIPFIXDataSet(setData[4:], template, baseTime, exporterID)
				records += recs
			}
		}
	}

	return records, nil
}

func (c *NetFlowCollector) parseTemplateFlowset(data []byte, exporter *ExporterState) {
	for len(data) >= 4 {
		templateID := binary.BigEndian.Uint16(data[0:2])
		fieldCount := binary.BigEndian.Uint16(data[2:4])
		data = data[4:]

		if len(data) < int(fieldCount)*4 {
			return
		}

		template := &FlowTemplate{
			TemplateID: templateID,
			FieldCount: fieldCount,
			Fields:     make([]TemplateField, fieldCount),
		}

		for i := uint16(0); i < fieldCount; i++ {
			template.Fields[i] = TemplateField{
				Type:   binary.BigEndian.Uint16(data[i*4 : i*4+2]),
				Length: binary.BigEndian.Uint16(data[i*4+2 : i*4+4]),
			}
		}

		exporter.Templates[templateID] = template
		data = data[int(fieldCount)*4:]
	}
}

func (c *NetFlowCollector) parseOptionsTemplateFlowset(data []byte, exporter *ExporterState) {
	for len(data) >= 6 {
		templateID := binary.BigEndian.Uint16(data[0:2])
		fieldCount := binary.BigEndian.Uint16(data[2:4])
		scopeFieldCount := binary.BigEndian.Uint16(data[4:6])
		data = data[6:]

		totalFields := fieldCount + scopeFieldCount
		if len(data) < int(totalFields)*4 {
			return
		}

		template := &FlowTemplate{
			TemplateID:  templateID,
			FieldCount:  fieldCount,
			Fields:      make([]TemplateField, fieldCount),
			ScopeFields: make([]TemplateField, scopeFieldCount),
		}

		offset := 0
		for i := uint16(0); i < scopeFieldCount; i++ {
			template.ScopeFields[i] = TemplateField{
				Type:   binary.BigEndian.Uint16(data[offset : offset+2]),
				Length: binary.BigEndian.Uint16(data[offset+2 : offset+4]),
			}
			offset += 4
		}
		for i := uint16(0); i < fieldCount; i++ {
			template.Fields[i] = TemplateField{
				Type:   binary.BigEndian.Uint16(data[offset : offset+2]),
				Length: binary.BigEndian.Uint16(data[offset+2 : offset+4]),
			}
			offset += 4
		}

		exporter.Templates[templateID] = template
		data = data[int(totalFields)*4:]
	}
}

func (c *NetFlowCollector) parseDataFlowset(data []byte, template *FlowTemplate, baseTime time.Time, sysUptime uint32, exporterID string) int {
	// Calculate record size
	recordSize := 0
	for _, f := range template.Fields {
		recordSize += int(f.Length)
	}
	if recordSize == 0 {
		return 0
	}

	records := 0
	for len(data) >= recordSize {
		rec := data[:recordSize]
		data = data[recordSize:]

		fr := c.decodeRecord(rec, template, baseTime, sysUptime, exporterID)
		if fr != nil {
			c.persistFlowRecord(*fr)
			records++
		}
	}
	return records
}

func (c *NetFlowCollector) decodeRecord(data []byte, template *FlowTemplate, baseTime time.Time, sysUptime uint32, exporterID string) *model.FlowRecord {
	var (
		srcIP, dstIP          string
		srcPort, dstPort      uint16
		proto                 uint8
		tcpFlags              uint8
		inputIf, outputIf     uint16
		bytesIn, bytesOut     uint64
		packetsIn, packetsOut uint64
		flowStart, flowEnd    uint32
		isSampled             bool
		samplingRate          uint32
	)

	offset := 0
	for _, f := range template.Fields {
		if offset+int(f.Length) > len(data) {
			return nil
		}
		val := data[offset : offset+int(f.Length)]
		offset += int(f.Length)

		switch f.Type {
		case fieldSrcIPv4:
			if len(val) >= 4 {
				srcIP = net.IP(val[:4]).String()
			}
		case fieldDstIPv4:
			if len(val) >= 4 {
				dstIP = net.IP(val[:4]).String()
			}
		case fieldSrcPort:
			if len(val) >= 2 {
				srcPort = binary.BigEndian.Uint16(val)
			}
		case fieldDstPort:
			if len(val) >= 2 {
				dstPort = binary.BigEndian.Uint16(val)
			}
		case fieldInProtocol:
			if len(val) >= 1 {
				proto = val[0]
			}
		case fieldTCPFlags:
			if len(val) >= 1 {
				tcpFlags = val[0]
			}
		case fieldInputIface:
			if len(val) >= 2 {
				inputIf = binary.BigEndian.Uint16(val)
			}
		case fieldOutputIface:
			if len(val) >= 2 {
				outputIf = binary.BigEndian.Uint16(val)
			}
		case fieldInBytes:
			switch len(val) {
			case 4:
				bytesIn = uint64(binary.BigEndian.Uint32(val))
			case 8:
				bytesIn = binary.BigEndian.Uint64(val)
			}
		case fieldInPackets:
			switch len(val) {
			case 4:
				packetsIn = uint64(binary.BigEndian.Uint32(val))
			case 8:
				packetsIn = binary.BigEndian.Uint64(val)
			}
		case fieldFlowStartSysUptime:
			if len(val) >= 4 {
				flowStart = binary.BigEndian.Uint32(val)
			}
		case fieldFlowEndSysUptime:
			if len(val) >= 4 {
				flowEnd = binary.BigEndian.Uint32(val)
			}
		case fieldSamplingInterval:
			if len(val) >= 4 {
				samplingRate = binary.BigEndian.Uint32(val)
				isSampled = samplingRate > 1
			}
		}
	}

	// Calculate absolute timestamps from sysUptime
	startTime := baseTime.Add(time.Duration(int64(flowStart)) * time.Millisecond)
	endTime := baseTime.Add(time.Duration(int64(flowEnd)) * time.Millisecond)

	if srcIP == "" || dstIP == "" {
		return nil
	}

	fr := &model.FlowRecord{
		ID:              fmt.Sprintf("fl-%s-%d-%d-%s-%s-%d-%d-%d", c.routerID, template.TemplateID, startTime.UnixMilli(), srcIP, dstIP, srcPort, dstPort, proto),
		RouterID:        c.routerID,
		ExporterID:      exporterID,
		TemplateID:      int(template.TemplateID),
		FlowStart:       startTime,
		FlowEnd:         endTime,
		SrcIP:           srcIP,
		DstIP:           dstIP,
		SrcPort:         int(srcPort),
		DstPort:         int(dstPort),
		Protocol:        int(proto),
		TCPFlags:        int(tcpFlags),
		BytesIn:         int64(bytesIn),
		BytesOut:        int64(bytesOut),
		PacketsIn:       int64(packetsIn),
		PacketsOut:      int64(packetsOut),
		InputIface:      int(inputIf),
		OutputIface:     int(outputIf),
		IsSampled:       isSampled,
		SamplingRate:    int(samplingRate),
		ObservationTime: time.Now().UTC(),
		CreatedAt:       time.Now().UTC(),
	}
	return fr
}

// IPFIX template parsing (simplified - real implementation needs enterprise IDs)
func (c *NetFlowCollector) parseIPFIXTemplateSet(data []byte, exporter *ExporterState) {
	for len(data) >= 6 {
		templateID := binary.BigEndian.Uint16(data[0:2])
		fieldCount := binary.BigEndian.Uint16(data[2:4])
		data = data[4:] // skip vendor ID for now

		if len(data) < int(fieldCount)*4 {
			return
		}

		template := &FlowTemplate{
			TemplateID: templateID,
			FieldCount: fieldCount,
			Fields:     make([]TemplateField, fieldCount),
		}

		for i := uint16(0); i < fieldCount; i++ {
			template.Fields[i] = TemplateField{
				Type:   binary.BigEndian.Uint16(data[i*4 : i*4+2]),
				Length: binary.BigEndian.Uint16(data[i*4+2 : i*4+4]),
			}
		}

		exporter.Templates[templateID] = template
		data = data[int(fieldCount)*4:]
	}
}

func (c *NetFlowCollector) parseIPFIXOptionsTemplateSet(data []byte, exporter *ExporterState) {
	for len(data) >= 8 {
		templateID := binary.BigEndian.Uint16(data[0:2])
		fieldCount := binary.BigEndian.Uint16(data[2:4])
		scopeCount := binary.BigEndian.Uint16(data[4:6])
		data = data[6:] // skip vendor ID

		totalFields := fieldCount + scopeCount
		if len(data) < int(totalFields)*4 {
			return
		}

		template := &FlowTemplate{
			TemplateID:  templateID,
			FieldCount:  fieldCount,
			Fields:      make([]TemplateField, fieldCount),
			ScopeFields: make([]TemplateField, scopeCount),
		}

		offset := 0
		for i := uint16(0); i < scopeCount; i++ {
			template.ScopeFields[i] = TemplateField{
				Type:   binary.BigEndian.Uint16(data[offset : offset+2]),
				Length: binary.BigEndian.Uint16(data[offset+2 : offset+4]),
			}
			offset += 4
		}
		for i := uint16(0); i < fieldCount; i++ {
			template.Fields[i] = TemplateField{
				Type:   binary.BigEndian.Uint16(data[offset : offset+2]),
				Length: binary.BigEndian.Uint16(data[offset+2 : offset+4]),
			}
			offset += 4
		}

		exporter.Templates[templateID] = template
		data = data[int(totalFields)*4:]
	}
}

func (c *NetFlowCollector) parseIPFIXDataSet(data []byte, template *FlowTemplate, baseTime time.Time, exporterID string) int {
	recordSize := 0
	for _, f := range template.Fields {
		recordSize += int(f.Length)
	}
	if recordSize == 0 {
		return 0
	}

	records := 0
	for len(data) >= recordSize {
		rec := data[:recordSize]
		data = data[recordSize:]

		fr := c.decodeRecord(rec, template, baseTime, 0, exporterID)
		if fr != nil {
			c.persistFlowRecord(*fr)
			records++
		}
	}
	return records
}

func (c *NetFlowCollector) persistFlowRecord(fr model.FlowRecord) {
	if c.store != nil {
		// Type assertion to Store interface
		if s, ok := c.store.(interface{ UpsertFlowRecords([]model.FlowRecord) int }); ok {
			s.UpsertFlowRecords([]model.FlowRecord{fr})
		}
	}
}

// NetFlowListener creates a UDP listener for NetFlow packets
func NetFlowListener(addr string, handler func([]byte, net.Addr) (int, error)) error {
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		return fmt.Errorf("listen packet: %w", err)
	}
	defer pc.Close()

	buf := make([]byte, 65536)
	for {
		n, remoteAddr, err := pc.ReadFrom(buf)
		if err != nil {
			if err == io.EOF {
				continue
			}
			return fmt.Errorf("read from: %w", err)
		}
		if n > 0 {
			handler(buf[:n], remoteAddr)
		}
	}
}

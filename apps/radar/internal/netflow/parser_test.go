package netflow

import (
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

func TestParseNetFlowV5(t *testing.T) {
	col := NewNetFlowCollector("rtr-test", func(addr net.Addr) string { return "192.0.2.1:12345" })
	var stored []model.FlowRecord
	col.SetStore(&mockFlowStore{onUpsert: func(r []model.FlowRecord) int {
		stored = append(stored, r...)
		return len(r)
	}})

	now := uint32(time.Now().Unix())
	packet := make([]byte, netflowV5HeaderSize+netflowV5RecordSize)
	binary.BigEndian.PutUint16(packet[0:2], 5)
	binary.BigEndian.PutUint16(packet[2:4], 1)
	binary.BigEndian.PutUint32(packet[4:8], 1000) // sysUptime
	binary.BigEndian.PutUint32(packet[8:12], now)

	off := netflowV5HeaderSize
	copy(packet[off:off+4], net.IPv4(192, 168, 1, 10).To4())
	copy(packet[off+4:off+8], net.IPv4(8, 8, 8, 8).To4())
	binary.BigEndian.PutUint32(packet[off+16:off+20], 5)   // packets
	binary.BigEndian.PutUint32(packet[off+20:off+24], 500) // bytes
	binary.BigEndian.PutUint32(packet[off+24:off+28], 0)
	binary.BigEndian.PutUint32(packet[off+28:off+32], 1000)
	binary.BigEndian.PutUint16(packet[off+32:off+34], 12345)
	binary.BigEndian.PutUint16(packet[off+34:off+36], 443)
	packet[off+38] = 6 // TCP

	n, err := col.ProcessPacket(packet, &net.UDPAddr{IP: net.ParseIP("192.0.2.1"), Port: 12345})
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1 record, got %d", n)
	}
	if len(stored) != 1 {
		t.Fatalf("expected 1 stored record, got %d", len(stored))
	}
	r := stored[0]
	if r.SrcIP != "192.168.1.10" || r.DstIP != "8.8.8.8" {
		t.Errorf("wrong IPs: %s -> %s", r.SrcIP, r.DstIP)
	}
	if r.BytesIn != 500 || r.PacketsIn != 5 {
		t.Errorf("wrong counters: bytes=%d packets=%d", r.BytesIn, r.PacketsIn)
	}
	if r.Protocol != 6 || r.SrcPort != 12345 || r.DstPort != 443 {
		t.Errorf("wrong protocol/ports: %d %d->%d", r.Protocol, r.SrcPort, r.DstPort)
	}
}

func TestParseNetFlowV9TemplateAndData(t *testing.T) {
	col := NewNetFlowCollector("rtr-test", func(addr net.Addr) string { return "192.0.2.1:12345" })
	var stored []model.FlowRecord
	col.SetStore(&mockFlowStore{onUpsert: func(r []model.FlowRecord) int {
		stored = append(stored, r...)
		return len(r)
	}})

	now := uint32(time.Now().Unix())
	// v9 header (8 bytes) + template flowset + data flowset
	templateFields := []TemplateField{
		{Type: fieldSrcIPv4, Length: 4},
		{Type: fieldDstIPv4, Length: 4},
		{Type: fieldSrcPort, Length: 2},
		{Type: fieldDstPort, Length: 2},
		{Type: fieldInProtocol, Length: 1},
		{Type: fieldInBytes, Length: 4},
		{Type: fieldInPackets, Length: 4},
		{Type: fieldFlowStartSysUptime, Length: 4},
		{Type: fieldFlowEndSysUptime, Length: 4},
	}
	templateLen := 8 + len(templateFields)*4
	templateFlowset := make([]byte, templateLen)
	binary.BigEndian.PutUint16(templateFlowset[0:2], templateFlowsetID)
	binary.BigEndian.PutUint16(templateFlowset[2:4], uint16(templateLen))
	binary.BigEndian.PutUint16(templateFlowset[4:6], 256) // template ID
	binary.BigEndian.PutUint16(templateFlowset[6:8], uint16(len(templateFields)))
	for i, f := range templateFields {
		binary.BigEndian.PutUint16(templateFlowset[8+i*4:10+i*4], f.Type)
		binary.BigEndian.PutUint16(templateFlowset[10+i*4:12+i*4], f.Length)
	}

	recordSize := 4 + 4 + 2 + 2 + 1 + 4 + 4 + 4 + 4 // 29
	dataFlowset := make([]byte, 4+recordSize)
	binary.BigEndian.PutUint16(dataFlowset[0:2], 256)
	binary.BigEndian.PutUint16(dataFlowset[2:4], uint16(len(dataFlowset)))
	off := 4
	copy(dataFlowset[off:off+4], net.IPv4(10, 0, 0, 1).To4())
	off += 4
	copy(dataFlowset[off:off+4], net.IPv4(10, 0, 0, 2).To4())
	off += 4
	binary.BigEndian.PutUint16(dataFlowset[off:off+2], 1234)
	off += 2
	binary.BigEndian.PutUint16(dataFlowset[off:off+2], 80)
	off += 2
	dataFlowset[off] = 6
	off++
	binary.BigEndian.PutUint32(dataFlowset[off:off+4], 1024)
	off += 4
	binary.BigEndian.PutUint32(dataFlowset[off:off+4], 7)
	off += 4
	binary.BigEndian.PutUint32(dataFlowset[off:off+4], 0)
	off += 4
	binary.BigEndian.PutUint32(dataFlowset[off:off+4], 1000)

	packet := make([]byte, netflowV9HeaderSize+len(templateFlowset)+len(dataFlowset))
	binary.BigEndian.PutUint16(packet[0:2], 9)
	binary.BigEndian.PutUint16(packet[2:4], 1)
	binary.BigEndian.PutUint32(packet[4:8], 1000)
	binary.BigEndian.PutUint32(packet[8:12], now)
	binary.BigEndian.PutUint32(packet[12:16], 1)
	binary.BigEndian.PutUint32(packet[16:20], 0)
	copy(packet[netflowV9HeaderSize:], templateFlowset)
	copy(packet[netflowV9HeaderSize+len(templateFlowset):], dataFlowset)

	n, err := col.ProcessPacket(packet, &net.UDPAddr{IP: net.ParseIP("192.0.2.1"), Port: 12345})
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1 record, got %d", n)
	}
	if len(stored) != 1 {
		t.Fatalf("expected 1 stored record, got %d", len(stored))
	}
	r := stored[0]
	if r.TemplateID != 256 {
		t.Errorf("expected template ID 256, got %d", r.TemplateID)
	}
	if r.BytesIn != 1024 || r.PacketsIn != 7 {
		t.Errorf("wrong counters: bytes=%d packets=%d", r.BytesIn, r.PacketsIn)
	}
}

func TestParseIPFIX(t *testing.T) {
	col := NewNetFlowCollector("rtr-test", func(addr net.Addr) string { return "192.0.2.1:12345" })
	var stored []model.FlowRecord
	col.SetStore(&mockFlowStore{onUpsert: func(r []model.FlowRecord) int {
		stored = append(stored, r...)
		return len(r)
	}})

	templateFields := []TemplateField{
		{Type: fieldSrcIPv4, Length: 4},
		{Type: fieldDstIPv4, Length: 4},
		{Type: fieldSrcPort, Length: 2},
		{Type: fieldDstPort, Length: 2},
		{Type: fieldInProtocol, Length: 1},
		{Type: fieldInBytes, Length: 8},
		{Type: fieldInPackets, Length: 8},
	}
	templateLen := 8 + len(templateFields)*4 // set header + 4-byte template header (ID + field count)
	templateSet := make([]byte, templateLen)
	binary.BigEndian.PutUint16(templateSet[0:2], 2) // Template Set
	binary.BigEndian.PutUint16(templateSet[2:4], uint16(templateLen))
	binary.BigEndian.PutUint16(templateSet[4:6], 256)
	binary.BigEndian.PutUint16(templateSet[6:8], uint16(len(templateFields)))
	for i, f := range templateFields {
		binary.BigEndian.PutUint16(templateSet[8+i*4:10+i*4], f.Type)
		binary.BigEndian.PutUint16(templateSet[10+i*4:12+i*4], f.Length)
	}

	recordSize := 4 + 4 + 2 + 2 + 1 + 8 + 8 // 29
	dataSet := make([]byte, 4+recordSize)
	binary.BigEndian.PutUint16(dataSet[0:2], 256)
	binary.BigEndian.PutUint16(dataSet[2:4], uint16(len(dataSet)))
	off := 4
	copy(dataSet[off:off+4], net.IPv4(192, 168, 1, 1).To4())
	off += 4
	copy(dataSet[off:off+4], net.IPv4(8, 8, 4, 4).To4())
	off += 4
	binary.BigEndian.PutUint16(dataSet[off:off+2], 54321)
	off += 2
	binary.BigEndian.PutUint16(dataSet[off:off+2], 53)
	off += 2
	dataSet[off] = 17 // UDP
	off++
	binary.BigEndian.PutUint64(dataSet[off:off+8], 9999)
	off += 8
	binary.BigEndian.PutUint64(dataSet[off:off+8], 3)

	msgLen := 16 + len(templateSet) + len(dataSet)
	packet := make([]byte, msgLen)
	binary.BigEndian.PutUint16(packet[0:2], 10)
	binary.BigEndian.PutUint16(packet[2:4], uint16(msgLen))
	binary.BigEndian.PutUint32(packet[4:8], uint32(time.Now().Unix()))
	binary.BigEndian.PutUint32(packet[8:12], 1)
	binary.BigEndian.PutUint32(packet[12:16], 0)
	copy(packet[16:], templateSet)
	copy(packet[16+len(templateSet):], dataSet)

	n, err := col.ProcessPacket(packet, &net.UDPAddr{IP: net.ParseIP("192.0.2.1"), Port: 12345})
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1 record, got %d", n)
	}
	if len(stored) != 1 {
		t.Fatalf("expected 1 stored record, got %d", len(stored))
	}
	r := stored[0]
	if r.BytesIn != 9999 || r.PacketsIn != 3 || r.Protocol != 17 {
		t.Errorf("wrong values: bytes=%d packets=%d proto=%d", r.BytesIn, r.PacketsIn, r.Protocol)
	}
}

func TestRejectUnsupportedVersion(t *testing.T) {
	col := NewNetFlowCollector("rtr-test", nil)
	packet := []byte{0, 1, 0, 0}
	if _, err := col.ProcessPacket(packet, &net.UDPAddr{IP: net.ParseIP("192.0.2.1"), Port: 12345}); err == nil {
		t.Fatal("expected error for unsupported version")
	}
}

type mockFlowStore struct {
	onUpsert func([]model.FlowRecord) int
}

func (m *mockFlowStore) UpsertFlowRecords(records []model.FlowRecord) int {
	if m.onUpsert != nil {
		return m.onUpsert(records)
	}
	return len(records)
}

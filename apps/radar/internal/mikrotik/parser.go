package mikrotik

import (
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/classifier"
	"github.com/avatar-workshop/radar/internal/model"
)

var (
	reDNSQuery    = regexp.MustCompile(`(?i)query\s+from\s+([0-9]{1,3}(?:\.[0-9]{1,3}){3})(?::\d+)?[:\s]+(?:#\d+\s+)?([a-zA-Z0-9.-]+\.[a-zA-Z]{2,})\.?`)
	reKVSource    = regexp.MustCompile(`(?i)(?:src|ip)=([0-9]{1,3}(?:\.[0-9]{1,3}){3})`)
	reKVDomain    = regexp.MustCompile(`(?i)(?:domain|host|qname)=([a-zA-Z0-9.-]+\.[a-zA-Z]{2,})\.?`)
	reKVRx        = regexp.MustCompile(`(?i)(?:rx|bytes_in|len)=(\d+)`)
	reKVTx        = regexp.MustCompile(`(?i)(?:tx|bytes_out)=(\d+)`)
	reDHCPAssign  = regexp.MustCompile(`(?i)assigned\s+([0-9]{1,3}(?:\.[0-9]{1,3}){3})\s+(?:for|to)\s+([0-9A-Fa-f]{2}(?::[0-9A-Fa-f]{2}){5})(?:\s+([a-zA-Z0-9._-]+))?`)
	reFirewallLog = regexp.MustCompile(`(?i)proto\s+(TCP|UDP).*?([0-9]{1,3}(?:\.[0-9]{1,3}){3}):\d+->([0-9]{1,3}(?:\.[0-9]{1,3}){3}):(\d+)`)
)

// ParsedBatch contains observations and discovered DHCP devices from raw MikroTik logs.
type ParsedBatch struct {
	Observations []model.Observation
	Devices      []model.Device
	Skipped      int
	Warnings     []string
}

// ParseLines parses raw MikroTik RouterOS syslog, DNS, DHCP, or CSV lines into structured signals.
func ParseLines(raw string, routerName string, now time.Time) ParsedBatch {
	if strings.TrimSpace(routerName) == "" {
		routerName = "mikrotik-core"
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	batch := ParsedBatch{}
	lines := strings.Split(raw, "\n")
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// 1. DHCP lease assignment line
		if m := reDHCPAssign.FindStringSubmatch(trimmed); len(m) >= 3 {
			ip := m[1]
			mac := strings.ToUpper(m[2])
			host := ""
			if len(m) >= 4 {
				host = strings.TrimSpace(m[3])
			}
			if net.ParseIP(ip) == nil {
				batch.Skipped++
				continue
			}
			label := host
			if label == "" {
				label = "Device " + ip
			}
			batch.Devices = append(batch.Devices, model.Device{
				ID:           DeviceIDFromIP(ip),
				IP:           ip,
				MAC:          mac,
				Hostname:     host,
				Label:        label,
				Owner:        "Unassigned",
				Group:        "LAN",
				Interface:    "bridge-local",
				LastSeen:     now,
				RouterSource: routerName,
			})
			continue
		}

		// 2. MikroTik DNS query line
		if m := reDNSQuery.FindStringSubmatch(trimmed); len(m) == 3 {
			ip := m[1]
			domain := classifier.NormalizeDomain(m[2])
			if net.ParseIP(ip) == nil || domain == "" {
				batch.Skipped++
				continue
			}
			cls := classifier.Classify(domain)
			rx, tx := extractBytes(trimmed, 64_000, 12_000)
			batch.Observations = append(batch.Observations, model.Observation{
				ID:          fmt.Sprintf("obs-%d-%d", now.UnixMilli(), idx+1),
				Timestamp:   now.Add(-time.Duration(idx) * time.Second),
				SourceIP:    ip,
				DeviceID:    DeviceIDFromIP(ip),
				DeviceLabel: ip,
				Domain:      domain,
				Category:    cls.Category,
				MatchedRule: cls.MatchedRule,
				Protocol:    "DNS",
				Port:        53,
				RxBytes:     rx,
				TxBytes:     tx,
				SignalType:  "dns",
				Router:      routerName,
			})
			continue
		}

		// 3. Key-value syslog / firewall line with src/domain
		srcMatch := reKVSource.FindStringSubmatch(trimmed)
		domMatch := reKVDomain.FindStringSubmatch(trimmed)
		fwMatch := reFirewallLog.FindStringSubmatch(trimmed)
		if len(srcMatch) == 2 && len(domMatch) == 2 {
			ip := srcMatch[1]
			domain := classifier.NormalizeDomain(domMatch[1])
			if net.ParseIP(ip) == nil || domain == "" {
				batch.Skipped++
				continue
			}
			cls := classifier.Classify(domain)
			rx, tx := extractBytes(trimmed, 320_000, 48_000)
			proto := "HTTPS"
			port := 443
			if len(fwMatch) == 5 {
				proto = strings.ToUpper(fwMatch[1])
				if p, err := strconv.Atoi(fwMatch[4]); err == nil {
					port = p
				}
			}
			batch.Observations = append(batch.Observations, model.Observation{
				ID:          fmt.Sprintf("obs-%d-%d", now.UnixMilli(), idx+1),
				Timestamp:   now.Add(-time.Duration(idx) * time.Second),
				SourceIP:    ip,
				DeviceID:    DeviceIDFromIP(ip),
				DeviceLabel: ip,
				Domain:      domain,
				Category:    cls.Category,
				MatchedRule: cls.MatchedRule,
				Protocol:    proto,
				Port:        port,
				RxBytes:     rx,
				TxBytes:     tx,
				SignalType:  "mikrotik-syslog",
				Router:      routerName,
			})
			continue
		}

		// 4. Firewall line without explicit domain (record destination IP metadata)
		if len(fwMatch) == 5 {
			srcIP := fwMatch[2]
			dstIP := fwMatch[3]
			port, _ := strconv.Atoi(fwMatch[4])
			if net.ParseIP(srcIP) == nil || net.ParseIP(dstIP) == nil {
				batch.Skipped++
				continue
			}
			rx, tx := extractBytes(trimmed, 24_000, 8_000)
			batch.Observations = append(batch.Observations, model.Observation{
				ID:          fmt.Sprintf("obs-%d-%d", now.UnixMilli(), idx+1),
				Timestamp:   now.Add(-time.Duration(idx) * time.Second),
				SourceIP:    srcIP,
				DeviceID:    DeviceIDFromIP(srcIP),
				DeviceLabel: srcIP,
				Domain:      dstIP,
				Category:    "Unclassified",
				MatchedRule: "ip-metadata",
				Protocol:    strings.ToUpper(fwMatch[1]),
				Port:        port,
				RxBytes:     rx,
				TxBytes:     tx,
				SignalType:  "connection",
				Router:      routerName,
			})
			continue
		}

		// 5. Simple CSV fallback: source_ip,domain[,rx_bytes[,tx_bytes]]
		parts := strings.Split(trimmed, ",")
		if len(parts) >= 2 {
			ip := strings.TrimSpace(parts[0])
			domain := classifier.NormalizeDomain(parts[1])
			if net.ParseIP(ip) != nil && domain != "" && strings.Contains(domain, ".") {
				var rx int64 = 128_000
				var tx int64 = 24_000
				if len(parts) >= 3 {
					if v, err := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64); err == nil && v >= 0 {
						rx = v
					}
				}
				if len(parts) >= 4 {
					if v, err := strconv.ParseInt(strings.TrimSpace(parts[3]), 10, 64); err == nil && v >= 0 {
						tx = v
					}
				}
				cls := classifier.Classify(domain)
				batch.Observations = append(batch.Observations, model.Observation{
					ID:          fmt.Sprintf("obs-%d-%d", now.UnixMilli(), idx+1),
					Timestamp:   now.Add(-time.Duration(idx) * time.Second),
					SourceIP:    ip,
					DeviceID:    DeviceIDFromIP(ip),
					DeviceLabel: ip,
					Domain:      domain,
					Category:    cls.Category,
					MatchedRule: cls.MatchedRule,
					Protocol:    "DNS",
					Port:        53,
					RxBytes:     rx,
					TxBytes:     tx,
					SignalType:  "dns",
					Router:      routerName,
				})
				continue
			}
		}

		batch.Skipped++
		if len(batch.Warnings) < 5 {
			batch.Warnings = append(batch.Warnings, fmt.Sprintf("line %d did not match MikroTik DNS/DHCP/firewall or CSV syntax", idx+1))
		}
	}

	return batch
}

// DeviceIDFromIP produces a deterministic identifier from an IPv4/IPv6 string.
func DeviceIDFromIP(ip string) string {
	clean := strings.NewReplacer(".", "-", ":", "-").Replace(strings.TrimSpace(ip))
	return "dev-" + clean
}

func extractBytes(line string, defaultRx, defaultTx int64) (int64, int64) {
	rx := defaultRx
	tx := defaultTx
	if m := reKVRx.FindStringSubmatch(line); len(m) == 2 {
		if v, err := strconv.ParseInt(m[1], 10, 64); err == nil && v >= 0 {
			rx = v
		}
	}
	if m := reKVTx.FindStringSubmatch(line); len(m) == 2 {
		if v, err := strconv.ParseInt(m[1], 10, 64); err == nil && v >= 0 {
			tx = v
		}
	}
	return rx, tx
}

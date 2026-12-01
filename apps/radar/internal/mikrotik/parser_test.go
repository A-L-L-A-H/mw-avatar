package mikrotik

import (
	"testing"
	"time"
)

func TestParseLines(t *testing.T) {
	sample := `
# MikroTik RouterOS sample logs
dns,packet query from 192.168.88.14: #9921 api.github.com. A
dhcp,info defconf assigned 192.168.88.42 for AA:BB:CC:11:22:33 workshop-laptop
2026-12-01T09:15:00Z router-hq src=192.168.88.21 domain=rr1.googlevideo.com rx=18432000 tx=420000
192.168.88.14,docs.google.com,512000,64000
malformed line without metadata
`
	fixed := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	batch := ParseLines(sample, "rb5009-hq", fixed)

	if len(batch.Devices) != 1 {
		t.Fatalf("expected 1 parsed DHCP device, got %d", len(batch.Devices))
	}
	if batch.Devices[0].Hostname != "workshop-laptop" || batch.Devices[0].MAC != "AA:BB:CC:11:22:33" {
		t.Errorf("unexpected DHCP device fields: %+v", batch.Devices[0])
	}

	if len(batch.Observations) != 3 {
		t.Fatalf("expected 3 parsed observations, got %d", len(batch.Observations))
	}
	if batch.Observations[0].Category != "Dev & Cloud" {
		t.Errorf("expected Dev & Cloud for api.github.com, got %s", batch.Observations[0].Category)
	}
	if batch.Observations[1].Category != "Streaming" || batch.Observations[1].RxBytes != 18432000 {
		t.Errorf("unexpected KV syslog observation: %+v", batch.Observations[1])
	}
	if batch.Observations[2].Category != "Productivity" {
		t.Errorf("expected Productivity for docs.google.com, got %s", batch.Observations[2].Category)
	}
	if batch.Skipped != 1 {
		t.Errorf("expected 1 skipped malformed line, got %d", batch.Skipped)
	}
}

package store

import (
	"fmt"
	"time"

	"github.com/avatar-workshop/radar/internal/classifier"
	"github.com/avatar-workshop/radar/internal/model"
)

// DefaultSeed generates realistic deterministic MikroTik workshop telemetry so
// RADAR can be evaluated offline before connecting a live router.
func DefaultSeed(anchor time.Time) ([]model.Device, []model.Observation) {
	if anchor.IsZero() {
		anchor = time.Now().UTC()
	}

	devices := []model.Device{
		{
			ID:           "dev-192-168-88-14",
			IP:           "192.168.88.14",
			MAC:          "D4:3D:7E:91:0A:14",
			Hostname:     "thinkpad-reza",
			Label:        "Reza ThinkPad X1",
			Owner:        "Reza",
			Group:        "Engineering",
			Interface:    "vlan10-work",
			LastSeen:     anchor.Add(-2 * time.Minute),
			RouterSource: "rb5009-workshop",
		},
		{
			ID:           "dev-192-168-88-21",
			IP:           "192.168.88.21",
			MAC:          "A8:51:AB:4C:22:19",
			Hostname:     "mbp-studio",
			Label:        "Studio MacBook Pro",
			Owner:        "Nadia",
			Group:        "Design",
			Interface:    "vlan10-work",
			LastSeen:     anchor.Add(-4 * time.Minute),
			RouterSource: "rb5009-workshop",
		},
		{
			ID:           "dev-192-168-88-33",
			IP:           "192.168.88.33",
			MAC:          "DC:A6:32:77:B1:08",
			Hostname:     "proxmox-node01",
			Label:        "Proxmox Lab Node 01",
			Owner:        "Infra",
			Group:        "Servers",
			Interface:    "vlan20-lab",
			LastSeen:     anchor.Add(-1 * time.Minute),
			RouterSource: "rb5009-workshop",
		},
		{
			ID:           "dev-192-168-88-47",
			IP:           "192.168.88.47",
			MAC:          "7C:2E:BD:55:90:E2",
			Hostname:     "apple-tv-lounge",
			Label:        "Workshop Lounge TV",
			Owner:        "Shared",
			Group:        "Media",
			Interface:    "vlan30-guest",
			LastSeen:     anchor.Add(-7 * time.Minute),
			RouterSource: "rb5009-workshop",
		},
		{
			ID:           "dev-192-168-88-58",
			IP:           "192.168.88.58",
			MAC:          "48:A9:8A:10:64:CC",
			Hostname:     "pixel-field",
			Label:        "Field Phone",
			Owner:        "Dika",
			Group:        "Mobile",
			Interface:    "wifi-workshop",
			LastSeen:     anchor.Add(-9 * time.Minute),
			RouterSource: "rb5009-workshop",
		},
	}

	type seedRow struct {
		devIdx     int
		domain     string
		proto      string
		port       int
		rxBytes    int64
		txBytes    int64
		hoursAgo   int
		minutesAgo int
	}

	rows := []seedRow{
		{0, "api.github.com", "HTTPS", 443, 14_800_000, 3_420_000, 0, 6},
		{0, "proxy.golang.org", "HTTPS", 443, 42_600_000, 1_120_000, 0, 14},
		{2, "registry-1.docker.io", "HTTPS", 443, 186_400_000, 4_200_000, 1, 5},
		{1, "www.figma.com", "HTTPS", 443, 64_200_000, 18_900_000, 1, 22},
		{3, "rr2---sn.googlevideo.com", "QUIC", 443, 318_500_000, 6_100_000, 2, 11},
		{4, "graph.instagram.com", "HTTPS", 443, 48_900_000, 8_400_000, 2, 35},
		{4, "g.whatsapp.net", "TCP", 5222, 12_400_000, 9_800_000, 3, 8},
		{1, "docs.google.com", "HTTPS", 443, 21_500_000, 7_300_000, 3, 29},
		{0, "download.mikrotik.com", "HTTPS", 443, 76_800_000, 920_000, 4, 15},
		{3, "nflxvideo.net", "HTTPS", 443, 245_000_000, 4_900_000, 4, 48},
		{2, "api.cloudflare.com", "HTTPS", 443, 9_600_000, 2_850_000, 5, 19},
		{4, "doubleclick.net", "HTTPS", 443, 6_400_000, 1_900_000, 5, 42},
		{1, "audio-ak.spotify.com", "HTTPS", 443, 54_100_000, 1_400_000, 6, 12},
		{0, "nas.lan", "TCP", 445, 92_300_000, 44_100_000, 6, 39},
		{2, "events.data.microsoft.com", "HTTPS", 443, 3_800_000, 1_250_000, 7, 17},
		{4, "v16.tiktokcdn.com", "HTTPS", 443, 112_700_000, 5_600_000, 7, 44},
		{0, "discord.com", "HTTPS", 443, 18_400_000, 6_200_000, 8, 9},
		{1, "api.notion.so", "HTTPS", 443, 15_200_000, 4_800_000, 9, 25},
		{3, "steamcontent.com", "HTTPS", 443, 142_000_000, 2_300_000, 10, 18},
		{2, "deb.debian.org", "HTTP", 80, 88_900_000, 1_100_000, 11, 31},
	}

	observations := make([]model.Observation, 0, len(rows))
	for i, r := range rows {
		dev := devices[r.devIdx]
		cls := classifier.Classify(r.domain)
		ts := anchor.Add(-time.Duration(r.hoursAgo)*time.Hour - time.Duration(r.minutesAgo)*time.Minute)
		observations = append(observations, model.Observation{
			ID:          fmt.Sprintf("seed-%03d", i+1),
			Timestamp:   ts,
			SourceIP:    dev.IP,
			DeviceID:    dev.ID,
			DeviceLabel: dev.Label,
			Domain:      cls.Normalized,
			Category:    cls.Category,
			MatchedRule: cls.MatchedRule,
			Protocol:    r.proto,
			Port:        r.port,
			RxBytes:     r.rxBytes,
			TxBytes:     r.txBytes,
			SignalType:  "dns",
			Router:      dev.RouterSource,
		})
	}

	return devices, observations
}

package syslog

import (
	"strings"
	"testing"
	"time"
)

func TestParseRFC5424(t *testing.T) {
	received := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	line := `<165>1 2026-12-03T07:59:59.123Z chr-lab sshd 1234 ID47 [exampleSDID@32473 iut="3"] Accepted password=secret123 for admin`
	event, err := ParseMessage(line, received)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if event.Facility != 20 || event.Severity != 5 {
		t.Fatalf("wrong pri: facility=%d severity=%d", event.Facility, event.Severity)
	}
	if event.Hostname != "chr-lab" || event.AppName != "sshd" {
		t.Fatalf("wrong source: host=%q app=%q", event.Hostname, event.AppName)
	}
	if event.Timestamp.UTC().Format(time.RFC3339Nano) != "2026-12-03T07:59:59.123Z" {
		t.Fatalf("wrong timestamp: %s", event.Timestamp.Format(time.RFC3339Nano))
	}
	if strings.Contains(event.Message, "secret123") || !strings.Contains(event.Message, "[REDACTED]") {
		t.Fatalf("credential not redacted: %q", event.Message)
	}
}

func TestParseRFC3164(t *testing.T) {
	received := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	line := `<34>Dec  3 07:59:59 chr-lab kernel: link up`
	event, err := ParseMessage(line, received)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if event.Facility != 4 || event.Severity != 2 {
		t.Fatalf("wrong pri: facility=%d severity=%d", event.Facility, event.Severity)
	}
	if event.AppName != "kernel" || event.Hostname != "chr-lab" {
		t.Fatalf("wrong source: host=%q app=%q", event.Hostname, event.AppName)
	}
	if event.Message != "link up" {
		t.Fatalf("wrong message: %q", event.Message)
	}
	if event.Timestamp.Year() != 2026 {
		t.Fatalf("wrong inferred year: %s", event.Timestamp.Format(time.RFC3339))
	}
}

func TestParseRejectsInvalid(t *testing.T) {
	for _, line := range []string{"", "no priority", "<abc>test", "<999>test"} {
		if _, err := ParseMessage(line, time.Now()); err == nil {
			t.Fatalf("expected error for %q", line)
		}
	}
}

func TestParseTruncatesMessage(t *testing.T) {
	line := `<13>1 2026-12-03T07:00:00Z host app 1 ID - ` + strings.Repeat("x", 1000)
	event, err := ParseMessage(line, time.Now())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(event.Message) != maxMessageLength {
		t.Fatalf("message length = %d, want %d", len(event.Message), maxMessageLength)
	}
}

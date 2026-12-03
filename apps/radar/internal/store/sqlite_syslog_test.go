package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// AV-024 — syslog events are minimized metadata, persist, filter by severity and window,
// and respect per-router retention.

func newSyslogTestStore(t *testing.T) *SQLiteStore {
	t.Helper()
	t.Setenv(EncryptionKeyEnv, "")
	st, err := NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestSyslogEventsRoundTrip(t *testing.T) {
	st := newSyslogTestStore(t)

	now := time.Now().UTC().Truncate(time.Second)
	events := []model.SyslogEvent{
		{ID: "e1", RouterID: "rtr-a", SourceIP: "192.0.2.1", Facility: 4, Severity: 2,
			Timestamp: now.Add(-2 * time.Minute), Hostname: "chr", AppName: "kernel",
			Message: "link up", ReceivedAt: now, CreatedAt: now},
		{ID: "e2", RouterID: "rtr-a", SourceIP: "192.0.2.1", Facility: 4, Severity: 6,
			Timestamp: now.Add(-time.Minute), AppName: "sshd", Message: "login ok",
			ReceivedAt: now, CreatedAt: now},
		{ID: "e3", RouterID: "rtr-b", SourceIP: "192.0.2.2", Facility: 3, Severity: 2,
			Timestamp: now, Message: "other router", ReceivedAt: now, CreatedAt: now},
	}
	if stored := st.UpsertSyslogEvents(events); stored != 3 {
		t.Fatalf("stored = %d, want 3", stored)
	}

	all, err := st.GetSyslogEvents("rtr-a", nil, 50)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("rtr-a events = %d, want 2", len(all))
	}
	// Newest first.
	if all[0].ID != "e2" {
		t.Fatalf("ordering wrong, first = %q", all[0].ID)
	}
	if all[1].Hostname != "chr" || all[1].AppName != "kernel" {
		t.Fatalf("nullable columns lost: %+v", all[1])
	}

	severity := 2
	filtered, err := st.GetSyslogEvents("rtr-a", &severity, 50)
	if err != nil {
		t.Fatalf("get filtered: %v", err)
	}
	if len(filtered) != 1 || filtered[0].ID != "e1" {
		t.Fatalf("severity filter wrong: %+v", filtered)
	}

	// Duplicate ID must update, not duplicate.
	if stored := st.UpsertSyslogEvents([]model.SyslogEvent{{
		ID: "e1", RouterID: "rtr-a", SourceIP: "192.0.2.1", Facility: 4, Severity: 3,
		Timestamp: now, Message: "updated", ReceivedAt: now, CreatedAt: now,
	}}); stored != 1 {
		t.Fatalf("upsert = %d, want 1", stored)
	}
	after, err := st.GetSyslogEvents("rtr-a", nil, 50)
	if err != nil {
		t.Fatalf("get after upsert: %v", err)
	}
	if len(after) != 2 {
		t.Fatalf("duplicate inserted: %d", len(after))
	}
}

func TestSyslogEventsTimeWindowAndRetention(t *testing.T) {
	st := newSyslogTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)

	st.UpsertSyslogEvents([]model.SyslogEvent{
		{ID: "old", RouterID: "rtr-a", SourceIP: "192.0.2.1", Severity: 6,
			Timestamp: now.Add(-48 * time.Hour), Message: "old", ReceivedAt: now, CreatedAt: now},
		{ID: "new", RouterID: "rtr-a", SourceIP: "192.0.2.1", Severity: 6,
			Timestamp: now, Message: "new", ReceivedAt: now, CreatedAt: now},
	})

	inWindow, err := st.GetSyslogEventsByTime("rtr-a", now.Add(-time.Hour), now.Add(time.Hour), nil, 50)
	if err != nil {
		t.Fatalf("window query: %v", err)
	}
	if len(inWindow) != 1 || inWindow[0].ID != "new" {
		t.Fatalf("window wrong: %+v", inWindow)
	}

	if deleted := st.DeleteSyslogEventsBefore("rtr-a", now.Add(-24*time.Hour)); deleted != 1 {
		t.Fatalf("deleted = %d, want 1", deleted)
	}
	remaining, _ := st.GetSyslogEvents("rtr-a", nil, 50)
	if len(remaining) != 1 || remaining[0].ID != "new" {
		t.Fatalf("retention wrong: %+v", remaining)
	}
}

func TestSyslogSettingsRoundTrip(t *testing.T) {
	st := newSyslogTestStore(t)
	profile := testRouter("Syslog Router")
	profile.SyslogPort = 5514
	profile.SyslogAllowedCIDRs = []string{"192.0.2.0/24", "198.51.100.0/24"}
	profile.SyslogRetentionDays = 14

	saved, err := st.UpsertRouter(profile)
	if err != nil {
		t.Fatalf("save router: %v", err)
	}
	if saved.SyslogPort != 5514 || saved.SyslogRetentionDays != 14 {
		t.Fatalf("returned profile lost settings: %+v", saved)
	}

	got, err := st.GetRouterWithCredentials(saved.ID)
	if err != nil {
		t.Fatalf("reload router: %v", err)
	}
	if got.SyslogPort != 5514 || got.SyslogRetentionDays != 14 || len(got.SyslogAllowedCIDRs) != 2 {
		t.Fatalf("persisted profile lost settings: %+v", got)
	}

	// Snapshot round trip must preserve syslog settings and events.
	st.UpsertSyslogEvents([]model.SyslogEvent{{
		ID: "e1", RouterID: saved.ID, SourceIP: "192.0.2.5", Severity: 4,
		Timestamp: time.Now().UTC(), Message: "restored", ReceivedAt: time.Now().UTC(), CreatedAt: time.Now().UTC(),
	}})
	snap, err := st.ExportFullSnapshot()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(snap.SyslogEvents) != 1 {
		t.Fatalf("snapshot syslog events = %d", len(snap.SyslogEvents))
	}
	if len(snap.Routers) != 1 || snap.Routers[0].SyslogPort != 5514 {
		t.Fatalf("snapshot router syslog settings lost: %+v", snap.Routers)
	}
	if err := st.ImportFullSnapshot(snap); err != nil {
		t.Fatalf("import: %v", err)
	}
	after, err := st.GetSyslogEvents(saved.ID, nil, 10)
	if err != nil {
		t.Fatalf("after import: %v", err)
	}
	if len(after) != 1 || after[0].Message != "restored" {
		t.Fatalf("syslog events not restored: %+v", after)
	}
}

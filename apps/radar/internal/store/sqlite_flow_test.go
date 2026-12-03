package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// AV-023 — flow records persist, dedupe on the exporter/template/5-tuple key, filter by window,
// respect retention, and survive a full snapshot round trip together with receiver settings.

func newFlowTestStore(t *testing.T) *SQLiteStore {
	t.Helper()
	t.Setenv(EncryptionKeyEnv, "")
	st, err := NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestFlowRecordsRoundTrip(t *testing.T) {
	st := newFlowTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)

	records := []model.FlowRecord{
		{ID: "f1", RouterID: "rtr-a", ExporterID: "192.0.2.1", TemplateID: 256,
			FlowStart: now.Add(-3 * time.Minute), FlowEnd: now.Add(-2 * time.Minute),
			SrcIP: "192.168.1.10", DstIP: "8.8.8.8", SrcPort: 12345, DstPort: 443,
			Protocol: 6, TCPFlags: 0x18, BytesIn: 1500, PacketsIn: 5,
			ObservationTime: now.Add(-2 * time.Minute), CreatedAt: now},
		{ID: "f2", RouterID: "rtr-a", ExporterID: "192.0.2.1", TemplateID: 256,
			FlowStart: now.Add(-time.Minute), FlowEnd: now,
			SrcIP: "192.168.1.11", DstIP: "1.1.1.1", SrcPort: 55000, DstPort: 53,
			Protocol: 17, BytesIn: 4096, PacketsIn: 8,
			ObservationTime: now, CreatedAt: now},
		{ID: "f3", RouterID: "rtr-b", ExporterID: "192.0.2.9", TemplateID: 400,
			FlowStart: now.Add(-time.Minute), FlowEnd: now,
			SrcIP: "10.0.0.1", DstIP: "9.9.9.9", SrcPort: 1000, DstPort: 80,
			Protocol: 6, BytesIn: 700, PacketsIn: 2,
			ObservationTime: now, CreatedAt: now},
	}
	if stored := st.UpsertFlowRecords(records); stored != 3 {
		t.Fatalf("stored = %d, want 3", stored)
	}

	// The window filter runs on observation_time, so this must be checked before the upsert
	// below rewrites f1's observation_time.
	inWindow, err := st.GetFlowRecordsByTime("rtr-a", now.Add(-time.Hour), now.Add(-90*time.Second), 100)
	if err != nil {
		t.Fatalf("window: %v", err)
	}
	if len(inWindow) != 1 {
		t.Fatalf("window = %d, want 1", len(inWindow))
	}

	// Duplicate of f1's 5-tuple/template must update counters rather than insert a new row.
	if stored := st.UpsertFlowRecords([]model.FlowRecord{{
		ID: "f1-updated", RouterID: "rtr-a", ExporterID: "192.0.2.1", TemplateID: 256,
		FlowStart: now.Add(-3 * time.Minute), FlowEnd: now.Add(-2 * time.Minute),
		SrcIP: "192.168.1.10", DstIP: "8.8.8.8", SrcPort: 12345, DstPort: 443,
		Protocol: 6, BytesIn: 9999, PacketsIn: 42,
		ObservationTime: now, CreatedAt: now,
	}}); stored != 1 {
		t.Fatalf("upsert = %d, want 1", stored)
	}

	all, err := st.GetFlowRecords("rtr-a", "", 100)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("rtr-a flow records = %d, want 2", len(all))
	}

	filtered, err := st.GetFlowRecords("rtr-a", "192.0.2.1", 100)
	if err != nil {
		t.Fatalf("get by exporter: %v", err)
	}
	if len(filtered) != 2 {
		t.Fatalf("exporter filter = %d, want 2", len(filtered))
	}
	// The upsert above rewrote f1's counters.
	updated := filtered[0]
	for _, rec := range filtered {
		if rec.SrcIP == "192.168.1.10" {
			updated = rec
		}
	}
	if updated.BytesIn != 9999 || updated.PacketsIn != 42 {
		t.Fatalf("upsert did not update counters: %+v", updated)
	}
}

func TestFlowRetentionAndSnapshot(t *testing.T) {
	st := newFlowTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)

	profile := testRouter("NetFlow Router")
	profile.NetFlowPort = 2055
	profile.NetFlowAllowedCIDRs = []string{"192.0.2.0/24"}
	profile.NetFlowRetentionDays = 30
	saved, err := st.UpsertRouter(profile)
	if err != nil {
		t.Fatalf("save router: %v", err)
	}

	st.UpsertFlowRecords([]model.FlowRecord{
		{ID: "old", RouterID: saved.ID, ExporterID: "192.0.2.1", TemplateID: 256,
			FlowStart: now.Add(-72 * time.Hour), FlowEnd: now.Add(-72 * time.Hour),
			SrcIP: "192.168.1.10", DstIP: "8.8.8.8", SrcPort: 1, DstPort: 2, Protocol: 6,
			BytesIn: 100, PacketsIn: 1, ObservationTime: now.Add(-72 * time.Hour), CreatedAt: now},
		{ID: "new", RouterID: saved.ID, ExporterID: "192.0.2.1", TemplateID: 256,
			FlowStart: now, FlowEnd: now,
			SrcIP: "192.168.1.11", DstIP: "8.8.4.4", SrcPort: 3, DstPort: 4, Protocol: 6,
			BytesIn: 200, PacketsIn: 2, ObservationTime: now, CreatedAt: now},
	})

	if deleted := st.DeleteFlowRecordsBefore(saved.ID, now.Add(-24*time.Hour)); deleted != 1 {
		t.Fatalf("deleted = %d, want 1", deleted)
	}

	snap, err := st.ExportFullSnapshot()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(snap.FlowRecords) != 1 {
		t.Fatalf("snapshot flow records = %d, want 1", len(snap.FlowRecords))
	}
	if len(snap.Routers) != 1 || snap.Routers[0].NetFlowPort != 2055 ||
		snap.Routers[0].NetFlowRetentionDays != 30 || len(snap.Routers[0].NetFlowAllowedCIDRs) != 1 {
		t.Fatalf("snapshot lost netflow settings: %+v", snap.Routers)
	}

	if err := st.ImportFullSnapshot(snap); err != nil {
		t.Fatalf("import: %v", err)
	}
	after, err := st.GetFlowRecords(saved.ID, "", 10)
	if err != nil {
		t.Fatalf("after import: %v", err)
	}
	if len(after) != 1 || after[0].BytesIn != 200 {
		t.Fatalf("flow records not restored: %+v", after)
	}
	reloaded, err := st.GetRouterWithCredentials(saved.ID)
	if err != nil {
		t.Fatalf("reload router: %v", err)
	}
	if reloaded.NetFlowPort != 2055 || len(reloaded.NetFlowAllowedCIDRs) != 1 {
		t.Fatalf("netflow settings not restored: %+v", reloaded)
	}
}

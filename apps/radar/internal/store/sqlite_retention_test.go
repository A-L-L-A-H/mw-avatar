package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

func TestSQLiteRetention_PolicyAndPurge(t *testing.T) {
	st, err := NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("new sqlite store: %v", err)
	}
	defer st.Close()

	// Default policy is all zeros (keep forever)
	def, err := st.GetRetentionPolicy()
	if err != nil {
		t.Fatalf("GetRetentionPolicy: %v", err)
	}
	if def.ObservationDays != 0 || def.AuditLogDays != 0 {
		t.Fatalf("expected zero default policy, got %+v", def)
	}

	// Negative days rejected
	if err := st.SaveRetentionPolicy(model.RetentionPolicy{ObservationDays: -1}); err == nil {
		t.Fatal("expected error for negative retention days")
	}

	now := time.Now().UTC()
	oldTime := now.AddDate(0, 0, -40)
	recentTime := now.AddDate(0, 0, -2)

	// Seed observations (1 old, 1 recent)
	st.AddObservations([]model.Observation{
		{ID: "obs-old", Timestamp: oldTime, SourceIP: "10.0.0.1", DeviceID: "dev-1", SignalType: "dns", RxBytes: 100},
		{ID: "obs-new", Timestamp: recentTime, SourceIP: "10.0.0.1", DeviceID: "dev-1", SignalType: "dns", RxBytes: 200},
	})

	// Seed audit logs (1 old, 1 recent)
	if err := st.WriteAuditLog(&model.AuditLogEntry{ID: "aud-old", Timestamp: oldTime, ActorUsername: "admin", Action: "test"}); err != nil {
		t.Fatalf("WriteAuditLog old: %v", err)
	}
	if err := st.WriteAuditLog(&model.AuditLogEntry{ID: "aud-new", Timestamp: recentTime, ActorUsername: "admin", Action: "test"}); err != nil {
		t.Fatalf("WriteAuditLog new: %v", err)
	}

	// Seed edge_spool (1 old sent, 1 old pending — pending must NEVER be purged)
	if err := st.InsertEdgeSpool(model.EdgeSpoolEntry{
		ID: "sp-old-sent", BatchID: "b1", Payload: []byte("{}"), CreatedAt: oldTime, NextAttempt: oldTime, Status: "sent",
	}); err != nil {
		t.Fatalf("InsertEdgeSpool sent: %v", err)
	}
	if err := st.InsertEdgeSpool(model.EdgeSpoolEntry{
		ID: "sp-old-pending", BatchID: "b2", Payload: []byte("{}"), CreatedAt: oldTime, NextAttempt: oldTime, Status: "pending",
	}); err != nil {
		t.Fatalf("InsertEdgeSpool pending: %v", err)
	}

	// Save policy: 30d observations, 30d audit, 30d sent spool, 0d (forever) edge sync
	if err := st.SaveRetentionPolicy(model.RetentionPolicy{
		ObservationDays:   30,
		AuditLogDays:      30,
		EdgeSpoolSentDays: 30,
		UpdatedBy:         "superadmin",
	}); err != nil {
		t.Fatalf("SaveRetentionPolicy: %v", err)
	}

	res, err := st.EnforceRetention(now)
	if err != nil {
		t.Fatalf("EnforceRetention: %v", err)
	}
	if res.ObservationsDeleted != 1 {
		t.Fatalf("expected 1 observation deleted, got %d", res.ObservationsDeleted)
	}
	if res.AuditLogsDeleted != 1 {
		t.Fatalf("expected 1 audit log deleted, got %d", res.AuditLogsDeleted)
	}
	if res.EdgeSpoolDeleted != 1 {
		t.Fatalf("expected 1 sent edge_spool deleted, got %d", res.EdgeSpoolDeleted)
	}

	// Verify recent records and pending spool survived
	_, obs := st.Snapshot()
	if len(obs) != 1 || obs[0].ID != "obs-new" {
		t.Fatalf("expected only obs-new to remain, got %+v", obs)
	}
	audits, err := st.GetAuditLog(10, 0)
	if err != nil {
		t.Fatalf("GetAuditLog: %v", err)
	}
	if len(audits) != 1 || audits[0].ID != "aud-new" {
		t.Fatalf("expected only aud-new to remain, got %+v", audits)
	}
	pending, err := st.GetPendingEdgeSpool(10)
	if err != nil {
		t.Fatalf("GetPendingEdgeSpool: %v", err)
	}
	if len(pending) != 1 || pending[0].ID != "sp-old-pending" {
		t.Fatalf("expected pending spool entry to survive retention, got %+v", pending)
	}
}

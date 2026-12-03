package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

func TestMemoryEdgeSyncBatchIsAtomicAndIdempotent(t *testing.T) {
	st, err := New("", false)
	if err != nil {
		t.Fatal(err)
	}
	batch := model.EdgeSyncBatch{
		BatchID: "batch-1", RouterID: "router-1", SentAt: time.Now().UTC(),
		Devices:      []model.Device{{ID: "device-1", IP: "192.0.2.10"}},
		Observations: []model.Observation{{ID: "obs-1", DeviceID: "device-1"}},
	}
	if _, _, _, err := st.IngestEdgeSyncBatch(model.EdgeSyncBatch{
		BatchID: "bad", Devices: []model.Device{{ID: "device-before-error"}},
		Observations: []model.Observation{{ID: ""}},
	}); err == nil {
		t.Fatal("expected invalid observation to fail")
	}
	if devices, observations := st.Snapshot(); len(devices) != 0 || len(observations) != 0 {
		t.Fatalf("invalid batch mutated state: devices=%d observations=%d", len(devices), len(observations))
	}

	duplicate, observations, devices, err := st.IngestEdgeSyncBatch(batch)
	if err != nil || duplicate || observations != 1 || devices != 1 {
		t.Fatalf("ingest = duplicate:%v observations:%d devices:%d err:%v", duplicate, observations, devices, err)
	}
	duplicate, observations, devices, err = st.IngestEdgeSyncBatch(batch)
	if err != nil || !duplicate || observations != 0 || devices != 0 {
		t.Fatalf("replay = duplicate:%v observations:%d devices:%d err:%v", duplicate, observations, devices, err)
	}
	_, gotObservations := st.Snapshot()
	if len(gotObservations) != 1 || gotObservations[0].Router != "router-1" || !gotObservations[0].Timestamp.Equal(batch.SentAt) {
		t.Fatalf("unexpected observations after ingest: %+v", gotObservations)
	}
}

func TestSQLiteEdgeSyncBatchPersistsAndSurvivesSnapshotRestore(t *testing.T) {
	t.Setenv(EncryptionKeyEnv, "")
	st, err := NewSQLiteStore(filepath.Join(t.TempDir(), "edge.db"), false)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	batch := model.EdgeSyncBatch{
		BatchID: "batch-persist", SiteID: "site-1", RouterID: "router-1", SentAt: time.Now().UTC(),
		Devices:      []model.Device{{ID: "device-1", IP: "192.0.2.10"}},
		Observations: []model.Observation{{ID: "obs-1", DeviceID: "device-1"}},
	}
	duplicate, observations, devices, err := st.IngestEdgeSyncBatch(batch)
	if err != nil || duplicate || observations != 1 || devices != 1 {
		t.Fatalf("ingest = duplicate:%v observations:%d devices:%d err:%v", duplicate, observations, devices, err)
	}
	duplicate, _, _, err = st.IngestEdgeSyncBatch(batch)
	if err != nil || !duplicate {
		t.Fatalf("replay = duplicate:%v err:%v", duplicate, err)
	}

	// The in-memory read model must see committed ingestion without restarting the daemon.
	deviceSnapshot, observationSnapshot := st.Snapshot()
	if len(deviceSnapshot) != 1 || len(observationSnapshot) != 1 {
		t.Fatalf("cache not updated after ingest: devices=%d observations=%d", len(deviceSnapshot), len(observationSnapshot))
	}

	snapshot, err := st.ExportFullSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.EdgeSyncHistory) != 1 || snapshot.EdgeSyncHistory[0].BatchID != batch.BatchID {
		t.Fatalf("snapshot missing replay history: %+v", snapshot.EdgeSyncHistory)
	}
	restored, err := NewSQLiteStore(filepath.Join(t.TempDir(), "restored.db"), false)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err := restored.ImportFullSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	duplicate, _, _, err = restored.IngestEdgeSyncBatch(batch)
	if err != nil || !duplicate {
		t.Fatalf("replayed restored batch = duplicate:%v err:%v", duplicate, err)
	}
}

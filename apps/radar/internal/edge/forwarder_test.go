package edge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
)

func newTestForwarderStore(t *testing.T) *store.SQLiteStore {
	t.Helper()
	st, err := store.NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("new sqlite store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestEdgeForwarder_ConfigValidation(t *testing.T) {
	st := newTestForwarderStore(t)

	if _, err := NewEdgeForwarder(EdgeForwarderConfig{}, st); err == nil {
		t.Fatal("expected error when CentralEndpoint is empty")
	}
	if _, err := NewEdgeForwarder(EdgeForwarderConfig{
		CentralEndpoint: "https://example.com/api/v1/sync/batch",
	}, st); err == nil {
		t.Fatal("expected error when both EdgeToken and mTLS client cert are empty")
	}
	if _, err := NewEdgeForwarder(EdgeForwarderConfig{
		CentralEndpoint: "https://example.com/api/v1/sync/batch",
		ClientCertPath:  "/tmp/cert.pem",
	}, st); err == nil {
		t.Fatal("expected error when ClientCertPath is set without ClientKeyPath")
	}
}

func TestEdgeForwarder_SuccessDelivery(t *testing.T) {
	st := newTestForwarderStore(t)

	var received atomic.Int32
	var gotToken string
	var gotBatch model.EdgeSyncBatch

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		gotToken = r.Header.Get("X-Radar-Edge-Token")
		if err := json.NewDecoder(r.Body).Decode(&gotBatch); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	cfg := DefaultEdgeForwarderConfig()
	cfg.CentralEndpoint = srv.URL
	cfg.EdgeToken = "edge-secret-123"
	cfg.SiteID = "site-1"
	cfg.RouterID = "rtr-1"

	fw, err := NewEdgeForwarder(cfg, st)
	if err != nil {
		t.Fatalf("NewEdgeForwarder: %v", err)
	}

	if err := fw.EnqueueBatch(model.EdgeSyncBatch{
		BatchID: "batch-ok-1",
		Devices: []model.Device{{ID: "dev-1", Hostname: "laptop-1"}},
	}); err != nil {
		t.Fatalf("EnqueueBatch: %v", err)
	}

	fw.FlushOnce(context.Background())

	if received.Load() != 1 {
		t.Fatalf("expected 1 HTTP call, got %d", received.Load())
	}
	if gotToken != "edge-secret-123" {
		t.Fatalf("expected X-Radar-Edge-Token=edge-secret-123, got %q", gotToken)
	}
	if gotBatch.BatchID != "batch-ok-1" || gotBatch.SiteID != "site-1" || gotBatch.RouterID != "rtr-1" {
		t.Fatalf("unexpected batch metadata: %+v", gotBatch)
	}

	pending, err := st.GetPendingEdgeSpool(10)
	if err != nil {
		t.Fatalf("GetPendingEdgeSpool: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("expected 0 pending entries after delivery, got %d", len(pending))
	}
}

func TestEdgeForwarder_4xxPoisonsBatch(t *testing.T) {
	st := newTestForwarderStore(t)

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Error(w, "invalid batch schema", http.StatusBadRequest)
	}))
	defer srv.Close()

	cfg := DefaultEdgeForwarderConfig()
	cfg.CentralEndpoint = srv.URL
	cfg.EdgeToken = "secret"
	fw, err := NewEdgeForwarder(cfg, st)
	if err != nil {
		t.Fatalf("NewEdgeForwarder: %v", err)
	}

	if err := fw.EnqueueBatch(model.EdgeSyncBatch{BatchID: "batch-4xx"}); err != nil {
		t.Fatalf("EnqueueBatch: %v", err)
	}

	fw.FlushOnce(context.Background())
	fw.FlushOnce(context.Background())

	if calls.Load() != 1 {
		t.Fatalf("expected poisoned 4xx batch not to retry; got %d calls", calls.Load())
	}
	pending, err := st.GetPendingEdgeSpool(10)
	if err != nil {
		t.Fatalf("GetPendingEdgeSpool: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("expected 0 pending entries after poison, got %d", len(pending))
	}
}

func TestEdgeForwarder_5xxRetriesWithBackoff(t *testing.T) {
	st := newTestForwarderStore(t)

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			http.Error(w, "upstream unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := DefaultEdgeForwarderConfig()
	cfg.CentralEndpoint = srv.URL
	cfg.EdgeToken = "secret"
	cfg.BaseBackoff = 10 * time.Millisecond
	cfg.MaxBackoff = 50 * time.Millisecond
	cfg.MaxRetries = 5

	fw, err := NewEdgeForwarder(cfg, st)
	if err != nil {
		t.Fatalf("NewEdgeForwarder: %v", err)
	}

	if err := fw.EnqueueBatch(model.EdgeSyncBatch{BatchID: "batch-5xx"}); err != nil {
		t.Fatalf("EnqueueBatch: %v", err)
	}

	fw.FlushOnce(context.Background())
	if calls.Load() != 1 {
		t.Fatalf("expected 1 call on first flush, got %d", calls.Load())
	}

	// Wait past max backoff for retry eligibility
	time.Sleep(80 * time.Millisecond)
	fw.FlushOnce(context.Background())

	if calls.Load() != 2 {
		t.Fatalf("expected retry on second flush, got %d calls", calls.Load())
	}
	pending, err := st.GetPendingEdgeSpool(10)
	if err != nil {
		t.Fatalf("GetPendingEdgeSpool: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("expected 0 pending entries after retry success, got %d", len(pending))
	}
}

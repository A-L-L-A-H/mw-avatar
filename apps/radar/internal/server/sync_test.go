package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
)

func TestSyncBatchAuthAndReplayProtection(t *testing.T) {
	t.Setenv("RADAR_EDGE_SYNC_SECRET", "test-edge-token")
	st, err := store.New("", false)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(st)
	batch := model.EdgeSyncBatch{
		BatchID: "sync-1", SentAt: time.Now().UTC(),
		Devices:      []model.Device{{ID: "dev-1", IP: "192.0.2.2"}},
		Observations: []model.Observation{{ID: "obs-1", DeviceID: "dev-1", SourceIP: "192.0.2.2"}},
	}
	body, err := json.Marshal(batch)
	if err != nil {
		t.Fatal(err)
	}

	request := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sync/batch", bytes.NewReader(body))
		if token != "" {
			req.Header.Set("X-Radar-Edge-Token", token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if got := request(""); got.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request("wrong-token"); got.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token status=%d body=%s", got.Code, got.Body.String())
	}
	accepted := request("test-edge-token")
	if accepted.Code != http.StatusAccepted {
		t.Fatalf("accepted batch status=%d body=%s", accepted.Code, accepted.Body.String())
	}
	duplicate := request("test-edge-token")
	if duplicate.Code != http.StatusOK {
		t.Fatalf("duplicate batch status=%d body=%s", duplicate.Code, duplicate.Body.String())
	}
	var response struct {
		Status   string `json:"status"`
		Ingested int    `json:"ingested"`
	}
	if err := json.Unmarshal(duplicate.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Status != "duplicate" || response.Ingested != 0 {
		t.Fatalf("unexpected replay response: %+v", response)
	}
}

func TestSyncBatchRejectsInvalidTimeAndOversizeRecords(t *testing.T) {
	t.Setenv("RADAR_EDGE_SYNC_SECRET", "test-edge-token")
	st, err := store.New("", false)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(st)
	post := func(batch model.EdgeSyncBatch) *httptest.ResponseRecorder {
		body, err := json.Marshal(batch)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sync/batch", bytes.NewReader(body))
		req.Header.Set("X-Radar-Edge-Token", "test-edge-token")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for name, sentAt := range map[string]time.Time{
		"stale":  time.Now().UTC().Add(-syncBatchMaxAge - time.Second),
		"future": time.Now().UTC().Add(syncBatchFutureSkew + time.Second),
	} {
		t.Run(name, func(t *testing.T) {
			if got := post(model.EdgeSyncBatch{BatchID: "time-" + name, SentAt: sentAt}); got.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", got.Code, got.Body.String())
			}
		})
	}
	tooMany := make([]model.Observation, syncBatchMaxRecords+1)
	if got := post(model.EdgeSyncBatch{BatchID: "too-many", SentAt: time.Now().UTC(), Observations: tooMany}); got.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize record count status=%d body=%s", got.Code, got.Body.String())
	}
}

package server

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

const (
	syncBatchMaxAge       = 15 * time.Minute
	syncBatchFutureSkew   = 5 * time.Minute
	syncBatchMaxRecords   = 1000
	syncBatchMaxDevices   = 1000
	syncBatchMaxBodyBytes = 4 << 20
)

func (h *Handler) handleSyncBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.authorizeEdgeSync(w, r) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, syncBatchMaxBodyBytes)
	var batch model.EdgeSyncBatch
	if err := decodeJSON(w, r, &batch); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	batch.BatchID = strings.TrimSpace(batch.BatchID)
	batch.SiteID = strings.TrimSpace(batch.SiteID)
	batch.RouterID = strings.TrimSpace(batch.RouterID)
	if batch.BatchID == "" {
		writeError(w, http.StatusBadRequest, "batchId is required")
		return
	}
	if batch.SentAt.IsZero() {
		writeError(w, http.StatusBadRequest, "sentAt is required")
		return
	}
	if len(batch.Devices) > syncBatchMaxDevices || len(batch.Observations) > syncBatchMaxRecords {
		writeError(w, http.StatusRequestEntityTooLarge, "batch exceeds record limit")
		return
	}
	now := time.Now().UTC()
	if batch.SentAt.Before(now.Add(-syncBatchMaxAge)) || batch.SentAt.After(now.Add(syncBatchFutureSkew)) {
		writeError(w, http.StatusBadRequest, "sentAt is outside the accepted time window")
		return
	}
	if batch.SiteID != "" {
		site, err := h.store.GetSite(batch.SiteID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if site == nil {
			writeError(w, http.StatusBadRequest, "unknown siteId")
			return
		}
	}
	if batch.RouterID != "" {
		found := false
		for _, profile := range h.store.ListRouters() {
			if profile.ID == batch.RouterID {
				found = true
				if batch.SiteID != "" && profile.SiteID != "" && profile.SiteID != batch.SiteID {
					writeError(w, http.StatusBadRequest, "router is not assigned to siteId")
					return
				}
				break
			}
		}
		if !found {
			writeError(w, http.StatusBadRequest, "unknown routerId")
			return
		}
	}
	for i := range batch.Observations {
		if batch.RouterID != "" {
			batch.Observations[i].Router = batch.RouterID
		}
		if batch.Observations[i].Timestamp.IsZero() {
			batch.Observations[i].Timestamp = batch.SentAt
		}
	}
	for i := range batch.Devices {
		if batch.RouterID != "" && batch.Devices[i].RouterSource == "" {
			batch.Devices[i].RouterSource = batch.RouterID
		}
	}

	alreadyProcessed, observationsIngested, devicesIngested, err := h.store.IngestEdgeSyncBatch(batch)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if alreadyProcessed {
		writeJSON(w, http.StatusOK, map[string]any{"batchId": batch.BatchID, "status": "duplicate", "ingested": 0, "devices": 0})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"batchId": batch.BatchID, "status": "accepted",
		"ingested": observationsIngested, "devices": devicesIngested,
	})
}

func (h *Handler) authorizeEdgeSync(w http.ResponseWriter, r *http.Request) bool {
	configured := strings.TrimSpace(os.Getenv("RADAR_EDGE_SYNC_SECRET"))
	provided := strings.TrimSpace(r.Header.Get("X-Radar-Edge-Token"))
	if configured != "" && provided != "" && len(configured) == len(provided) && subtle.ConstantTimeCompare([]byte(configured), []byte(provided)) == 1 {
		return true
	}
	// Admin bearer auth is an alternate credential, but the normal pre-setup
	// local-access bypass must not make a network synchronization endpoint public.
	_, hasSuperuser, _ := h.store.SetupStatus()
	if !hasSuperuser {
		writeError(w, http.StatusUnauthorized, "edge sync authentication required")
		return false
	}
	if _, ok := h.requireAuthForAdminPlus(w, r); ok {
		return true
	}
	return false
}

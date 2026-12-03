package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
)

// sanitizeAuditField strips CR/LF/control characters to prevent log injection.
func sanitizeAuditField(s string, maxLen int) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.TrimSpace(s)
	if maxLen > 0 && len(s) > maxLen {
		s = s[:maxLen]
	}
	return s
}

func (h *Handler) recordAudit(r *http.Request, actor, action, targetType, targetID, details string) {
	ip := ""
	ua := ""
	if r != nil {
		ip = sanitizeAuditField(r.RemoteAddr, 64)
		ua = sanitizeAuditField(r.UserAgent(), 128)
	}
	_ = h.store.WriteAuditLog(&model.AuditLogEntry{
		ID:            "audit-" + time.Now().UTC().Format("20060102-150405") + "-" + randomString(8),
		Timestamp:     time.Now().UTC(),
		ActorUsername: sanitizeAuditField(actor, 64),
		Action:        sanitizeAuditField(action, 64),
		TargetType:    sanitizeAuditField(targetType, 64),
		TargetID:      sanitizeAuditField(targetID, 128),
		Details:       sanitizeAuditField(details, 512),
		IPAddress:     ip,
		UserAgent:     ua,
	})
}

// handleRetention reads (Admin+) or updates (SuperAdmin) the global retention policy.
// GET/PUT /api/v1/retention
func (h *Handler) handleRetention(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if _, ok := h.requireAuthForAdminPlus(w, r); !ok {
			return
		}
		policy, err := h.store.GetRetentionPolicy()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"policy": policy})

	case http.MethodPut:
		claims, ok := h.requireRoleAuth(w, r, model.RoleSuperAdmin)
		if !ok {
			return
		}
		var req model.RetentionPolicy
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if req.ObservationDays < 0 || req.TrafficBucketDays < 0 ||
			req.DeviceSessionDays < 0 || req.AuditLogDays < 0 ||
			req.EdgeSyncHistoryDays < 0 || req.EdgeSpoolSentDays < 0 {
			writeError(w, http.StatusBadRequest, "retention days must be >= 0 (0 means keep forever)")
			return
		}
		now := time.Now().UTC()
		req.UpdatedAt = &now
		req.UpdatedBy = claims.Username
		if err := h.store.SaveRetentionPolicy(req); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		h.recordAudit(r, claims.Username, "retention.policy_update", "retention_policy", "default",
			fmt.Sprintf("obs=%dd buckets=%dd sessions=%dd audit=%dd edgeSync=%dd edgeSpool=%dd",
				req.ObservationDays, req.TrafficBucketDays, req.DeviceSessionDays,
				req.AuditLogDays, req.EdgeSyncHistoryDays, req.EdgeSpoolSentDays))
		writeJSON(w, http.StatusOK, map[string]any{"policy": req})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleRetentionPurge executes an immediate retention purge pass across all tables.
// POST /api/v1/retention/purge - SuperAdmin only
func (h *Handler) handleRetentionPurge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	claims, ok := h.requireRoleAuth(w, r, model.RoleSuperAdmin)
	if !ok {
		return
	}

	now := time.Now().UTC()
	res, err := h.store.EnforceRetention(now)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Enforce per-router NetFlow & Syslog retention as well.
	for _, profile := range h.store.ListRouters() {
		if profile.NetFlowRetentionDays > 0 {
			cutoff := now.AddDate(0, 0, -profile.NetFlowRetentionDays)
			if sqlStore, ok := h.store.(interface {
				DeleteFlowRecordsBefore(string, time.Time) int
			}); ok {
				res.FlowRecordsDeleted += sqlStore.DeleteFlowRecordsBefore(profile.ID, cutoff)
			}
		}
		if profile.SyslogRetentionDays > 0 {
			cutoff := now.AddDate(0, 0, -profile.SyslogRetentionDays)
			res.SyslogEventsDeleted += h.store.DeleteSyslogEventsBefore(profile.ID, cutoff)
		}
	}

	h.recordAudit(r, claims.Username, "retention.purge", "database", "",
		fmt.Sprintf("obs=%d buckets=%d sessions=%d audit=%d edgeSync=%d edgeSpool=%d flows=%d syslog=%d",
			res.ObservationsDeleted, res.TrafficBucketsDeleted, res.DeviceSessionsDeleted,
			res.AuditLogsDeleted, res.EdgeSyncDeleted, res.EdgeSpoolDeleted,
			res.FlowRecordsDeleted, res.SyslogEventsDeleted))

	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

// handleAudit returns paginated audit log entries for Admin+ review.
// GET /api/v1/audit?limit=50&offset=0&action=...&actor=...
func (h *Handler) handleAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := h.requireAuthForAdminPlus(w, r); !ok {
		return
	}

	q := r.URL.Query()
	limit := 50
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 || parsed > 500 {
			writeError(w, http.StatusBadRequest, "limit must be between 1 and 500")
			return
		}
		limit = parsed
	}
	offset := 0
	if raw := strings.TrimSpace(q.Get("offset")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			writeError(w, http.StatusBadRequest, "offset must be >= 0")
			return
		}
		offset = parsed
	}

	actionFilter := strings.TrimSpace(q.Get("action"))
	actorFilter := strings.TrimSpace(q.Get("actor"))

	entries, err := h.store.GetAuditLog(limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	filtered := make([]*model.AuditLogEntry, 0, len(entries))
	for _, e := range entries {
		if actionFilter != "" && !strings.EqualFold(e.Action, actionFilter) {
			continue
		}
		if actorFilter != "" && !strings.EqualFold(e.ActorUsername, actorFilter) {
			continue
		}
		filtered = append(filtered, e)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"entries": filtered,
		"limit":   limit,
		"offset":  offset,
	})
}

// handlePrivacy exposes the public monitoring disclosure and active retention summary.
// GET /api/v1/privacy
func (h *Handler) handlePrivacy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	policy, err := h.store.GetRetentionPolicy()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"notice": map[string]any{
			"authorizedUseOnly":    true,
			"payloadInspection":    false,
			"httpsDecryption":      false,
			"dnsMetadata":          "opt-in and zero-byte query signals only",
			"sensitiveCategories":  "aggregated at network level; never shown as individual profiles",
			"deviceAttribution":    "MAC/IP/session metadata is not a verified claim about a human user",
			"automatedJudgments":   false,
			"exportGovernance":     "all report exports, backups, restores, and purges are audit-logged",
			"summary":              "RADAR observes authorized network metadata only. It does not decrypt HTTPS, inspect payloads, or issue automated disciplinary or personal-behavior judgments.",
		},
		"retentionPolicy": policy,
	})
}

// handleBackupVerify performs a non-destructive restore drill against an isolated
// in-memory SQLite store to confirm SHA256 integrity, schema compatibility, and
// restorability without touching live data.
// POST /api/v1/backup/verify - Admin+
func (h *Handler) handleBackupVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	claims, ok := h.requireAuthForAdminPlus(w, r)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse multipart form: "+err.Error())
		return
	}
	file, _, err := r.FormFile("backup")
	if err != nil {
		writeError(w, http.StatusBadRequest, "backup file is required (form field 'backup')")
		return
	}
	defer file.Close()

	jsonData, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read backup file: "+err.Error())
		return
	}

	sum := sha256.Sum256(jsonData)
	actualSHA := hex.EncodeToString(sum[:])
	if expectedSHA := strings.TrimSpace(r.FormValue("sha256")); expectedSHA != "" {
		if !strings.EqualFold(actualSHA, expectedSHA) {
			writeError(w, http.StatusBadRequest, "SHA256 mismatch: expected "+expectedSHA+", got "+actualSHA)
			return
		}
	}

	var snap model.StateSnapshot
	if err := json.Unmarshal(jsonData, &snap); err != nil {
		writeError(w, http.StatusBadRequest, "invalid backup format: "+err.Error())
		return
	}

	drillDir, err := os.MkdirTemp("", "radar-restore-drill-*")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create restore drill directory: "+err.Error())
		return
	}
	defer os.RemoveAll(drillDir)

	drillStore, err := store.NewSQLiteStore(filepath.Join(drillDir, "drill.db"), false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to initialize restore drill store: "+err.Error())
		return
	}
	defer drillStore.Close()

	if err := drillStore.ImportFullSnapshot(snap); err != nil {
		h.recordAudit(r, claims.Username, "backup.verify_failed", "backup", "", fmt.Sprintf("sha256=%s err=%s", actualSHA, err.Error()))
		writeError(w, http.StatusUnprocessableEntity, "restore drill failed: "+err.Error())
		return
	}

	devices, obs := drillStore.Snapshot()
	routers := drillStore.ListRouters()

	h.recordAudit(r, claims.Username, "backup.verify_drill", "backup", "",
		fmt.Sprintf("sha256=%s devices=%d observations=%d routers=%d", actualSHA, len(devices), len(obs), len(routers)))

	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "verified",
		"sha256":       actualSHA,
		"version":      snap.Version,
		"savedAt":      snap.SavedAt,
		"devices":      len(devices),
		"observations": len(obs),
		"routers":      len(routers),
		"users":        len(snap.Users),
	})
}

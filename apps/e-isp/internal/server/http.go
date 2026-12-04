package server

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/avatar-workshop/e-isp/internal/eisp"
	"github.com/avatar-workshop/e-isp/internal/radarclient"
)

const maxBodyBytes = 256 << 10

// Handler serves the standalone portable E-ISP HTTP API (default 127.0.0.1:8788).
type Handler struct {
	ledger          *eisp.Ledger
	radar           *radarclient.Client
	apiToken        string
	notificationKey []byte
	mux             *http.ServeMux
}

// NewHandler constructs the standalone E-ISP HTTP router.
func NewHandler(ledger *eisp.Ledger, radar *radarclient.Client, apiToken string, notificationKey []byte) *Handler {
	h := &Handler{
		ledger:          ledger,
		radar:           radar,
		apiToken:        strings.TrimSpace(apiToken),
		notificationKey: append([]byte(nil), notificationKey...),
		mux:             http.NewServeMux(),
	}
	h.mux.HandleFunc("/api/v1/health", h.handleHealth)
	h.mux.HandleFunc("/api/v1/eisp/overview", h.handleOverview)
	h.mux.HandleFunc("/api/v1/eisp/sync", h.handleSync)
	h.mux.HandleFunc("/api/v1/eisp/invoices/generate", h.handleGenerateInvoices)
	h.mux.HandleFunc("/api/v1/eisp/qris", h.handleQris)
	h.mux.HandleFunc("/api/v1/eisp/cash/pay", h.handleCashPay)
	h.mux.HandleFunc("/api/v1/eisp/cash/settle", h.handleCashSettle)
	h.mux.HandleFunc("/api/v1/eisp/execute", h.handleExecute)
	h.mux.HandleFunc("/api/v1/eisp/scheduler/run", h.handleSchedulerRun)
	h.mux.HandleFunc("/api/v1/eisp/notifications/overdue", h.handleOverdueNotifications)
	h.mux.HandleFunc("/api/v1/eisp/script", h.handleScript)
	return h
}

// ServeHTTP applies baseline security headers before delegating to routes.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) requireTokenIfConfigured(w http.ResponseWriter, r *http.Request) bool {
	if h.apiToken == "" {
		return true
	}
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(raw) < 7 || !strings.EqualFold(raw[:7], "Bearer ") {
		writeError(w, http.StatusUnauthorized, "missing Bearer token")
		return false
	}
	got := []byte(strings.TrimSpace(raw[7:]))
	want := []byte(h.apiToken)
	if len(got) != len(want) || subtle.ConstantTimeCompare(got, want) != 1 {
		writeError(w, http.StatusUnauthorized, "invalid Bearer token")
		return false
	}
	return true
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	radarBase := ""
	if h.radar != nil {
		radarBase = h.radar.BaseURL
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"service":        "e-isp-go",
		"version":        eisp.Version,
		"requiresRadar":  true,
		"radarTargetUrl": radarBase,
		"time":           time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Handler) handleOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"snapshot": h.ledger.Snapshot(time.Now().UTC()),
	})
}

func (h *Handler) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.requireTokenIfConfigured(w, r) {
		return
	}
	var routers []radarclient.RouterProfile
	var devices []radarclient.Device
	radarSource := "local-pending-only"

	if h.radar != nil {
		if disc, err := h.radar.FetchDiscovery(r.Context()); err == nil {
			routers = disc.Routers
			devices = disc.Devices
			if disc.Source != "" {
				radarSource = disc.Source
			}
		}
	}

	added, snap := h.ledger.SyncFromRadar(routers, devices, time.Now().UTC())
	writeJSON(w, http.StatusOK, map[string]any{
		"addedCount":  added,
		"radarSource": radarSource,
		"snapshot":    snap,
	})
}

func (h *Handler) handleGenerateInvoices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.requireTokenIfConfigured(w, r) {
		return
	}
	var req struct {
		Period string `json:"period"`
	}
	_ = decodeJSON(w, r, &req)
	created, snap := h.ledger.GenerateCycleInvoices(req.Period, time.Now().UTC())
	writeJSON(w, http.StatusOK, map[string]any{
		"createdCount": created,
		"snapshot":     snap,
	})
}

func (h *Handler) handleQris(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.requireTokenIfConfigured(w, r) {
		return
	}
	var req struct {
		Mode      string `json:"mode"`
		InvoiceID string `json:"invoiceId"`
		RefID     string `json:"refId"`
		Outcome   string `json:"outcome"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	now := time.Now().UTC()
	if strings.EqualFold(req.Mode, "resolve") || req.RefID != "" {
		session, autoJob, snap, err := h.ledger.ResolveQrisSession(req.RefID, req.Outcome, now)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"session":        session,
			"autoRestoreJob": autoJob,
			"snapshot":       snap,
		})
		return
	}
	session, snap, err := h.ledger.CreateQrisSession(req.InvoiceID, now)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"session":  session,
		"snapshot": snap,
	})
}

func (h *Handler) handleCashPay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.requireTokenIfConfigured(w, r) {
		return
	}
	var req struct {
		InvoiceID   string `json:"invoiceId"`
		CollectedBy string `json:"collectedBy"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	inv, autoJob, snap, err := h.ledger.RecordCashPayment(req.InvoiceID, req.CollectedBy, time.Now().UTC())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"invoice":        inv,
		"autoRestoreJob": autoJob,
		"snapshot":       snap,
	})
}

func (h *Handler) handleCashSettle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.requireTokenIfConfigured(w, r) {
		return
	}
	var req struct {
		TechnicianName string `json:"technicianName"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.ledger.SettleTechnicianCash(req.TechnicianName, time.Now().UTC())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.requireTokenIfConfigured(w, r) {
		return
	}
	var req struct {
		Mode              string `json:"mode"`
		SubscriberID      string `json:"subscriberId"`
		Action            string `json:"action"`
		ExecuteNow        bool   `json:"executeNow"`
		ConfirmBatchToken string `json:"confirmBatchToken"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	now := time.Now().UTC()
	switch strings.ToLower(strings.TrimSpace(req.Mode)) {
	case "preview-isolate-overdue":
		preview, snap := h.ledger.PreviewIsolateOverdue(now)
		writeJSON(w, http.StatusOK, map[string]any{"preview": preview, "snapshot": snap})
	case "isolate-overdue":
		res, err := h.ledger.IsolateOverdueBatchSafe(req.ExecuteNow, req.ConfirmBatchToken, now)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	case "run-queue":
		executed, snap := h.ledger.ExecuteQueuedJobs(now)
		writeJSON(w, http.StatusOK, map[string]any{"executedCount": executed, "snapshot": snap})
	default:
		job, snap, err := h.ledger.QueueSubscriberAction(req.SubscriberID, req.Action, req.ExecuteNow, now)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"job": job, "snapshot": snap})
	}
}

func (h *Handler) handleSchedulerRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.requireTokenIfConfigured(w, r) {
		return
	}
	if len(h.notificationKey) < 32 {
		writeError(w, http.StatusServiceUnavailable, "scheduler unavailable: notification token key is not configured")
		return
	}
	var req struct {
		Period string `json:"period"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	run, err := h.ledger.RunScheduler(req.Period, time.Now().UTC(), h.notificationKey)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "scheduler unavailable: notification token key is not configured")
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (h *Handler) handleOverdueNotifications(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.requireTokenIfConfigured(w, r) {
		return
	}
	if len(h.notificationKey) < 32 {
		writeError(w, http.StatusServiceUnavailable, "notifications unavailable: notification token key is not configured")
		return
	}
	now := time.Now().UTC()
	drafts, err := eisp.BuildOverdueReminders(h.ledger.Snapshot(now), now, h.notificationKey)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "notifications unavailable: notification token key is not configured")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":  len(drafts),
		"drafts": drafts,
		"policy": "zero-PII token-only; no phone, name, username, IP, or MAC is emitted",
	})
}

func (h *Handler) handleScript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	script := h.ledger.ExportRouterOSScript(time.Now().UTC())
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(script))
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid JSON request body")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeDomainError(w http.ResponseWriter, err error) {
	var domErr *eisp.DomainError
	if errors.As(err, &domErr) {
		status := http.StatusBadRequest
		switch domErr.Code {
		case eisp.ErrCodeDuplicatePaymentConflict, eisp.ErrCodeStaleBatchSnapshot:
			status = http.StatusConflict
		case eisp.ErrCodeNotFound:
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{
			"error": domErr.Message,
			"code":  domErr.Code,
		})
		return
	}
	writeError(w, http.StatusBadRequest, err.Error())
}

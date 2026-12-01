package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/auth"
	"github.com/avatar-workshop/radar/internal/classifier"
	"github.com/avatar-workshop/radar/internal/engine"
	"github.com/avatar-workshop/radar/internal/envmon"
	"github.com/avatar-workshop/radar/internal/mikrotik"
	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/router"
	"github.com/avatar-workshop/radar/internal/store"
)

const (
	maxBodyBytes    = 256 << 10 // 256 KiB per JSON payload
	maxIngestLines  = 500
	maxDomainLength = 253
	maxLabelLength  = 80
)

// Handler serves RADAR's local HTTP API.
type Handler struct {
	store     *store.MemoryStore
	sessions  *auth.SessionManager
	startedAt time.Time
	mux       *http.ServeMux
}

// NewHandler constructs the HTTP API router backed by the local store.
func NewHandler(st *store.MemoryStore) *Handler {
	sessions, err := auth.NewSessionManager(os.Getenv("RADAR_SESSION_SECRET"), 12*time.Hour)
	if err != nil {
		panic("radar: failed to initialize session manager: " + err.Error())
	}
	h := &Handler{
		store:     st,
		sessions:  sessions,
		startedAt: time.Now().UTC(),
		mux:       http.NewServeMux(),
	}
	// Core telemetry & analytics routes (existing v0.1.0 contract preserved)
	h.mux.HandleFunc("/api/v1/health", h.handleHealth)
	h.mux.HandleFunc("/api/v1/overview", h.handleOverview)
	h.mux.HandleFunc("/api/v1/devices", h.handleDevices)
	h.mux.HandleFunc("/api/v1/devices/map", h.handleDeviceMap)
	h.mux.HandleFunc("/api/v1/events", h.handleEvents)
	h.mux.HandleFunc("/api/v1/ingest", h.handleIngest)
	h.mux.HandleFunc("/api/v1/classify", h.handleClassify)
	h.mux.HandleFunc("/api/v1/report", h.handleReport)

	// Phase 5 operational routes: first-run onboarding, superuser auth, router config, env monitoring
	h.mux.HandleFunc("/", h.handleUI)
	h.mux.HandleFunc("/ui.css", h.handleUICSS)
	h.mux.HandleFunc("/api/v1/setup/status", h.handleSetupStatus)
	h.mux.HandleFunc("/api/v1/setup/complete", h.handleSetupComplete)
	h.mux.HandleFunc("/api/v1/auth/login", h.handleAuthLogin)
	h.mux.HandleFunc("/api/v1/auth/logout", h.handleAuthLogout)
	h.mux.HandleFunc("/api/v1/auth/me", h.handleAuthMe)
	h.mux.HandleFunc("/api/v1/routers", h.handleRouters)
	h.mux.HandleFunc("/api/v1/routers/test", h.handleRouterTest)
	h.mux.HandleFunc("/api/v1/environment", h.handleEnvironment)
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

// requireAdminAuth enforces Bearer token authentication whenever a superuser has been configured.
// On legacy/uninitialized installations without a superuser yet, local loopback workflow remains
// backward-compatible until setup is completed.
func (h *Handler) requireAdminAuth(w http.ResponseWriter, r *http.Request) (auth.SessionClaims, bool) {
	_, hasSuperuser, _ := h.store.SetupStatus()
	if !hasSuperuser {
		return auth.SessionClaims{Username: "local-unclaimed"}, true
	}
	token := extractBearerToken(r)
	if token == "" {
		writeError(w, http.StatusUnauthorized, "authentication required: missing Bearer token")
		return auth.SessionClaims{}, false
	}
	claims, ok := h.sessions.Verify(token, time.Now().UTC())
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid or expired session token")
		return auth.SessionClaims{}, false
	}
	return claims, true
}

func extractBearerToken(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(raw) < 7 || !strings.EqualFold(raw[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(raw[7:])
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	setupState, hasSuperuser, _ := h.store.SetupStatus()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":              "ok",
		"engine":              "radar-go",
		"version":             model.Version,
		"setupCompleted":      setupState.Completed,
		"superuserConfigured": hasSuperuser,
		"legacyDetected":      setupState.LegacyDetected,
		"dataMode":            dataModeLabel(h.store.IsSeededDemo()),
		"time":                time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Handler) handleSetupStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	setupState, hasSuperuser, superuserName := h.store.SetupStatus()
	writeJSON(w, http.StatusOK, map[string]any{
		"needsSetup":               !setupState.Completed && !hasSuperuser,
		"setupCompleted":           setupState.Completed,
		"completedAt":              setupState.CompletedAt,
		"legacyDetected":           setupState.LegacyDetected,
		"superuserConfigured":      hasSuperuser,
		"superuserUsername":        superuserName,
		"routersConfigured":        len(h.store.ListRouters()),
		"envMonitoringAutoEnabled": setupState.EnvMonitoringAutoEnabled || h.store.EnvMonitorConfig().Enabled,
		"dataMode":                 dataModeLabel(h.store.IsSeededDemo()),
	})
}

func (h *Handler) handleSetupComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Username      string               `json:"username"`
		Email         string               `json:"email"`
		Password      string               `json:"password"`
		InitialRouter *model.RouterProfile `json:"initialRouter"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	err := h.store.CompleteSetup(req.Username, req.Email, req.Password, req.InitialRouter)
	if err != nil {
		if errors.Is(err, store.ErrSetupAlreadyCompleted) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	token, claims, err := h.sessions.Issue(strings.TrimSpace(req.Username), time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "superuser created but failed to issue session")
		return
	}
	envSnap := envmon.Collect(
		h.store.EnvMonitorConfig(),
		h.startedAt,
		h.store.DataFile(),
		h.store.LastPersistError(),
		h.store.ListRouters(),
		h.store.IsSeededDemo(),
	)
	writeJSON(w, http.StatusCreated, map[string]any{
		"status":      "setup_completed",
		"token":       token,
		"session":     claims,
		"routers":     h.store.ListRouters(),
		"environment": envSnap,
	})
}

func (h *Handler) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	_, hasSuperuser, _ := h.store.SetupStatus()
	if !hasSuperuser {
		writeError(w, http.StatusPreconditionRequired, "initial superuser setup has not been completed")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !h.store.VerifySuperuser(req.Username, req.Password) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	token, claims, err := h.sessions.Issue(strings.TrimSpace(req.Username), time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue session token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token":   token,
		"session": claims,
	})
}

func (h *Handler) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if token := extractBearerToken(r); token != "" {
		h.sessions.Revoke(token, time.Now().UTC())
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "signed_out"})
}

func (h *Handler) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	claims, ok := h.requireAdminAuth(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"session":       claims,
	})
}

func (h *Handler) handleRouters(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if _, ok := h.requireAdminAuth(w, r); !ok {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"routers": h.store.ListRouters()})
	case http.MethodPost:
		if _, ok := h.requireAdminAuth(w, r); !ok {
			return
		}
		var profile model.RouterProfile
		if err := decodeJSON(w, r, &profile); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		saved, err := h.store.UpsertRouter(profile)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"router":  saved,
			"routers": h.store.ListRouters(),
		})
	case http.MethodDelete:
		if _, ok := h.requireAdminAuth(w, r); !ok {
			return
		}
		routerID := strings.TrimSpace(r.URL.Query().Get("id"))
		if routerID == "" {
			writeError(w, http.StatusBadRequest, "id query parameter is required")
			return
		}
		deleted, err := h.store.DeleteRouter(routerID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if !deleted {
			writeError(w, http.StatusNotFound, "router profile not found")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": routerID, "routers": h.store.ListRouters()})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleRouterTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := h.requireAdminAuth(w, r); !ok {
		return
	}
	var req struct {
		Profile         model.RouterProfile `json:"profile"`
		RuntimePassword string              `json:"runtimePassword"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	collector, err := router.NewCollector(req.Profile, req.RuntimePassword)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()
	result := collector.TestConnection(ctx)
	if req.Profile.ID != "" {
		_ = h.store.UpdateRouterHealth(req.Profile.ID, result.OK, result.Message, result.CheckedAt)
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) handleEnvironment(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		snap := envmon.Collect(
			h.store.EnvMonitorConfig(),
			h.startedAt,
			h.store.DataFile(),
			h.store.LastPersistError(),
			h.store.ListRouters(),
			h.store.IsSeededDemo(),
		)
		writeJSON(w, http.StatusOK, snap)
	case http.MethodPost:
		if _, ok := h.requireAdminAuth(w, r); !ok {
			return
		}
		var cfg model.EnvMonitorConfig
		if err := decodeJSON(w, r, &cfg); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := h.store.SaveEnvMonitorConfig(cfg); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, envmon.Collect(
			cfg,
			h.startedAt,
			h.store.DataFile(),
			h.store.LastPersistError(),
			h.store.ListRouters(),
			h.store.IsSeededDemo(),
		))
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	devices, obs := h.store.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())
	writeJSON(w, http.StatusOK, overview)
}

func (h *Handler) handleDevices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	devices, obs := h.store.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())
	writeJSON(w, http.StatusOK, map[string]any{"devices": overview.Devices})
}

func (h *Handler) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	devices, obs := h.store.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())
	writeJSON(w, http.StatusOK, map[string]any{"observations": overview.Observations})
}

func (h *Handler) handleDeviceMap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := h.requireAdminAuth(w, r); !ok {
		return
	}
	var req struct {
		DeviceID string `json:"deviceId"`
		Label    string `json:"label"`
		Owner    string `json:"owner"`
		Group    string `json:"group"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.DeviceID = strings.TrimSpace(req.DeviceID)
	req.Label = strings.TrimSpace(req.Label)
	req.Owner = strings.TrimSpace(req.Owner)
	req.Group = strings.TrimSpace(req.Group)

	if req.DeviceID == "" {
		writeError(w, http.StatusBadRequest, "deviceId is required")
		return
	}
	if len(req.Label) > maxLabelLength || len(req.Owner) > maxLabelLength || len(req.Group) > maxLabelLength {
		writeError(w, http.StatusBadRequest, "label, owner, and group must be 80 characters or fewer")
		return
	}
	if req.Label == "" && req.Owner == "" && req.Group == "" {
		writeError(w, http.StatusBadRequest, "provide at least one field to update")
		return
	}

	dev, ok := h.store.UpdateDeviceMapping(req.DeviceID, req.Label, req.Owner, req.Group)
	if !ok {
		writeError(w, http.StatusNotFound, "device not found")
		return
	}
	devices, obs := h.store.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())
	writeJSON(w, http.StatusOK, map[string]any{
		"device":   dev,
		"overview": overview,
	})
}

func (h *Handler) handleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := h.requireAdminAuth(w, r); !ok {
		return
	}
	var req struct {
		Router string `json:"router"`
		RawLog string `json:"rawLog"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.RawLog) == "" {
		writeError(w, http.StatusBadRequest, "rawLog is required")
		return
	}
	if len(strings.Split(req.RawLog, "\n")) > maxIngestLines {
		writeError(w, http.StatusBadRequest, "maximum 500 log lines per request")
		return
	}

	batch := mikrotik.ParseLines(req.RawLog, req.Router, time.Now().UTC())
	if len(batch.Devices) == 0 && len(batch.Observations) == 0 {
		writeError(w, http.StatusBadRequest, "no valid MikroTik DNS, DHCP, firewall, or CSV lines found")
		return
	}

	newFromDHCP := h.store.UpsertDevices(batch.Devices)
	newFromObs := h.store.AddObservations(batch.Observations)
	devices, obs := h.store.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())

	writeJSON(w, http.StatusOK, map[string]any{
		"result": model.IngestResult{
			ParsedCount:  len(batch.Observations) + len(batch.Devices),
			SkippedCount: batch.Skipped,
			NewDevices:   newFromDHCP + newFromObs,
			Observations: batch.Observations,
			Warnings:     batch.Warnings,
		},
		"overview": overview,
	})
}

func (h *Handler) handleClassify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Domain string `json:"domain"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	domain := strings.TrimSpace(req.Domain)
	if domain == "" || len(domain) > maxDomainLength {
		writeError(w, http.StatusBadRequest, "domain must be between 1 and 253 characters")
		return
	}
	writeJSON(w, http.StatusOK, classifier.Classify(domain))
}

func (h *Handler) handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "json"
	}
	devices, obs := h.store.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())
	body, contentType, err := engine.FormatReport(overview, format)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

func dataModeLabel(seeded bool) string {
	if seeded {
		return "demo-seeded"
	}
	return "live"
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

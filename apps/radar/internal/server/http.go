package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	// Embed the IANA timezone database so report tz names resolve on Windows, where the
	// Go runtime has no system zoneinfo. Without this, tz=Asia/Jakarta fails on the
	// desktop build.
	_ "time/tzdata"

	"github.com/avatar-workshop/radar/internal/auth"
	"github.com/avatar-workshop/radar/internal/classifier"
	"github.com/avatar-workshop/radar/internal/engine"
	"github.com/avatar-workshop/radar/internal/envmon"
	"github.com/avatar-workshop/radar/internal/mikrotik"
	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/router"
	"github.com/avatar-workshop/radar/internal/store"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	maxBodyBytes    = 256 << 10 // 256 KiB per JSON payload
	maxIngestLines  = 500
	maxDomainLength = 253
	maxLabelLength  = 80
)

// Handler serves RADAR's local HTTP API.
type Handler struct {
	store     store.Store
	sessions  *auth.SessionManager
	startedAt time.Time
	mux       *http.ServeMux
	// loginLimiter throttles authentication attempts per client address.
	loginLimiter *loginLimiter
	// classifier holds the compiled rule set. Configured sources are layered over the
	// built-in table so an operator's rules apply without a rebuild.
	classifier *classifier.Engine
	// metrics holds Prometheus instrumentation for this handler.
	metrics *metrics
}

// NewHandler constructs the HTTP API router backed by the local store.
func NewHandler(st store.Store) *Handler {
	sessions, err := auth.NewSessionManager(os.Getenv("RADAR_SESSION_SECRET"), 12*time.Hour)
	if err != nil {
		panic("radar: failed to initialize session manager: " + err.Error())
	}
	h := &Handler{
		store:        st,
		sessions:     sessions,
		startedAt:    time.Now().UTC(),
		mux:          http.NewServeMux(),
		loginLimiter: newLoginLimiter(10, 15*time.Minute),
		classifier:   classifier.NewEngine(nil, nil),
		metrics:      newMetrics(model.Version),
	}
	h.metrics.runtime = newRuntimeMetrics(h.metrics.registry, st)
	h.reloadClassifier()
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

	// RBAC User management (admin+)
	h.mux.HandleFunc("/api/v1/users", h.handleUsers)

	// Router discovery (admin+ for discovery, viewer+ for read)
	h.mux.HandleFunc("/api/v1/routers/discover", h.handleRouterDiscover)

	// AV-019/AV-020: Network Identity, Device Sessions & Traffic (viewer+)
	h.mux.HandleFunc("/api/v1/routers/", h.handleRouterSubresource)
	h.mux.HandleFunc("/api/v1/sites", h.handleSites)
	h.mux.HandleFunc("/api/v1/sites/", h.handleSiteSubresource)

	// AV-028: authenticated edge collector synchronization.
	h.mux.HandleFunc("/api/v1/sync/batch", h.handleSyncBatch)

	// AV-025: Versioned classification sources and rules (viewer+ read, admin+ write)
	h.mux.HandleFunc("/api/v1/classification/sources", h.handleClassificationSources)
	h.mux.HandleFunc("/api/v1/classification/sources/", h.handleClassificationSource)

	// AV-022: Backup/Restore (admin+ for backup, superadmin for restore)
	h.mux.HandleFunc("/api/v1/backup", h.handleBackup)
	h.mux.HandleFunc("/api/v1/backup/verify", h.handleBackupVerify)
	h.mux.HandleFunc("/api/v1/restore", h.handleRestore)
	h.mux.HandleFunc("/api/v1/backups", h.handleListBackups)

	// AV-030: Retention, export governance, audit review, and privacy notice
	h.mux.HandleFunc("/api/v1/retention", h.handleRetention)
	h.mux.HandleFunc("/api/v1/retention/purge", h.handleRetentionPurge)
	h.mux.HandleFunc("/api/v1/audit", h.handleAudit)
	h.mux.HandleFunc("/api/v1/privacy", h.handlePrivacy)

	// P2 Observability: Prometheus metrics endpoint (public, like /health)
	h.mux.Handle("/metrics", promhttp.HandlerFor(h.metrics.registry, promhttp.HandlerOpts{}))

	return h
}

// ServeHTTP applies baseline security headers, request ID propagation, structured logging,
// and Prometheus metrics instrumentation before delegating to routes.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")

	// Generate or propagate X-Request-ID
	reqID := r.Header.Get("X-Request-ID")
	if reqID == "" {
		var b [8]byte
		if _, err := rand.Read(b[:]); err == nil {
			reqID = hex.EncodeToString(b[:])
		} else {
			reqID = strconv.FormatInt(time.Now().UnixNano(), 16)
		}
	}
	w.Header().Set("X-Request-ID", reqID)

	// Wrap ResponseWriter to capture status and track inflight
	rec := &statusRecorder{ResponseWriter: w}
	start := time.Now()

	// Track inflight requests
	h.metrics.inflight.Inc()
	defer h.metrics.inflight.Dec()

	// Delegate to router
	h.mux.ServeHTTP(rec, r)

	// Record metrics (route normalization: use the matched path pattern when possible)
	elapsed := time.Since(start)
	route := r.URL.Path
	// For metrics, bucket /api/v1/routers/<id>/... under /api/v1/routers/{id}/...
	// to avoid cardinality explosion. Same for /api/v1/sites/<id>/...
	if strings.HasPrefix(route, "/api/v1/routers/") && len(route) > len("/api/v1/routers/") {
		// Find the segment after /api/v1/routers/
		rest := route[len("/api/v1/routers/"):]
		if idx := strings.Index(rest, "/"); idx >= 0 {
			route = "/api/v1/routers/{id}/" + rest[idx+1:]
		} else {
			route = "/api/v1/routers/{id}"
		}
	} else if strings.HasPrefix(route, "/api/v1/sites/") && len(route) > len("/api/v1/sites/") {
		rest := route[len("/api/v1/sites/"):]
		if idx := strings.Index(rest, "/"); idx >= 0 {
			route = "/api/v1/sites/{id}/" + rest[idx+1:]
		} else {
			route = "/api/v1/sites/{id}"
		}
	} else if strings.HasPrefix(route, "/api/v1/classification/sources/") && len(route) > len("/api/v1/classification/sources/") {
		rest := route[len("/api/v1/classification/sources/"):]
		if idx := strings.Index(rest, "/"); idx >= 0 {
			route = "/api/v1/classification/sources/{id}/" + rest[idx+1:]
		} else {
			route = "/api/v1/classification/sources/{id}"
		}
	}

	h.metrics.observeRequest(route, r.Method, rec.status, elapsed)
}

// requireAdminAuth enforces Bearer token authentication whenever a superuser has been configured.
// On legacy/uninitialized installations without a superuser yet, local loopback workflow remains
// backward-compatible until setup is completed.
func (h *Handler) requireAdminAuth(w http.ResponseWriter, r *http.Request) (auth.SessionClaims, bool) {
	_, hasSuperuser, _ := h.store.SetupStatus()
	if !hasSuperuser {
		// Before setup the instance is unclaimed. Only a direct local operator may act on
		// it; a proxied or remote caller must complete setup with the setup token instead.
		if !isDirectLoopback(r) {
			writeError(w, http.StatusUnauthorized, "setup required: complete initial setup from the local host or with the setup token")
			return auth.SessionClaims{}, false
		}
		return auth.SessionClaims{Username: "local-unclaimed"}, true
	}
	token := extractBearerToken(r)
	if token == "" {
		writeError(w, http.StatusUnauthorized, "authentication required: missing Bearer token")
		return auth.SessionClaims{}, false
	}
	if secretEqual(token, apiToken()) {
		return auth.SessionClaims{Username: "api-token", Role: string(model.RoleSuperAdmin)}, true
	}
	claims, ok := h.sessions.Verify(token, time.Now().UTC())
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid or expired session token")
		return auth.SessionClaims{}, false
	}
	return claims, true
}

// requireRoleAuth enforces Bearer token authentication and checks if the user's role
// is in the allowed roles list. Returns claims if authorized, false otherwise.
func (h *Handler) requireRoleAuth(w http.ResponseWriter, r *http.Request, allowedRoles ...model.Role) (auth.SessionClaims, bool) {
	_, hasSuperuser, _ := h.store.SetupStatus()
	if !hasSuperuser {
		// Before setup the instance is unclaimed. Only a direct local operator may act on
		// it; a proxied or remote caller must complete setup with the setup token instead.
		if !isDirectLoopback(r) {
			writeError(w, http.StatusUnauthorized, "setup required: complete initial setup from the local host or with the setup token")
			return auth.SessionClaims{}, false
		}
		return auth.SessionClaims{Username: "local-unclaimed", Role: string(model.RoleSuperAdmin)}, true
	}
	token := extractBearerToken(r)
	if token == "" {
		writeError(w, http.StatusUnauthorized, "authentication required: missing Bearer token")
		return auth.SessionClaims{}, false
	}
	if secretEqual(token, apiToken()) {
		return auth.SessionClaims{Username: "api-token", Role: string(model.RoleSuperAdmin)}, true
	}
	claims, ok := h.sessions.Verify(token, time.Now().UTC())
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid or expired session token")
		return auth.SessionClaims{}, false
	}

	// Check if user's role is in allowed roles
	userRole := model.Role(claims.Role)
	allowed := false
	for _, r := range allowedRoles {
		if userRole == r {
			allowed = true
			break
		}
	}

	// Superadmin has access to everything
	if userRole == model.RoleSuperAdmin {
		allowed = true
	}

	if !allowed {
		writeError(w, http.StatusForbidden, "insufficient permissions: role "+claims.Role+" not authorized")
		return auth.SessionClaims{}, false
	}

	return claims, true
}

// requireAuthForViewerPlus enforces Bearer token and allows admin, analyst, viewer roles
// (superadmin is implicitly allowed). Member role is excluded from general read access.
func (h *Handler) requireAuthForViewerPlus(w http.ResponseWriter, r *http.Request) (auth.SessionClaims, bool) {
	return h.requireRoleAuth(w, r, model.RoleAdmin, model.RoleAnalyst, model.RoleViewer)
}

// requireAuthForAdminPlus enforces Bearer token and allows admin, superadmin roles
func (h *Handler) requireAuthForAdminPlus(w http.ResponseWriter, r *http.Request) (auth.SessionClaims, bool) {
	return h.requireRoleAuth(w, r, model.RoleAdmin)
}

// requireAuthForMemberAccess allows member role to access their own network identity
// This is used for scoped "My Usage" endpoints where member can only see their own device data
func (h *Handler) requireAuthForMemberAccess(w http.ResponseWriter, r *http.Request) (auth.SessionClaims, bool) {
	return h.requireRoleAuth(w, r, model.RoleMember)
}

// requireAuthForAllRoles allows all authenticated roles including member
func (h *Handler) requireAuthForAllRoles(w http.ResponseWriter, r *http.Request) (auth.SessionClaims, bool) {
	return h.requireRoleAuth(w, r, model.RoleAdmin, model.RoleAnalyst, model.RoleViewer, model.RoleMember)
}

func extractBearerToken(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(raw) < 7 || !strings.EqualFold(raw[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(raw[7:])
}

// secretEqual compares two secrets in constant time. An empty expected value never matches,
// so an unconfigured token cannot be satisfied by an empty header.
func secretEqual(got, want string) bool {
	if got == "" || want == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// apiToken returns the configured machine-to-machine bearer token, if any. It lets the web
// front end authenticate to the daemon without a user session.
func apiToken() string {
	return strings.TrimSpace(os.Getenv("RADAR_API_TOKEN"))
}

// setupToken returns the configured one-time setup token, if any. It may be supplied inline
// or through a file so the installer can keep it out of the process environment listing.
func setupToken() string {
	if token := strings.TrimSpace(os.Getenv("RADAR_SETUP_TOKEN")); token != "" {
		return token
	}
	path := strings.TrimSpace(os.Getenv("RADAR_SETUP_TOKEN_FILE"))
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := h.store.Ping(); err != nil {
		// A daemon that cannot reach its database must fail readiness so container and
		// systemd health checks restart or surface it instead of reporting false health.
		h.metrics.setDBUp(false)
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": "unavailable",
			"engine": "radar-go",
			"error":  "database unavailable",
			"time":   time.Now().UTC().Format(time.RFC3339),
		})
		return
	}
	h.metrics.setDBUp(true)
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
	// Setup creates the first Super Admin, so it is the most sensitive unauthenticated
	// operation. When a setup token is configured it must match; without one, only a direct
	// local operator may claim the instance. This closes remote takeover on a fresh install.
	if _, hasSuperuser, _ := h.store.SetupStatus(); !hasSuperuser {
		if want := setupToken(); want != "" {
			if !secretEqual(r.Header.Get("X-Setup-Token"), want) {
				writeError(w, http.StatusForbidden, "setup token required: send the X-Setup-Token header")
				return
			}
		} else if !isDirectLoopback(r) {
			writeError(w, http.StatusForbidden, "setup must be completed from the local host or with RADAR_SETUP_TOKEN configured")
			return
		}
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

	// The setup token is single-use: remove the file so it cannot be replayed if the
	// superuser is ever reset.
	if path := strings.TrimSpace(os.Getenv("RADAR_SETUP_TOKEN_FILE")); path != "" {
		_ = os.Remove(path)
	}

	token, claims, err := h.sessions.Issue(strings.TrimSpace(req.Username), string(model.RoleSuperAdmin), time.Now().UTC())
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
	limiterKey := "ip:" + clientIP(r)
	if ok, retry := h.loginLimiter.allow(limiterKey, time.Now().UTC()); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())))
		writeError(w, http.StatusTooManyRequests, "too many login attempts; retry later")
		return
	}
	// Verify user credentials from users table (RBAC)
	user, err := h.store.GetUserByUsername(req.Username)
	if err != nil || user == nil {
		h.recordAudit(r, strings.TrimSpace(req.Username), "auth.login_failed", "session", "", "unknown username")
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if !h.store.VerifyUserPassword(req.Username, req.Password) {
		h.recordAudit(r, user.Username, "auth.login_failed", "session", "", "invalid password")
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	token, claims, err := h.sessions.Issue(strings.TrimSpace(req.Username), string(user.Role), time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue session token")
		return
	}
	h.loginLimiter.reset(limiterKey)
	h.recordAudit(r, user.Username, "auth.login", "session", "", fmt.Sprintf("role=%s", user.Role))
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
		// Viewer+ can list routers
		if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
			return
		}
		routers := h.store.ListRouters()
		if r.URL.Query().Has("siteId") {
			siteID := strings.TrimSpace(r.URL.Query().Get("siteId"))
			filtered := make([]model.RouterProfile, 0)
			for _, profile := range routers {
				if profile.SiteID == siteID {
					filtered = append(filtered, profile)
				}
			}
			routers = filtered
		}
		writeJSON(w, http.StatusOK, map[string]any{"routers": routers})
	case http.MethodPost:
		// Admin+ can create/update routers
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
			return
		}
		// Embedded fields flatten in encoding/json, so a profile body plus an optional
		// plaintext "runtimePassword" is accepted without requiring a wrapper object.
		var req struct {
			model.RouterProfile
			RuntimePassword string `json:"runtimePassword"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		profile := req.RouterProfile
		// Ciphertext is never accepted from clients; the store encrypts runtimePassword.
		profile.EncryptedPassword = ""
		profile.RuntimePassword = strings.TrimSpace(req.RuntimePassword)
		saved, err := h.store.UpsertRouter(profile)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.audit(claims, r, "router.upsert", "router", saved.ID, "router profile saved")
		writeJSON(w, http.StatusOK, map[string]any{
			"router":  saved,
			"routers": h.store.ListRouters(),
		})
	case http.MethodDelete:
		// Admin+ can delete routers
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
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
		h.audit(claims, r, "router.delete", "router", routerID, "router profile deleted")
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
	// Require admin+ for router test (write operation)
	if _, ok := h.requireAuthForAdminPlus(w, r); !ok {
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

	// If profile ID is provided, load stored profile and use its decrypted password.
	password := strings.TrimSpace(req.RuntimePassword)
	if req.Profile.ID != "" && password == "" {
		storedRouter, err := h.store.GetRouterWithCredentials(req.Profile.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if storedRouter != nil {
			password = storedRouter.RuntimePassword
			storedRouter.RuntimePassword = ""
			req.Profile = *storedRouter
		}
	}

	collector, err := router.NewCollector(req.Profile, password)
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

func (h *Handler) handleRouterDiscover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	// Require admin+ for router discovery
	if _, ok := h.requireAuthForAdminPlus(w, r); !ok {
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

	// If profile ID is provided, load stored profile and use its decrypted password.
	password := strings.TrimSpace(req.RuntimePassword)
	if req.Profile.ID != "" && password == "" {
		storedRouter, err := h.store.GetRouterWithCredentials(req.Profile.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if storedRouter != nil {
			password = storedRouter.RuntimePassword
			storedRouter.RuntimePassword = ""
			req.Profile = *storedRouter
		}
	}

	collector, err := router.NewCollector(req.Profile, password)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	result, err := collector.DiscoverRouter(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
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
	// Require at least viewer role for overview
	if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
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
	// Require at least viewer role for devices list
	if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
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
	// Require at least viewer role for events
	if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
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
	// Require admin+ for device mapping updates (write operation)
	if _, ok := h.requireAuthForAdminPlus(w, r); !ok {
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
	// Require admin+ for ingest (write operations)
	if _, ok := h.requireAuthForAdminPlus(w, r); !ok {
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
	// Require at least viewer role for classification
	if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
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
	writeJSON(w, http.StatusOK, h.classifier.Classify(domain))
}

// reloadClassifier refreshes the compiled rule set from the store. A store read failure keeps
// the previous rule set rather than silently degrading to built-ins, and is reported by the
// classification endpoints through the source list.
func (h *Handler) reloadClassifier() {
	sources, err := h.store.ListClassificationSources(false)
	if err != nil {
		return
	}
	rules, err := h.store.ActiveClassificationRules(time.Now().UTC())
	if err != nil {
		return
	}
	h.classifier.Reload(sources, rules)
	// Publish the same rule set process-wide so newly collected observations use the
	// operator's configured sources, not just the classify API.
	classifier.SetDefaultEngine(h.classifier)
}

func (h *Handler) handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	claims, ok := h.requireAuthForAllRoles(w, r)
	if !ok {
		return
	}
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "json"
	}

	from, to, loc, err := parseReportWindow(r.URL.Query())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	devices, obs := h.store.Snapshot()
	if model.Role(claims.Role) == model.RoleMember {
		user, err := h.store.GetUserByUsername(claims.Username)
		if err != nil || user == nil || user.NetworkIdentityID == "" {
			writeError(w, http.StatusForbidden, "no network identity linked to this member account")
			return
		}
		devices, obs = h.scopeSnapshotToIdentity(devices, obs, user.NetworkIdentityID)
	}
	// Apply the requested range after authorization scoping, so a member can narrow their own
	// report but can never widen it.
	obs = filterObservationsByRange(obs, from, to)

	overview := engine.BuildOverviewInLocation(devices, obs, time.Now().UTC(), loc)
	body, contentType, err := engine.FormatReport(overview, format)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", contentType)
	if ext := reportFileExt(format); ext != "" {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="radar-report-%s.%s"`, time.Now().UTC().Format("20060102-1504"), ext))
	}
	h.recordAudit(r, claims.Username, "report.export", "report", "", fmt.Sprintf("format=%s role=%s tz=%s", strings.ToLower(strings.TrimSpace(format)), claims.Role, loc.String()))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

// parseReportWindow reads the optional report bounds. from/to accept RFC3339 (any offset,
// stored as UTC) or a bare YYYY-MM-DD date interpreted in tz; tz is an IANA timezone name
// used to label the report's hourly buckets. Absent bounds mean "no limit" rather than zero.
func parseReportWindow(q url.Values) (from, to time.Time, loc *time.Location, err error) {
	loc = time.UTC
	if tz := strings.TrimSpace(q.Get("tz")); tz != "" {
		loc, err = time.LoadLocation(tz)
		if err != nil {
			return time.Time{}, time.Time{}, nil, fmt.Errorf("invalid tz %q: expected an IANA timezone name", tz)
		}
	}

	parse := func(name, value string) (time.Time, error) {
		value = strings.TrimSpace(value)
		if value == "" {
			return time.Time{}, nil
		}
		if t, parseErr := time.Parse(time.RFC3339, value); parseErr == nil {
			return t.UTC(), nil
		}
		if t, parseErr := time.ParseInLocation("2006-01-02", value, loc); parseErr == nil {
			return t.UTC(), nil
		}
		return time.Time{}, fmt.Errorf("invalid %s %q: expected RFC3339 or YYYY-MM-DD", name, value)
	}
	if from, err = parse("from", q.Get("from")); err != nil {
		return time.Time{}, time.Time{}, nil, err
	}
	if to, err = parse("to", q.Get("to")); err != nil {
		return time.Time{}, time.Time{}, nil, err
	}
	if !from.IsZero() && !to.IsZero() && to.Before(from) {
		return time.Time{}, time.Time{}, nil, fmt.Errorf("invalid range: to must not be before from")
	}
	return from, to, loc, nil
}

// filterObservationsByRange keeps observations whose timestamp falls inside [from, to].
// A zero bound is unbounded. Observations outside the range are excluded rather than
// zeroed: an empty result means "no traffic recorded in this window", not "zero traffic".
func filterObservationsByRange(obs []model.Observation, from, to time.Time) []model.Observation {
	if from.IsZero() && to.IsZero() {
		return obs
	}
	out := make([]model.Observation, 0, len(obs))
	for _, o := range obs {
		if !from.IsZero() && o.Timestamp.Before(from) {
			continue
		}
		if !to.IsZero() && o.Timestamp.After(to) {
			continue
		}
		out = append(out, o)
	}
	return out
}

// reportFileExt returns the download extension for a report format, or "" for json which
// stays inline so the dashboard can consume it directly.
func reportFileExt(format string) string {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "csv":
		return "csv"
	case "markdown", "md":
		return "md"
	default:
		return ""
	}
}

// scopeSnapshotToIdentity filters devices and observations to a single linked network identity.
// Network identity records use MAC/IP to map to device records; unknown links yield an empty report.
func (h *Handler) scopeSnapshotToIdentity(devices []model.Device, obs []model.Observation, identityID string) ([]model.Device, []model.Observation) {
	var identity *model.NetworkIdentity
	for _, router := range h.store.ListRouters() {
		identities, err := h.store.ListNetworkIdentities(router.ID)
		if err != nil {
			continue
		}
		for _, ni := range identities {
			if ni.ID == identityID {
				identity = ni
				break
			}
		}
		if identity != nil {
			break
		}
	}
	if identity == nil {
		return []model.Device{}, []model.Observation{}
	}

	matched := make(map[string]bool)
	filter := func(d model.Device) bool {
		if identity.MACAddress != "" && strings.EqualFold(d.MAC, identity.MACAddress) {
			return true
		}
		if identity.IPAddress != "" && d.IP == identity.IPAddress {
			return true
		}
		return false
	}

	filteredDevices := make([]model.Device, 0)
	for _, d := range devices {
		if filter(d) {
			filteredDevices = append(filteredDevices, d)
			matched[d.ID] = true
		}
	}
	filteredObs := make([]model.Observation, 0)
	for _, o := range obs {
		// Both operands must be non-empty: an identity without an IP would otherwise match
		// every observation whose SourceIP is empty, leaking network-wide traffic to a member.
		ipMatch := identity.IPAddress != "" && o.SourceIP == identity.IPAddress
		if matched[o.DeviceID] || ipMatch {
			filteredObs = append(filteredObs, o)
		}
	}
	return filteredDevices, filteredObs
}

func (h *Handler) handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Admin+ can list all users
		if _, ok := h.requireAuthForAdminPlus(w, r); !ok {
			return
		}
		users, err := h.store.ListUsers()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// Don't expose password hashes
		type safeUser struct {
			ID                string     `json:"id"`
			Username          string     `json:"username"`
			Email             string     `json:"email,omitempty"`
			Role              model.Role `json:"role"`
			NetworkIdentityID string     `json:"networkIdentityId,omitempty"`
			CreatedAt         time.Time  `json:"createdAt"`
			UpdatedAt         time.Time  `json:"updatedAt"`
		}
		safe := make([]safeUser, len(users))
		for i, u := range users {
			safe[i] = safeUser{
				ID:                u.ID,
				Username:          u.Username,
				Email:             u.Email,
				Role:              u.Role,
				NetworkIdentityID: u.NetworkIdentityID,
				CreatedAt:         u.CreatedAt,
				UpdatedAt:         u.UpdatedAt,
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"users": safe})
	case http.MethodPost:
		// Admin+ can create users
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
			return
		}
		var req struct {
			Username string     `json:"username"`
			Email    string     `json:"email"`
			Password string     `json:"password"`
			Role     model.Role `json:"role"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		req.Email = strings.TrimSpace(req.Email)
		req.Password = strings.TrimSpace(req.Password)
		if req.Username == "" || req.Password == "" {
			writeError(w, http.StatusBadRequest, "username and password are required")
			return
		}
		if req.Role == "" {
			req.Role = model.RoleViewer
		}
		// Validate role
		validRoles := map[model.Role]bool{
			model.RoleSuperAdmin: true,
			model.RoleAdmin:      true,
			model.RoleAnalyst:    true,
			model.RoleViewer:     true,
			model.RoleMember:     true,
		}
		if !validRoles[req.Role] {
			writeError(w, http.StatusBadRequest, "invalid role")
			return
		}
		// Only superadmin can create superadmin or admin
		if claims.Role != string(model.RoleSuperAdmin) && (req.Role == model.RoleSuperAdmin || req.Role == model.RoleAdmin) {
			writeError(w, http.StatusForbidden, "only superadmin can create superadmin or admin users")
			return
		}
		user, err := h.store.CreateUser(req.Username, req.Email, req.Password, req.Role)
		if err != nil {
			if errors.Is(err, store.ErrSetupAlreadyCompleted) {
				writeError(w, http.StatusConflict, err.Error())
				return
			}
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.audit(claims, r, "user.create", "user", user.ID, "role="+string(user.Role))
		writeJSON(w, http.StatusCreated, map[string]any{
			"user": map[string]any{
				"id":                user.ID,
				"username":          user.Username,
				"email":             user.Email,
				"role":              user.Role,
				"networkIdentityId": user.NetworkIdentityID,
				"createdAt":         user.CreatedAt,
				"updatedAt":         user.UpdatedAt,
			},
		})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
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

// audit records an authenticated state change. Audit failures are deliberately non-fatal:
// the primary operation has already succeeded, and the caller reports its own errors.
func (h *Handler) audit(claims auth.SessionClaims, r *http.Request, action, targetType, targetID, details string) {
	_ = h.store.WriteAuditLog(&model.AuditLogEntry{
		ActorUsername: claims.Username,
		Action:        action,
		TargetType:    targetType,
		TargetID:      targetID,
		Details:       details,
		IPAddress:     r.RemoteAddr,
		UserAgent:     r.UserAgent(),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// handleRouterSubresource routes to sub-resources under /api/v1/routers/:id/
// GET /api/v1/routers/:id/identities - Viewer+ can list network identities
// GET /api/v1/routers/:id/sessions - Viewer+ can list device sessions
// GET /api/v1/routers/:id/traffic - Viewer+ can query traffic aggregation
func (h *Handler) handleRouterSubresource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	claims, ok := h.requireAuthForAllRoles(w, r)
	if !ok {
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/routers/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		writeError(w, http.StatusBadRequest, "router ID and resource required")
		return
	}

	routerID := parts[0]
	resource := parts[1]

	// Members only see their own linked network identity (My Usage), never router-wide lists.
	if model.Role(claims.Role) == model.RoleMember {
		h.handleMemberRouterSubresource(w, r, claims.Username, routerID, resource)
		return
	}

	switch resource {
	case "identities":
		h.handleRouterIdentities(w, r, routerID)
	case "sessions":
		h.handleRouterSessions(w, r, routerID)
	case "traffic":
		h.handleRouterTraffic(w, r, routerID)
	case "flows":
		if r.URL.Query().Has("from") || r.URL.Query().Has("to") {
			h.handleRouterFlowsByTime(w, r, routerID)
		} else {
			h.handleRouterFlows(w, r, routerID)
		}
	case "syslog":
		if r.URL.Query().Has("from") || r.URL.Query().Has("to") {
			h.handleRouterSyslogByTime(w, r, routerID)
		} else {
			h.handleRouterSyslog(w, r, routerID)
		}
	default:
		writeError(w, http.StatusNotFound, "unknown router resource: "+resource)
	}
}

// handleMemberRouterSubresource serves the privacy-scoped "My Usage" view for Member users.
// The server resolves the member's linked network identity; no router-wide identity list is exposed.
func (h *Handler) handleMemberRouterSubresource(w http.ResponseWriter, r *http.Request, username, routerID, resource string) {
	user, err := h.store.GetUserByUsername(username)
	if err != nil || user == nil || user.NetworkIdentityID == "" {
		writeError(w, http.StatusForbidden, "no network identity linked to this member account")
		return
	}

	switch resource {
	case "identities":
		identities, err := h.store.ListNetworkIdentities(routerID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		scoped := make([]*model.NetworkIdentity, 0, 1)
		for _, ni := range identities {
			if ni.ID == user.NetworkIdentityID {
				scoped = append(scoped, ni)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"identities": scoped})

	case "sessions":
		sessions, err := h.store.GetActiveDeviceSessions(user.NetworkIdentityID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"sessions": sessions})

	case "traffic":
		// Network-level aggregates are not personal device records; they remain visible to members.
		h.handleRouterTraffic(w, r, routerID)

	default:
		writeError(w, http.StatusNotFound, "unknown router resource: "+resource)
	}
}

// handleRouterIdentities handles network identities for a router
func (h *Handler) handleRouterIdentities(w http.ResponseWriter, r *http.Request, routerID string) {
	identities, err := h.store.ListNetworkIdentities(routerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"identities": identities})
}

// handleRouterSessions handles device sessions for a router
func (h *Handler) handleRouterSessions(w http.ResponseWriter, r *http.Request, routerID string) {
	sessionType := r.URL.Query().Get("type")
	activeOnly := r.URL.Query().Get("active") == "true"
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}
	sessions, err := h.store.ListDeviceSessions(routerID, sessionType, activeOnly, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": sessions})
}

// handleRouterTraffic handles traffic bucket queries for a router
func (h *Handler) handleRouterTraffic(w http.ResponseWriter, r *http.Request, routerID string) {
	bucketType := r.URL.Query().Get("bucket")
	if bucketType == "" {
		bucketType = "hourly"
	}
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}

	buckets, err := h.store.GetTrafficBuckets(routerID, bucketType, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"trafficBuckets": buckets})
}

// handleRouterFlows handles NetFlow/IPFIX flow record queries for a router
func (h *Handler) handleRouterFlows(w http.ResponseWriter, r *http.Request, routerID string) {
	exporterID := r.URL.Query().Get("exporter")
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}

	records, err := h.store.GetFlowRecords(routerID, exporterID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"flowRecords": records})
}

// handleRouterFlowsByTime handles NetFlow/IPFIX flow record queries by time range
func (h *Handler) handleRouterFlowsByTime(w http.ResponseWriter, r *http.Request, routerID string) {
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}

	var from, to time.Time
	if fromStr != "" {
		if parsed, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = parsed
		} else {
			writeError(w, http.StatusBadRequest, "invalid 'from' time format, use RFC3339")
			return
		}
	}
	if toStr != "" {
		if parsed, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = parsed
		} else {
			writeError(w, http.StatusBadRequest, "invalid 'to' time format, use RFC3339")
			return
		}
	}

	if from.IsZero() {
		from = time.Now().UTC().Add(-24 * time.Hour)
	}
	if to.IsZero() {
		to = time.Now().UTC()
	}

	records, err := h.store.GetFlowRecordsByTime(routerID, from, to, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"flowRecords": records})
}

// parseSeverityQuery reads the optional severity filter (0-7) from the request.
func parseSeverityQuery(r *http.Request) (*int, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get("severity"))
	if raw == "" {
		return nil, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 || value > 7 {
		return nil, false
	}
	return &value, true
}

// handleRouterSyslog handles minimized syslog event queries for a router.
func (h *Handler) handleRouterSyslog(w http.ResponseWriter, r *http.Request, routerID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	limit := 100
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}
	severity, ok := parseSeverityQuery(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid 'severity', expected 0-7")
		return
	}
	events, err := h.store.GetSyslogEvents(routerID, severity, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"syslogEvents": events})
}

// handleRouterSyslogByTime handles syslog queries restricted to an RFC3339 window.
func (h *Handler) handleRouterSyslogByTime(w http.ResponseWriter, r *http.Request, routerID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	limit := 100
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}
	severity, ok := parseSeverityQuery(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid 'severity', expected 0-7")
		return
	}
	var from, to time.Time
	if raw := r.URL.Query().Get("from"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid 'from' time format, use RFC3339")
			return
		}
		from = parsed
	}
	if raw := r.URL.Query().Get("to"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid 'to' time format, use RFC3339")
			return
		}
		to = parsed
	}
	if from.IsZero() {
		from = time.Now().UTC().Add(-24 * time.Hour)
	}
	if to.IsZero() {
		to = time.Now().UTC()
	}
	if to.Before(from) {
		writeError(w, http.StatusBadRequest, "invalid range: to must not be before from")
		return
	}
	events, err := h.store.GetSyslogEventsByTime(routerID, from, to, severity, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"syslogEvents": events})
}

// handleBackup creates a full database backup
// POST /api/v1/backup - Admin+ can create backups
func (h *Handler) handleBackup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Require admin+ for backup
	claims, ok := h.requireAuthForAdminPlus(w, r)
	if !ok {
		return
	}

	var req struct {
		Description string `json:"description"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	snap, err := h.store.ExportFullSnapshot()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Serialize to JSON
	jsonData, err := json.Marshal(snap)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to serialize snapshot: "+err.Error())
		return
	}

	// Calculate SHA256
	hash := sha256.Sum256(jsonData)
	sha256Str := hex.EncodeToString(hash[:])

	// Create backup metadata
	bm := &model.BackupMetadata{
		ID:               "bk-" + time.Now().UTC().Format("20060102-150405") + "-" + randomString(8),
		Filename:         "radar-backup-" + time.Now().UTC().Format("20060102-150405") + ".json",
		SizeBytes:        int64(len(jsonData)),
		SHA256:           sha256Str,
		DeviceCount:      len(snap.Devices),
		ObservationCount: len(snap.Observations),
		RouterCount:      len(snap.Routers),
		UserCount:        len(snap.Users),
		CreatedAt:        time.Now().UTC(),
		Description:      req.Description,
	}

	if err := h.store.CreateBackupMetadata(bm); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.recordAudit(r, claims.Username, "backup.create", "backup", bm.ID, fmt.Sprintf("bytes=%d sha256=%s", bm.SizeBytes, sha256Str))

	// Return the backup file
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+bm.Filename+"\"")
	w.Header().Set("X-Backup-SHA256", sha256Str)
	w.Header().Set("X-Backup-ID", bm.ID)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(jsonData)
}

// handleRestore restores a full database from backup
// POST /api/v1/restore - Superadmin only
func (h *Handler) handleRestore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Require superadmin for restore
	claims, ok := h.requireRoleAuth(w, r, model.RoleSuperAdmin)
	if !ok {
		return
	}

	// Read the backup file from multipart form
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20) // 100MB max
	err := r.ParseMultipartForm(100 << 20)
	if err != nil {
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

	// Verify SHA256 if provided
	expectedSHA := r.FormValue("sha256")
	if expectedSHA != "" {
		hash := sha256.Sum256(jsonData)
		actualSHA := hex.EncodeToString(hash[:])
		if !strings.EqualFold(actualSHA, expectedSHA) {
			writeError(w, http.StatusBadRequest, "SHA256 mismatch: expected "+expectedSHA+", got "+actualSHA)
			return
		}
	}

	// Deserialize snapshot
	var snap model.StateSnapshot
	if err := json.Unmarshal(jsonData, &snap); err != nil {
		writeError(w, http.StatusBadRequest, "invalid backup format: "+err.Error())
		return
	}

	// Import the snapshot
	if err := h.store.ImportFullSnapshot(snap); err != nil {
		writeError(w, http.StatusInternalServerError, "restore failed: "+err.Error())
		return
	}

	// Audit log
	_ = h.store.WriteAuditLog(&model.AuditLogEntry{
		ID:            "audit-" + time.Now().UTC().Format("20060102-150405") + "-" + randomString(8),
		Timestamp:     time.Now().UTC(),
		ActorUsername: claims.Username,
		Action:        "restore_backup",
		TargetType:    "database",
		Details:       fmt.Sprintf("Restored backup with %d devices, %d observations, %d routers, %d users", len(snap.Devices), len(snap.Observations), len(snap.Routers), len(snap.Users)),
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "restored",
		"devices":      len(snap.Devices),
		"observations": len(snap.Observations),
		"routers":      len(snap.Routers),
		"users":        len(snap.Users),
	})
}

// handleListBackups lists available backup metadata
// GET /api/v1/backups - Admin+ can list backups
func (h *Handler) handleListBackups(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Require admin+ for listing backups
	if _, ok := h.requireAuthForAdminPlus(w, r); !ok {
		return
	}

	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}

	backups, err := h.store.ListBackupMetadata(limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"backups": backups})
}

// randomString generates a random string for IDs
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err == nil {
		for i := range b {
			b[i] = letters[int(b[i])%len(letters)]
		}
		return string(b)
	}
	// Fall back to a time-derived value if the system entropy source fails.
	seed := strconv.FormatInt(time.Now().UnixNano(), 36)
	for i := range b {
		b[i] = seed[i%len(seed)]
	}
	return string(b)
}

// --- AV-025: classification source management ---

// handleClassificationSources lists and creates rule sources. A source is a named, versioned
// set of domain rules with an authority label; RADAR records provenance and never claims that
// a third-party list is accurate.
func (h *Handler) handleClassificationSources(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
			return
		}
		includeDisabled := r.URL.Query().Get("includeDisabled") == "true"
		sources, err := h.store.ListClassificationSources(includeDisabled)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if sources == nil {
			sources = []model.ClassificationSource{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"sources": sources})

	case http.MethodPost:
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
			return
		}
		var req struct {
			model.ClassificationSource
			Rules []struct {
				Suffix     string     `json:"suffix"`
				Category   string     `json:"category"`
				Confidence string     `json:"confidence"`
				ExpiresAt  *time.Time `json:"expiresAt"`
			} `json:"rules"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		source := req.ClassificationSource
		if strings.TrimSpace(source.ID) == "" {
			source.ID = "src-" + strings.ToLower(randomString(10))
		}
		if strings.TrimSpace(source.Kind) == "" {
			source.Kind = "custom"
		}
		if strings.TrimSpace(source.Authority) == "" {
			source.Authority = "operator-supplied"
		}
		if err := h.store.UpsertClassificationSource(source); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		created := 0
		for _, rule := range req.Rules {
			err := h.store.UpsertClassificationRule(model.ClassificationRule{
				ID:         "rule-" + strings.ToLower(randomString(12)),
				SourceID:   source.ID,
				Suffix:     rule.Suffix,
				Category:   rule.Category,
				Confidence: rule.Confidence,
				ExpiresAt:  rule.ExpiresAt,
			})
			if err != nil {
				continue
			}
			created++
		}
		h.reloadClassifier()
		h.audit(claims, r, "classification.source.upsert", "classification_source", source.ID,
			fmt.Sprintf("source saved with %d rule(s)", created))
		writeJSON(w, http.StatusCreated, map[string]any{"source": source, "ruleCount": created})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleClassificationSource reads, updates and deletes one source, and manages its rules.
// Path forms: /api/v1/classification/sources/{id} and .../{id}/rules/{ruleID}
func (h *Handler) handleClassificationSource(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/classification/sources/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusBadRequest, "source id is required")
		return
	}
	sourceID := parts[0]

	// Rule sub-resource.
	if len(parts) >= 2 && parts[1] == "rules" {
		if len(parts) == 2 {
			if r.Method != http.MethodPost {
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}
			claims, ok := h.requireAuthForAdminPlus(w, r)
			if !ok {
				return
			}
			if src, err := h.store.GetClassificationSource(sourceID); err != nil || src == nil {
				writeError(w, http.StatusNotFound, "classification source not found")
				return
			}
			var rule model.ClassificationRule
			if err := decodeJSON(w, r, &rule); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			rule.SourceID = sourceID
			if strings.TrimSpace(rule.ID) == "" {
				rule.ID = "rule-" + strings.ToLower(randomString(12))
			}
			if err := h.store.UpsertClassificationRule(rule); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			h.reloadClassifier()
			h.audit(claims, r, "classification.rule.upsert", "classification_rule", rule.ID, "rule saved")
			writeJSON(w, http.StatusCreated, map[string]any{"rule": rule})
			return
		}

		ruleID := parts[2]
		if r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
			return
		}
		deleted, err := h.store.DeleteClassificationRule(ruleID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if !deleted {
			writeError(w, http.StatusNotFound, "classification rule not found")
			return
		}
		h.reloadClassifier()
		h.audit(claims, r, "classification.rule.delete", "classification_rule", ruleID, "rule deleted")
		writeJSON(w, http.StatusOK, map[string]any{"deleted": ruleID})
		return
	}

	switch r.Method {
	case http.MethodGet:
		if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
			return
		}
		source, err := h.store.GetClassificationSource(sourceID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if source == nil {
			writeError(w, http.StatusNotFound, "classification source not found")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"source": source})

	case http.MethodPut:
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
			return
		}
		var source model.ClassificationSource
		if err := decodeJSON(w, r, &source); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		source.ID = sourceID
		if err := h.store.UpsertClassificationSource(source); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.reloadClassifier()
		h.audit(claims, r, "classification.source.upsert", "classification_source", sourceID, "source updated")
		writeJSON(w, http.StatusOK, map[string]any{"source": source})

	case http.MethodDelete:
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
			return
		}
		deleted, err := h.store.DeleteClassificationSource(sourceID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if !deleted {
			writeError(w, http.StatusNotFound, "classification source not found")
			return
		}
		h.reloadClassifier()
		h.audit(claims, r, "classification.source.delete", "classification_source", sourceID, "source deleted")
		writeJSON(w, http.StatusOK, map[string]any{"deleted": sourceID})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

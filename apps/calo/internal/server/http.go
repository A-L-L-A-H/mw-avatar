package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/avatar-workshop/calo/internal/registry"
	"github.com/avatar-workshop/calo/internal/router"
)

const maxBodyBytes = 128 << 10

// Handler serves CALO's OpenAI-compatible public AI router API (default 127.0.0.1:8789).
type Handler struct {
	engine *router.Engine
	mux    *http.ServeMux
}

// NewHandler constructs the standalone CALO HTTP router.
func NewHandler(engine *router.Engine) *Handler {
	h := &Handler{
		engine: engine,
		mux:    http.NewServeMux(),
	}
	h.mux.HandleFunc("/api/v1/health", h.handleHealth)
	h.mux.HandleFunc("/v1/models", h.handleModels)
	h.mux.HandleFunc("/v1/keys/guest", h.handleGuestKey)
	h.mux.HandleFunc("/v1/keys/quota", h.handleQuota)
	h.mux.HandleFunc("/v1/chat/completions", h.handleChatCompletions)
	return h
}

// ServeHTTP sets baseline security headers before handling routes.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	mode := "routing-simulator"
	if h.engine.HasLiveUpstream() {
		mode = "live-gemini"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "calo-go",
		"version": registry.Version,
		"mode":    mode,
		"aliases": len(registry.DefaultAliases()),
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Handler) handleModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	aliases := registry.DefaultAliases()
	data := make([]map[string]any, 0, len(aliases))
	now := time.Now().UTC().Unix()
	for _, a := range aliases {
		data = append(data, map[string]any{
			"id":               a.ID,
			"object":           "model",
			"created":          now,
			"owned_by":         "avatar-calo-06s",
			"title":            a.Title,
			"primary_upstream": a.PrimaryUpstream,
			"fallback":         a.FallbackUpstream,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"object": "list",
		"data":   data,
	})
}

func (h *Handler) handleGuestKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	quota := h.engine.Limiter().MintGuestKey(time.Now().UTC())
	writeJSON(w, http.StatusCreated, map[string]any{
		"key":   quota.Key,
		"quota": quota,
	})
}

func (h *Handler) handleQuota(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	key := extractBearerOrQuery(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"quota":  h.engine.Limiter().Inspect(key, time.Now().UTC()),
		"traces": h.engine.Traces(),
	})
}

func (h *Handler) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req router.ChatRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	key := extractBearerOrQuery(r)
	result, quota, status, err := h.engine.Route(r.Context(), key, req, time.Now().UTC())

	w.Header().Set("X-RateLimit-Limit-Minute", fmt.Sprintf("%d", quota.RpmLimit))
	w.Header().Set("X-RateLimit-Remaining-Minute", fmt.Sprintf("%d", quota.RpmRemaining))
	w.Header().Set("X-RateLimit-Limit-Day", fmt.Sprintf("%d", quota.DailyLimit))
	w.Header().Set("X-RateLimit-Remaining-Day", fmt.Sprintf("%d", quota.DailyRemaining))

	if err != nil {
		if status == http.StatusTooManyRequests {
			w.Header().Set("Retry-After", fmt.Sprintf("%d", quota.RetryAfterSec))
		}
		writeJSON(w, status, map[string]any{
			"error": map[string]any{
				"message": err.Error(),
				"type":    "calo_gateway_error",
				"code":    status,
			},
			"quota": quota,
		})
		return
	}

	w.Header().Set("X-Calo-Alias", result.Calo.Alias)
	w.Header().Set("X-Calo-Upstream", result.Calo.UpstreamModel)
	w.Header().Set("X-Calo-Mode", result.Calo.ExecutionMode)
	if result.Calo.Failover {
		w.Header().Set("X-Calo-Failover", "rerouted")
	} else {
		w.Header().Set("X-Calo-Failover", "direct")
	}
	writeJSON(w, http.StatusOK, result)
}

func extractBearerOrQuery(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(raw) >= 7 && strings.EqualFold(raw[:7], "Bearer ") {
		return strings.TrimSpace(raw[7:])
	}
	if q := strings.TrimSpace(r.URL.Query().Get("key")); q != "" {
		return q
	}
	return "calo-guest-public"
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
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

package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

func (h *Handler) handleSites(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"sites": h.store.ListSites()})
	case http.MethodPost:
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
			return
		}
		var site model.Site
		if err := decodeJSON(w, r, &site); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		saved, err := h.store.UpsertSite(site)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.audit(claims, r, "site.upsert", "site", saved.ID, "site saved")
		writeJSON(w, http.StatusOK, map[string]any{"site": saved, "sites": h.store.ListSites()})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleSiteSubresource(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/sites/"), "/")
	parts := strings.Split(path, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "site not found")
		return
	}
	siteID := parts[0]
	if len(parts) == 2 && parts[1] == "diagnostics" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
			return
		}
		site, err := h.store.GetSite(siteID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if site == nil {
			writeError(w, http.StatusNotFound, "site not found")
			return
		}
		type routerDiagnostic struct {
			ID                  string     `json:"id"`
			Name                string     `json:"name"`
			Enabled             bool       `json:"enabled"`
			LastCheckedAt       *time.Time `json:"lastCheckedAt,omitempty"`
			LastCheckOK         bool       `json:"lastCheckOk"`
			LastCheckNote       string     `json:"lastCheckNote,omitempty"`
			SourceHealth        string     `json:"sourceHealth"`
			LastSourceError     string     `json:"lastSourceError,omitempty"`
			ConsecutiveFailures int        `json:"consecutiveFailures"`
		}
		diagnostics := make([]routerDiagnostic, 0)
		enabled, healthy, failing := 0, 0, 0
		for _, profile := range h.store.ListRouters() {
			if profile.SiteID != siteID {
				continue
			}
			if profile.Enabled {
				enabled++
			}
			health, lastError, failures, healthErr := h.store.GetRouterSourceHealth(profile.ID)
			if healthErr != nil {
				writeError(w, http.StatusInternalServerError, healthErr.Error())
				return
			}
			if profile.Enabled && profile.LastCheckOK {
				healthy++
			}
			if profile.Enabled && !profile.LastCheckOK && (!profile.LastCheckedAt.IsZero() || failures > 0) {
				failing++
			}
			var lastCheckedAt *time.Time
			if !profile.LastCheckedAt.IsZero() {
				checkedAt := profile.LastCheckedAt
				lastCheckedAt = &checkedAt
			}
			diagnostics = append(diagnostics, routerDiagnostic{
				ID: profile.ID, Name: profile.Name, Enabled: profile.Enabled,
				LastCheckedAt: lastCheckedAt, LastCheckOK: profile.LastCheckOK,
				LastCheckNote: profile.LastCheckNote, SourceHealth: health,
				LastSourceError: lastError, ConsecutiveFailures: failures,
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"site":    site,
			"summary": map[string]int{"routers": len(diagnostics), "enabled": enabled, "healthy": healthy, "failing": failing},
			"routers": diagnostics,
		})
		return
	}
	if len(parts) == 2 && parts[1] == "routers" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
			return
		}
		site, err := h.store.GetSite(siteID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if site == nil {
			writeError(w, http.StatusNotFound, "site not found")
			return
		}
		routers := make([]model.RouterProfile, 0)
		for _, profile := range h.store.ListRouters() {
			if profile.SiteID == siteID {
				routers = append(routers, profile)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"site": site, "routers": routers})
		return
	}
	if len(parts) != 1 {
		writeError(w, http.StatusNotFound, "site resource not found")
		return
	}

	switch r.Method {
	case http.MethodGet:
		if _, ok := h.requireAuthForViewerPlus(w, r); !ok {
			return
		}
		site, err := h.store.GetSite(siteID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if site == nil {
			writeError(w, http.StatusNotFound, "site not found")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"site": site})
	case http.MethodPut:
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
			return
		}
		var site model.Site
		if err := decodeJSON(w, r, &site); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		site.ID = siteID
		saved, err := h.store.UpsertSite(site)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.audit(claims, r, "site.upsert", "site", saved.ID, "site updated")
		writeJSON(w, http.StatusOK, map[string]any{"site": saved})
	case http.MethodDelete:
		claims, ok := h.requireAuthForAdminPlus(w, r)
		if !ok {
			return
		}
		deleted, err := h.store.DeleteSite(siteID)
		if err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if !deleted {
			writeError(w, http.StatusNotFound, "site not found")
			return
		}
		h.audit(claims, r, "site.delete", "site", siteID, "site deleted")
		writeJSON(w, http.StatusOK, map[string]any{"deleted": siteID})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

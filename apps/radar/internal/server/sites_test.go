package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
)

// AV-027 — site CRUD endpoints are exposed, and routers can be grouped and listed per site.

func newSiteTestHandler(t *testing.T) (*Handler, *store.MemoryStore) {
	t.Helper()
	st, err := store.New("", false)
	if err != nil {
		t.Fatalf("init store: %v", err)
	}
	return NewHandler(st), st
}

func TestSiteAPICrud(t *testing.T) {
	h, _ := newSiteTestHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/sites", bytes.NewBufferString(`{"id":"site-hq","name":"Headquarters","location":"Jakarta"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/sites status = %d (%s); want 200", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/sites", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/sites status = %d; want 200", rec.Code)
	}
	var list struct {
		Sites []model.Site `json:"sites"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatalf("decode sites: %v", err)
	}
	if len(list.Sites) != 1 || list.Sites[0].ID != "site-hq" {
		t.Fatalf("sites = %+v", list.Sites)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/sites/site-hq", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET site status = %d; want 200", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPut, "/api/v1/sites/site-hq", bytes.NewBufferString(`{"name":"HQ Renamed","location":"Bandung"}`))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT site status = %d (%s); want 200", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/sites/site-missing", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET missing site status = %d; want 404", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/v1/sites/site-hq", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE site status = %d (%s); want 200", rec.Code, rec.Body.String())
	}
}

func TestSiteRouterGrouping(t *testing.T) {
	h, st := newSiteTestHandler(t)

	if _, err := st.UpsertSite(model.Site{ID: "site-a", Name: "Site A"}); err != nil {
		t.Fatalf("upsert site: %v", err)
	}
	if _, err := st.UpsertRouter(model.RouterProfile{
		ID: "rtr-a", Name: "Edge A", Vendor: "mikrotik", Host: "192.0.2.1",
		Protocol: "http", Port: 80, PollIntervalSec: 60, Enabled: true, SiteID: "site-a",
	}); err != nil {
		t.Fatalf("upsert router: %v", err)
	}
	if _, err := st.UpsertRouter(model.RouterProfile{
		ID: "rtr-b", Name: "Edge B", Vendor: "mikrotik", Host: "192.0.2.2",
		Protocol: "http", Port: 80, PollIntervalSec: 60, Enabled: true,
	}); err != nil {
		t.Fatalf("upsert router b: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/routers?siteId=site-a", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET filtered routers status = %d; want 200", rec.Code)
	}
	var filtered struct {
		Routers []model.RouterProfile `json:"routers"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&filtered); err != nil {
		t.Fatalf("decode routers: %v", err)
	}
	if len(filtered.Routers) != 1 || filtered.Routers[0].ID != "rtr-a" {
		t.Fatalf("filtered routers = %+v", filtered.Routers)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/sites/site-a/routers", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET site routers status = %d (%s); want 200", rec.Code, rec.Body.String())
	}
	var scoped struct {
		Routers []model.RouterProfile `json:"routers"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&scoped); err != nil {
		t.Fatalf("decode site routers: %v", err)
	}
	if len(scoped.Routers) != 1 || scoped.Routers[0].ID != "rtr-a" {
		t.Fatalf("site routers = %+v", scoped.Routers)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/sites/site-a/diagnostics", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET site diagnostics status = %d (%s); want 200", rec.Code, rec.Body.String())
	}
	var diagnostics struct {
		Summary struct {
			Routers int `json:"routers"`
			Enabled int `json:"enabled"`
		} `json:"summary"`
		Routers []struct {
			ID           string `json:"id"`
			SourceHealth string `json:"sourceHealth"`
		} `json:"routers"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&diagnostics); err != nil {
		t.Fatalf("decode diagnostics: %v", err)
	}
	if diagnostics.Summary.Routers != 1 || diagnostics.Summary.Enabled != 1 || len(diagnostics.Routers) != 1 || diagnostics.Routers[0].ID != "rtr-a" {
		t.Fatalf("unexpected diagnostics: %+v", diagnostics)
	}
}

func TestDeleteSiteWithAssignedRoutersIsRefused(t *testing.T) {
	h, st := newSiteTestHandler(t)
	if _, err := st.UpsertSite(model.Site{ID: "site-a", Name: "Site A"}); err != nil {
		t.Fatalf("upsert site: %v", err)
	}
	if _, err := st.UpsertRouter(model.RouterProfile{
		ID: "rtr-a", Name: "Edge A", Vendor: "mikrotik", Host: "192.0.2.1",
		Protocol: "http", Port: 80, PollIntervalSec: 60, Enabled: true, SiteID: "site-a",
	}); err != nil {
		t.Fatalf("upsert router: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/sites/site-a", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("DELETE assigned site status = %d (%s); want 409", rec.Code, rec.Body.String())
	}
}

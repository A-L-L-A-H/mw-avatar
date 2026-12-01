package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
)

func TestHTTPHandlers(t *testing.T) {
	st, err := store.New("", true)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}
	h := NewHandler(st)

	// 1. Overview
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/overview status = %d; want 200", rec.Code)
	}
	var overview model.Overview
	if err := json.NewDecoder(rec.Body).Decode(&overview); err != nil {
		t.Fatalf("failed to decode overview: %v", err)
	}
	if overview.ActiveDevices == 0 || overview.TotalSignals == 0 {
		t.Fatalf("expected seeded overview data")
	}

	// 1a. Built-in desktop UI
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d; want 200", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "Selamat datang di RADAR") && !strings.Contains(body, `id="root"`) {
		t.Fatalf("expected built-in or React UI onboarding shell")
	}

	// 2. Classify
	body := bytes.NewBufferString(`{"domain":"api.github.com"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/classify", body)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/classify status = %d; want 200", rec.Code)
	}

	// 3. Ingest MikroTik log (unclaimed local mode remains backward-compatible)
	ingestBody := bytes.NewBufferString(`{"router":"rb5009-test","rawLog":"dns,packet query from 192.168.88.99: #501 api.github.com. A"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/ingest", ingestBody)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/ingest status = %d; want 200", rec.Code)
	}

	// 4. Reject empty classify input
	badBody := bytes.NewBufferString(`{"domain":""}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/classify", badBody)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty domain, got %d", rec.Code)
	}
}

func TestSetupAuthLockoutAndLegacyMigration(t *testing.T) {
	dir := t.TempDir()
	stateFile := filepath.Join(dir, "radar-state.json")

	// Write a v0.1.0 legacy state file without setup or superuser fields
	legacyJSON := `{"version":"0.1.0","devices":[{"id":"dev-1","ip":"192.168.88.10","label":"Legacy Desk"}],"observations":[]}`
	if err := os.WriteFile(stateFile, []byte(legacyJSON), 0o600); err != nil {
		t.Fatalf("write legacy snapshot failed: %v", err)
	}

	st, err := store.New(stateFile, false)
	if err != nil {
		t.Fatalf("load legacy state failed: %v", err)
	}
	devices, _ := st.Snapshot()
	if len(devices) != 1 || devices[0].Label != "Legacy Desk" {
		t.Fatalf("expected legacy device to be preserved without data loss")
	}
	setupState, hasSuperuser, _ := st.SetupStatus()
	if !setupState.LegacyDetected || hasSuperuser {
		t.Fatalf("expected legacyDetected=true and hasSuperuser=false")
	}

	h := NewHandler(st)

	// Complete first-run setup with initial router
	setupPayload := `{
		"username": "operator",
		"email": "ops@avatar.net.id",
		"password": "radar-secure-password-2026",
		"initialRouter": {"name":"Office RB5009","host":"192.168.88.1","protocol":"http","port":80,"pollIntervalSec":60}
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(setupPayload))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 from setup/complete, got %d: %s", rec.Code, rec.Body.String())
	}
	var setupResp struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&setupResp)
	if setupResp.Token == "" {
		t.Fatalf("expected session token after setup")
	}

	// Second setup attempt must be locked out with 409 Conflict
	req = httptest.NewRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(setupPayload))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate setup, got %d", rec.Code)
	}

	// Mutating endpoint without Bearer token must be rejected with 401
	req = httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewBufferString(`{"router":"r1","rawLog":"dns,packet query from 192.168.88.20: #1 example.com. A"}`))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated ingest after setup, got %d", rec.Code)
	}

	// Mutating endpoint with valid Bearer token must succeed
	req = httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewBufferString(`{"router":"r1","rawLog":"dns,packet query from 192.168.88.20: #1 example.com. A"}`))
	req.Header.Set("Authorization", "Bearer "+setupResp.Token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on authenticated ingest, got %d", rec.Code)
	}
}

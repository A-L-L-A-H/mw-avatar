package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// AV-015 — the HTTP boundary must accept a plaintext runtime password, never echo credentials
// back, never accept client-supplied ciphertext, and record the change in the audit log.

func TestRouterUpsertEncryptsPasswordAndAudits(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	token := issueToken(t, h, "root", model.RoleSuperAdmin, time.Now())

	body := map[string]any{
		"id":              "rtr-core",
		"name":            "core",
		"vendor":          "mikrotik",
		"host":            "192.0.2.10",
		"protocol":        "http",
		"username":        "admin",
		"pollIntervalSec": 60,
		"enabled":         true,
		"runtimePassword": "hunter2-router",
		// A client must not be able to plant ciphertext of its choosing.
		"encryptedPassword": "attacker-supplied-ciphertext",
	}
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routers", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "hunter2-router") ||
		strings.Contains(rec.Body.String(), "encryptedPassword") ||
		strings.Contains(rec.Body.String(), "attacker-supplied-ciphertext") {
		t.Fatalf("response leaked or accepted credentials: %s", rec.Body.String())
	}

	got, err := st.GetRouterWithCredentials("rtr-core")
	if err != nil || got == nil {
		t.Fatalf("get router: %v", err)
	}
	if got.RuntimePassword != "hunter2-router" {
		t.Fatalf("stored password = %q, want the submitted runtimePassword", got.RuntimePassword)
	}

	entries, err := st.GetAuditLog(10, 0)
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	found := false
	for _, e := range entries {
		if e.Action == "router.upsert" && e.TargetID == "rtr-core" && e.ActorUsername == "root" {
			found = true
		}
	}
	if !found {
		t.Fatalf("router.upsert audit entry missing; got %d entries", len(entries))
	}
}

func TestUserCreateIsAudited(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	token := issueToken(t, h, "root", model.RoleSuperAdmin, time.Now())

	payload, _ := json.Marshal(map[string]any{
		"username": "analyst1",
		"email":    "analyst1@example.test",
		"password": "another-strong-password",
		"role":     "analyst",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	entries, err := st.GetAuditLog(10, 0)
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	found := false
	for _, e := range entries {
		if e.Action == "user.create" && strings.Contains(e.Details, "analyst") {
			found = true
		}
	}
	if !found {
		t.Fatalf("user.create audit entry missing; got %d entries", len(entries))
	}
}

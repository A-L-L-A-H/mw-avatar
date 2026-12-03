package server

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avatar-workshop/radar/internal/store"
)

const testSetupPayload = `{
	"username": "operator",
	"email": "ops@avatar.net.id",
	"password": "radar-secure-password-2026"
}`

// failingStore reports a database failure through Ping while delegating everything else.
type failingStore struct {
	store.Store
}

func (failingStore) Ping() error { return errors.New("database unavailable") }

func TestRemotePreSetupIsDenied(t *testing.T) {
	st, err := store.New("", false)
	if err != nil {
		t.Fatalf("init store: %v", err)
	}
	h := NewHandler(st)

	cases := []struct {
		name string
		req  *http.Request
	}{
		{"remote", remoteRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(testSetupPayload))},
		{"proxied", proxiedRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(testSetupPayload))},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, tc.req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s setup/complete status = %d; want 403", tc.name, rec.Code)
		}
	}

	// Read endpoints must also refuse an unclaimed instance to non-local callers.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, remoteRequest(http.MethodGet, "/api/v1/overview", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("remote overview status = %d; want 401", rec.Code)
	}

	// A direct local operator can still claim the instance.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(testSetupPayload)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("local setup/complete status = %d; want 201: %s", rec.Code, rec.Body.String())
	}
}

func TestSetupTokenRequiredWhenConfigured(t *testing.T) {
	t.Setenv("RADAR_SETUP_TOKEN", "setup-token-123")

	st, err := store.New("", false)
	if err != nil {
		t.Fatalf("init store: %v", err)
	}
	h := NewHandler(st)

	req := proxiedRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(testSetupPayload))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("missing setup token status = %d; want 403", rec.Code)
	}

	req = proxiedRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(testSetupPayload))
	req.Header.Set("X-Setup-Token", "wrong")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("wrong setup token status = %d; want 403", rec.Code)
	}

	req = proxiedRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(testSetupPayload))
	req.Header.Set("X-Setup-Token", "setup-token-123")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("valid setup token status = %d; want 201: %s", rec.Code, rec.Body.String())
	}
}

func TestHealthReportsDatabaseFailure(t *testing.T) {
	st, err := store.New("", false)
	if err != nil {
		t.Fatalf("init store: %v", err)
	}
	h := NewHandler(failingStore{Store: st})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/health", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("health status = %d; want 503", rec.Code)
	}
}

func TestLoginIsRateLimited(t *testing.T) {
	st, err := store.New("", false)
	if err != nil {
		t.Fatalf("init store: %v", err)
	}
	h := NewHandler(st)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(testSetupPayload)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup status = %d; want 201: %s", rec.Code, rec.Body.String())
	}

	var lastCode int
	for i := 0; i < 11; i++ {
		body := bytes.NewBufferString(`{"username":"operator","password":"wrong-password"}`)
		req := remoteRequest(http.MethodPost, "/api/v1/auth/login", body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		lastCode = rec.Code
	}
	if lastCode != http.StatusTooManyRequests {
		t.Fatalf("login attempt 11 status = %d; want 429", lastCode)
	}
}

func TestAPITokenGrantsAccess(t *testing.T) {
	t.Setenv("RADAR_API_TOKEN", "machine-token-456")

	st, err := store.New("", false)
	if err != nil {
		t.Fatalf("init store: %v", err)
	}
	h := NewHandler(st)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodPost, "/api/v1/setup/complete", bytes.NewBufferString(testSetupPayload)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup status = %d; want 201: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, remoteRequest(http.MethodGet, "/api/v1/overview", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated overview status = %d; want 401", rec.Code)
	}

	req := remoteRequest(http.MethodGet, "/api/v1/overview", nil)
	req.Header.Set("Authorization", "Bearer machine-token-456")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("api-token overview status = %d; want 200: %s", rec.Code, rec.Body.String())
	}
}

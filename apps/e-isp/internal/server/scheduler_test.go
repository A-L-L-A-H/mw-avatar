package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/avatar-workshop/e-isp/internal/eisp"
)

var testNotificationKey = []byte("test-only-eisp-notification-key-32bytes")

func TestSchedulerEndpointsFailClosedWithoutNotificationKey(t *testing.T) {
	ledger, err := eisp.NewLedger("", true)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	handler := NewHandler(ledger, nil, "", nil)

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/eisp/scheduler/run", `{"period":"2026-12"}`},
		{http.MethodGet, "/api/v1/eisp/notifications/overdue", ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s: got status %d, want %d", tc.method, tc.path, res.Code, http.StatusServiceUnavailable)
		}
	}
}

func TestSchedulerEndpointUsesAuthAndEmitsNoSubscriberPII(t *testing.T) {
	ledger, err := eisp.NewLedger("", true)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	handler := NewHandler(ledger, nil, "scheduler-secret", testNotificationKey)
	body := `{"period":"2026-12"}`

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodPost, "/api/v1/eisp/scheduler/run", strings.NewReader(body)))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("missing API token: got status %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/eisp/scheduler/run", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer scheduler-secret")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("authorized scheduler run: got status %d, body %s", res.Code, res.Body.String())
	}

	snapshot := ledger.Snapshot(time.Now().UTC())
	output := strings.ToLower(res.Body.String())
	for _, subscriber := range snapshot.Subscribers {
		for _, privateValue := range []string{subscriber.Name, subscriber.Username, subscriber.Phone, subscriber.IP, subscriber.MAC} {
			if privateValue != "" && strings.Contains(output, strings.ToLower(privateValue)) {
				t.Fatalf("scheduler response leaked subscriber field value %q", privateValue)
			}
		}
	}
}

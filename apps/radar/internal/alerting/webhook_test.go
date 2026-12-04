package alerting

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestNewWebhookDispatcherFromEnv(t *testing.T) {
	t.Setenv(WebhookEnv, "")
	t.Setenv(RadarWebhookEnv, "")
	if got := NewWebhookDispatcherFromEnv(); got != nil {
		t.Fatal("unconfigured dispatcher should be nil")
	}

	t.Setenv(WebhookEnv, "https://primary.example/hook")
	t.Setenv(RadarWebhookEnv, "https://alias.example/hook")
	if got := NewWebhookDispatcherFromEnv(); got == nil || got.endpoint != "https://primary.example/hook" {
		t.Fatalf("primary env not preferred: %#v", got)
	}

	t.Setenv(WebhookEnv, "")
	if got := NewWebhookDispatcherFromEnv(); got == nil || got.endpoint != "https://alias.example/hook" {
		t.Fatalf("alias env not used: %#v", got)
	}
}

func TestDispatchPayloadAndMethod(t *testing.T) {
	var gotURL string
	var gotBody []byte
	d := NewWebhookDispatcher("https://alerts.example/hook", func(_ context.Context, endpoint string, body []byte) error {
		gotURL, gotBody = endpoint, body
		return nil
	})
	when := time.Date(2026, 12, 4, 6, 0, 0, 0, time.UTC)
	event := RouterHealthEvent{
		RouterID:            "r1",
		Health:              "unhealthy",
		LastError:           "dial timeout",
		ConsecutiveFailures: 3,
		Timestamp:           when,
	}
	if err := d.Dispatch(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if gotURL != "https://alerts.example/hook" {
		t.Fatalf("unexpected endpoint %q", gotURL)
	}
	var decoded RouterHealthEvent
	if err := json.Unmarshal(gotBody, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Event != "radar.router.health_changed" || decoded.RouterID != "r1" ||
		decoded.Health != "unhealthy" || decoded.LastError != "dial timeout" ||
		decoded.ConsecutiveFailures != 3 || !decoded.Timestamp.Equal(when) {
		t.Fatalf("unexpected payload %#v", decoded)
	}
}

func TestDispatchRejectsUnsafeURLs(t *testing.T) {
	for _, endpoint := range []string{
		"file:///etc/passwd",
		"https://user:pass@alerts.example/hook",
		"://",
		"",
	} {
		d := NewWebhookDispatcher(endpoint, nil)
		if d == nil {
			continue
		}
		if err := d.Dispatch(context.Background(), RouterHealthEvent{}); err == nil {
			t.Fatalf("expected error for %q", endpoint)
		}
	}
}

func TestDispatchHTTPStatus(t *testing.T) {
	serverSuccess := newTestServer(t, http.StatusNoContent)
	d := NewWebhookDispatcher(serverSuccess.URL, nil)
	if err := d.Dispatch(context.Background(), RouterHealthEvent{RouterID: "r1"}); err != nil {
		t.Fatal(err)
	}

	serverFailure := newTestServer(t, http.StatusInternalServerError)
	d = NewWebhookDispatcher(serverFailure.URL, nil)
	if err := d.Dispatch(context.Background(), RouterHealthEvent{RouterID: "r1"}); err == nil {
		t.Fatal("expected non-2xx status error")
	}
}

func TestNilDispatcherIsNoOp(t *testing.T) {
	var d *WebhookDispatcher
	if err := d.Dispatch(context.Background(), RouterHealthEvent{}); err != nil {
		t.Fatal(err)
	}
}

func newTestServer(t *testing.T, status int) *httptestServer {
	t.Helper()
	return newHTTPTestServer(t, status)
}

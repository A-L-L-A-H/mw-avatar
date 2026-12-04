package alerting

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	// Primary variable is shared with the web service; the RADAR-prefixed name is
	// accepted as an installation-specific alias.
	WebhookEnv      = "AVATAR_ALERT_WEBHOOK_URL"
	RadarWebhookEnv = "RADAR_ALERT_WEBHOOK_URL"
)

// RouterHealthEvent is the minimal, non-PII payload emitted when a router's
// source health changes. Router identifiers and error notes are opaque values
// from the local installation; no credentials or device details are included.
type RouterHealthEvent struct {
	Event               string    `json:"event"`
	RouterID            string    `json:"router_id"`
	Health              string    `json:"health"`
	LastError           string    `json:"last_error"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	Timestamp           time.Time `json:"timestamp"`
}

// Dispatcher is the small interface used by the poller. A nil dispatcher is a
// no-op, which keeps tests and unconfigured installations side-effect free.
type Dispatcher interface {
	Dispatch(ctx context.Context, event RouterHealthEvent) error
}

// Sender is the function signature used by WebhookDispatcher for tests.
type Sender func(ctx context.Context, endpoint string, body []byte) error

// WebhookDispatcher POSTs health transitions to an operator-controlled URL.
type WebhookDispatcher struct {
	endpoint string
	client   *http.Client
	sender   Sender
}

// NewWebhookDispatcherFromEnv returns nil when no webhook URL is configured.
func NewWebhookDispatcherFromEnv() *WebhookDispatcher {
	endpoint := strings.TrimSpace(os.Getenv(WebhookEnv))
	if endpoint == "" {
		endpoint = strings.TrimSpace(os.Getenv(RadarWebhookEnv))
	}
	if endpoint == "" {
		return nil
	}
	return NewWebhookDispatcher(endpoint, nil)
}

// NewWebhookDispatcher builds a dispatcher. A nil sender uses HTTP POST.
func NewWebhookDispatcher(endpoint string, sender Sender) *WebhookDispatcher {
	if strings.TrimSpace(endpoint) == "" {
		return nil
	}
	return &WebhookDispatcher{
		endpoint: endpoint,
		client:   &http.Client{Timeout: 5 * time.Second},
		sender:   sender,
	}
}

// Dispatch validates the endpoint on every send. Configuration and per-send
// validation both reject non-HTTP(S) URLs so runtime overrides cannot smuggle
// file:// or other dangerous schemes into the daemon.
func (d *WebhookDispatcher) Dispatch(ctx context.Context, event RouterHealthEvent) error {
	if d == nil {
		return nil
	}
	if err := validateEndpoint(d.endpoint); err != nil {
		return err
	}
	event.Event = "radar.router.health_changed"
	event.Timestamp = event.Timestamp.UTC()
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal router health event: %w", err)
	}
	if d.sender != nil {
		return d.sender(ctx, d.endpoint, body)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create router health webhook request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "AVATAR-RADAR-Alert/1.0")
	req.Header.Set("X-Avatar-Event", "radar.router.health_changed")
	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("router health webhook: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("router health webhook: unexpected HTTP status %d", resp.StatusCode)
	}
	return nil
}

func validateEndpoint(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return errors.New("alert webhook URL is malformed")
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.New("alert webhook URL must use http or https")
	}
	// Credentials embedded in a webhook URL tend to leak into logs and error
	// messages; require the operator to supply authentication another way.
	if parsed.User != nil {
		return errors.New("alert webhook URL must not contain credentials")
	}
	return nil
}

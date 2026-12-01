package radarclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// RouterProfile is the minimal router contract consumed from RADAR.
type RouterProfile struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Host    string `json:"host"`
	Vendor  string `json:"vendor"`
	Enabled bool   `json:"enabled"`
}

// Device is the minimal discovered device contract consumed from RADAR.
type Device struct {
	ID           string `json:"id"`
	IP           string `json:"ip"`
	MAC          string `json:"mac"`
	Hostname     string `json:"hostname"`
	Label        string `json:"label"`
	Owner        string `json:"owner"`
	RouterSource string `json:"routerSource"`
}

// DiscoveryPayload holds routers and devices pulled from a running RADAR daemon or snapshot file.
type DiscoveryPayload struct {
	Source  string
	Routers []RouterProfile
	Devices []Device
}

// Client pulls router & client discovery snapshots from apps/radar over local HTTP
// or falls back to reading a local RADAR JSON state file when running fully offline.
type Client struct {
	BaseURL      string
	BearerToken  string
	FallbackFile string
	HTTPClient   *http.Client
}

// New constructs a RADAR discovery client with sensible loopback timeouts.
func New(baseURL, bearerToken, fallbackFile string) *Client {
	return &Client{
		BaseURL:      strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		BearerToken:  strings.TrimSpace(bearerToken),
		FallbackFile: strings.TrimSpace(fallbackFile),
		HTTPClient:   &http.Client{Timeout: 4 * time.Second},
	}
}

// FetchDiscovery reads routers and devices from RADAR HTTP API first, then optional JSON file.
func (c *Client) FetchDiscovery(ctx context.Context) (DiscoveryPayload, error) {
	if c.BaseURL != "" {
		payload, err := c.fetchHTTP(ctx)
		if err == nil {
			return payload, nil
		}
		if c.FallbackFile == "" {
			return DiscoveryPayload{}, err
		}
	}

	if c.FallbackFile != "" {
		return c.readLocalStateFile()
	}

	return DiscoveryPayload{Source: "none"}, nil
}

func (c *Client) fetchHTTP(ctx context.Context) (DiscoveryPayload, error) {
	var payload DiscoveryPayload
	payload.Source = "radar-http"

	var devResp struct {
		Devices []Device `json:"devices"`
	}
	if err := c.getJSON(ctx, c.BaseURL+"/api/v1/devices", &devResp); err != nil {
		return DiscoveryPayload{}, fmt.Errorf("fetch radar devices: %w", err)
	}
	payload.Devices = devResp.Devices

	// Routers endpoint may require admin auth when RADAR onboarding is locked; tolerate 401 cleanly.
	var routerResp struct {
		Routers []RouterProfile `json:"routers"`
	}
	if err := c.getJSON(ctx, c.BaseURL+"/api/v1/routers", &routerResp); err == nil {
		payload.Routers = routerResp.Routers
	}

	return payload, nil
}

func (c *Client) getJSON(ctx context.Context, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if c.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("radar HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

func (c *Client) readLocalStateFile() (DiscoveryPayload, error) {
	raw, err := os.ReadFile(c.FallbackFile)
	if err != nil {
		return DiscoveryPayload{}, fmt.Errorf("read radar state file: %w", err)
	}
	var state struct {
		Routers []RouterProfile `json:"routers"`
		Devices []Device        `json:"devices"`
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return DiscoveryPayload{}, fmt.Errorf("parse radar state file: %w", err)
	}
	return DiscoveryPayload{
		Source:  "radar-file",
		Routers: state.Routers,
		Devices: state.Devices,
	}, nil
}

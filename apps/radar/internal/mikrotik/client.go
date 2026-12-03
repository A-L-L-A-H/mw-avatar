package mikrotik

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/classifier"
	"github.com/avatar-workshop/radar/internal/model"
)

const maxRouterResponseBytes = 4 << 20 // 4 MiB safety bound

// ClientConfig holds RouterOS v7 REST API connection settings.
type ClientConfig struct {
	BaseURL  string
	Username string
	Password string
	Timeout  time.Duration
}

// Client talks to a MikroTik RouterOS v7 REST API (read-only endpoints).
type Client struct {
	baseURL  string
	username string
	password string
	http     *http.Client
}

type routerLease struct {
	Address    string `json:"address"`
	MACAddress string `json:"mac-address"`
	HostName   string `json:"host-name"`
	Server     string `json:"server"`
	Comment    string `json:"comment"`
}

type routerDNSEntry struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Data string `json:"data"`
	TTL  string `json:"ttl"`
}

// NewClient validates the RouterOS base URL and returns a read-only collector client.
func NewClient(cfg ClientConfig) (*Client, error) {
	parsed, err := url.Parse(strings.TrimSpace(cfg.BaseURL))
	if err != nil {
		return nil, fmt.Errorf("invalid RouterOS URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("RouterOS base URL must use http or https")
	}
	if parsed.Host == "" {
		return nil, errors.New("RouterOS base URL must specify a host")
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	return &Client{
		baseURL:  strings.TrimRight(parsed.String(), "/"),
		username: cfg.Username,
		password: cfg.Password,
		http:     &http.Client{Timeout: timeout},
	}, nil
}

// FetchDHCPLeases reads /rest/ip/dhcp-server/lease from RouterOS.
func (c *Client) FetchDHCPLeases(ctx context.Context) ([]model.Device, error) {
	var raw []routerLease
	if err := c.getJSON(ctx, "/rest/ip/dhcp-server/lease", &raw); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	devices := make([]model.Device, 0, len(raw))
	for _, lease := range raw {
		ip := strings.TrimSpace(lease.Address)
		if ip == "" {
			continue
		}
		label := strings.TrimSpace(lease.Comment)
		if label == "" {
			label = strings.TrimSpace(lease.HostName)
		}
		if label == "" {
			label = "Host " + ip
		}
		devices = append(devices, model.Device{
			ID:           DeviceIDFromIP(ip),
			IP:           ip,
			MAC:          strings.ToUpper(strings.TrimSpace(lease.MACAddress)),
			Hostname:     strings.TrimSpace(lease.HostName),
			Label:        label,
			Owner:        "DHCP Mapped",
			Group:        "LAN",
			Interface:    lease.Server,
			LastSeen:     now,
			RouterSource: c.baseURL,
		})
	}
	return devices, nil
}

// FetchDNSCache reads /rest/ip/dns/cache from RouterOS and maps entries to observations.
// A cache entry is a query signal, not a traffic measurement: RouterOS does not report bytes
// per cache entry, so RxBytes/TxBytes stay zero rather than carrying invented values that
// would be summed into dashboard traffic totals.
func (c *Client) FetchDNSCache(ctx context.Context, routerName string) ([]model.Observation, error) {
	var raw []routerDNSEntry
	if err := c.getJSON(ctx, "/rest/ip/dns/cache", &raw); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	obs := make([]model.Observation, 0, len(raw))
	for idx, entry := range raw {
		domain := classifier.NormalizeDomain(entry.Name)
		if domain == "" {
			continue
		}
		cls := classifier.Classify(domain)
		obs = append(obs, model.Observation{
			ID:          fmt.Sprintf("dns-cache-%d-%d", now.UnixMilli(), idx+1),
			Timestamp:   now,
			SourceIP:    "router-cache",
			DeviceID:    "dev-router-cache",
			DeviceLabel: routerName,
			Domain:      domain,
			Category:    cls.Category,
			MatchedRule: cls.MatchedRule,
			Protocol:    "DNS",
			Port:        53,
			SignalType:  "dns",
			Router:      routerName,
		})
	}
	return obs, nil
}

// HTTPStatusError reports a non-2xx response from the RouterOS REST API so callers can map
// the failure to actionable operator guidance instead of printing a bare status code.
type HTTPStatusError struct {
	StatusCode int
	Endpoint   string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("RouterOS API returned HTTP %d for %s", e.StatusCode, e.Endpoint)
}

func (c *Client) getJSON(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if c.username != "" {
		req.SetBasicAuth(c.username, c.password)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &HTTPStatusError{StatusCode: resp.StatusCode, Endpoint: endpoint}
	}
	limited := io.LimitReader(resp.Body, maxRouterResponseBytes)
	if err := json.NewDecoder(limited).Decode(out); err != nil {
		// RouterOS answers a disabled/incompatible REST service with an HTML page, which
		// surfaces here as a JSON syntax error. Say that instead of leaking "invalid character '<'".
		if _, ok := err.(*json.SyntaxError); ok {
			return fmt.Errorf("RouterOS returned a non-JSON response for %s (REST API requires RouterOS v7 with the HTTP/HTTPS service enabled): %w", endpoint, err)
		}
		return err
	}
	return nil
}

package router

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/mikrotik"
	"github.com/avatar-workshop/radar/internal/model"
)

// ConnectivityResult reports the real outcome of testing reachability to a configured router.
type ConnectivityResult struct {
	OK          bool          `json:"ok"`
	Reachable   bool          `json:"reachable"`
	LatencyMs   int64         `json:"latencyMs"`
	Message     string        `json:"message"`
	CheckedAt   time.Time     `json:"checkedAt"`
	EndpointURL string        `json:"endpointUrl"`
	DevicesSeen int           `json:"devicesSeen,omitempty"`
}

// Collector defines the extensible router integration boundary so future router vendors
// can be added without modifying RADAR analytics or storage.
type Collector interface {
	Kind() string
	TestConnection(ctx context.Context) ConnectivityResult
	Collect(ctx context.Context) ([]model.Device, []model.Observation, error)
}

// ValidateProfile sanitizes and validates a router profile before persistence or probing.
func ValidateProfile(in model.RouterProfile) (model.RouterProfile, error) {
	out := in
	out.ID = strings.TrimSpace(out.ID)
	out.Name = strings.TrimSpace(out.Name)
	out.Vendor = strings.ToLower(strings.TrimSpace(out.Vendor))
	out.Host = strings.TrimSpace(out.Host)
	out.Protocol = strings.ToLower(strings.TrimSpace(out.Protocol))
	out.Username = strings.TrimSpace(out.Username)
	out.PasswordEnvVar = strings.TrimSpace(out.PasswordEnvVar)
	out.Location = strings.TrimSpace(out.Location)

	if out.Name == "" || len(out.Name) > 80 {
		return out, errors.New("router name must be between 1 and 80 characters")
	}
	if out.Vendor == "" {
		out.Vendor = "mikrotik"
	}
	if out.Vendor != "mikrotik" {
		return out, fmt.Errorf("unsupported router vendor %q (currently supported: mikrotik)", out.Vendor)
	}
	if out.Protocol == "" {
		out.Protocol = "http"
	}
	if out.Protocol != "http" && out.Protocol != "https" {
		return out, errors.New("router protocol must be http or https")
	}
	if out.Host == "" || len(out.Host) > 253 || strings.ContainsAny(out.Host, " /\t\r\n@") {
		return out, errors.New("invalid router host or IP address")
	}
	// Block cloud instance metadata endpoint to prevent SSRF abuse
	if ip := net.ParseIP(out.Host); ip != nil && ip.IsLinkLocalUnicast() {
		return out, errors.New("link-local metadata addresses (e.g. 169.254.169.254) are not allowed")
	}
	if out.Port == 0 {
		if out.Protocol == "https" {
			out.Port = 443
		} else {
			out.Port = 80
		}
	}
	if out.Port < 1 || out.Port > 65535 {
		return out, errors.New("router port must be between 1 and 65535")
	}
	if out.PollIntervalSec == 0 {
		out.PollIntervalSec = 60
	}
	if out.PollIntervalSec < 10 || out.PollIntervalSec > 3600 {
		return out, errors.New("pollIntervalSec must be between 10 and 3600 seconds")
	}
	if out.ID == "" {
		slug := strings.Map(func(r rune) rune {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				return r
			}
			return '-'
		}, strings.ToLower(out.Name))
		slug = strings.Trim(slug, "-")
		if slug == "" {
			slug = "router"
		}
		out.ID = "rtr-" + slug
	}
	return out, nil
}

// BaseURL builds the normalized HTTP(S) base URL for a validated RouterProfile.
func BaseURL(profile model.RouterProfile) string {
	hostPort := net.JoinHostPort(profile.Host, strconv.Itoa(profile.Port))
	return fmt.Sprintf("%s://%s", profile.Protocol, hostPort)
}

// MikroTikCollector implements Collector for RouterOS v7 REST API routers.
type MikroTikCollector struct {
	profile  model.RouterProfile
	password string
}

// NewCollector returns the appropriate Collector adapter for a validated RouterProfile.
// Optional runtimePassword overrides PasswordEnvVar without ever being persisted to disk.
func NewCollector(profile model.RouterProfile, runtimePassword string) (Collector, error) {
	validated, err := ValidateProfile(profile)
	if err != nil {
		return nil, err
	}
	pwd := runtimePassword
	if pwd == "" && validated.PasswordEnvVar != "" {
		pwd = os.Getenv(validated.PasswordEnvVar)
	}
	return &MikroTikCollector{
		profile:  validated,
		password: pwd,
	}, nil
}

func (c *MikroTikCollector) Kind() string {
	return "mikrotik"
}

// TestConnection performs a real TCP dial + optional RouterOS DHCP lease check.
func (c *MikroTikCollector) TestConnection(ctx context.Context) ConnectivityResult {
	start := time.Now()
	endpoint := BaseURL(c.profile)
	address := net.JoinHostPort(c.profile.Host, strconv.Itoa(c.profile.Port))

	dialer := &net.Dialer{Timeout: 3 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return ConnectivityResult{
			OK:          false,
			Reachable:   false,
			LatencyMs:   time.Since(start).Milliseconds(),
			Message:     fmt.Sprintf("TCP dial failed to %s: %v", address, err),
			CheckedAt:   time.Now().UTC(),
			EndpointURL: endpoint,
		}
	}
	_ = conn.Close()

	client, err := mikrotik.NewClient(mikrotik.ClientConfig{
		BaseURL:  endpoint,
		Username: c.profile.Username,
		Password: c.password,
		Timeout:  5 * time.Second,
	})
	if err != nil {
		return ConnectivityResult{
			OK:          false,
			Reachable:   true,
			LatencyMs:   time.Since(start).Milliseconds(),
			Message:     fmt.Sprintf("TCP reachable, client config error: %v", err),
			CheckedAt:   time.Now().UTC(),
			EndpointURL: endpoint,
		}
	}

	leases, err := client.FetchDHCPLeases(ctx)
	if err != nil {
		return ConnectivityResult{
			OK:          false,
			Reachable:   true,
			LatencyMs:   time.Since(start).Milliseconds(),
			Message:     fmt.Sprintf("TCP reachable, RouterOS REST check returned: %v", err),
			CheckedAt:   time.Now().UTC(),
			EndpointURL: endpoint,
		}
	}

	return ConnectivityResult{
		OK:          true,
		Reachable:   true,
		LatencyMs:   time.Since(start).Milliseconds(),
		Message:     fmt.Sprintf("RouterOS REST verified (%d DHCP leases observed)", len(leases)),
		CheckedAt:   time.Now().UTC(),
		EndpointURL: endpoint,
		DevicesSeen: len(leases),
	}
}

// Collect fetches observable DHCP leases and DNS cache entries from MikroTik RouterOS.
func (c *MikroTikCollector) Collect(ctx context.Context) ([]model.Device, []model.Observation, error) {
	client, err := mikrotik.NewClient(mikrotik.ClientConfig{
		BaseURL:  BaseURL(c.profile),
		Username: c.profile.Username,
		Password: c.password,
		Timeout:  8 * time.Second,
	})
	if err != nil {
		return nil, nil, err
	}
	leases, leaseErr := client.FetchDHCPLeases(ctx)
	obs, dnsErr := client.FetchDNSCache(ctx, c.profile.Name)
	if leaseErr != nil && dnsErr != nil {
		return nil, nil, fmt.Errorf("router collection failed (dhcp: %v; dns: %v)", leaseErr, dnsErr)
	}
	return leases, obs, nil
}

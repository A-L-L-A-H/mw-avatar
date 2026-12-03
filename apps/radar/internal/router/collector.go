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

// RouterDiscoveryResult holds the complete discovered router information.
type RouterDiscoveryResult struct {
	Identity        *model.RouterOSIdentity      `json:"identity,omitempty"`
	Interfaces      []model.RouterOSInterface    `json:"interfaces,omitempty"`
	Capabilities    *model.RouterOSCapabilities  `json:"capabilities,omitempty"`
	Resources       *model.RouterOSResources     `json:"resources,omitempty"`
	HotspotSessions []model.HotspotActiveSession `json:"hotspotSessions,omitempty"`
	PPPSessions     []model.PPPActiveSession     `json:"pppSessions,omitempty"`
	DiscoveredAt    time.Time                    `json:"discoveredAt"`
	// Unavailable names the sections this run could not read, so missing data is visible
	// instead of silently appearing as an empty result.
	Unavailable []string `json:"unavailable,omitempty"`
}

// ConnectivityResult reports the real outcome of testing reachability to a configured router.
type ConnectivityResult struct {
	OK          bool      `json:"ok"`
	Reachable   bool      `json:"reachable"`
	LatencyMs   int64     `json:"latencyMs"`
	Message     string    `json:"message"`
	CheckedAt   time.Time `json:"checkedAt"`
	EndpointURL string    `json:"endpointUrl"`
	DevicesSeen int       `json:"devicesSeen,omitempty"`
	// Diagnostic fields are populated on failure to explain the cause and the next read-only step.
	Stage    string `json:"stage,omitempty"`
	Guidance string `json:"guidance,omitempty"`
}

// Collector defines the extensible router integration boundary so future router vendors
// can be added without modifying RADAR analytics or storage.
type Collector interface {
	Kind() string
	TestConnection(ctx context.Context) ConnectivityResult
	Collect(ctx context.Context) ([]model.Device, []model.Observation, error)
	DiscoverRouter(ctx context.Context) (*RouterDiscoveryResult, error)
	CollectIdentities(ctx context.Context) ([]model.NetworkIdentity, []model.DeviceSession, error)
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
	if out.NetFlowPort < 0 || out.NetFlowPort > 65535 {
		return out, errors.New("netflowPort must be between 0 and 65535")
	}
	for _, cidr := range out.NetFlowAllowedCIDRs {
		if _, _, err := net.ParseCIDR(strings.TrimSpace(cidr)); err != nil {
			return out, fmt.Errorf("invalid netflowAllowedCIDRs entry %q: %w", cidr, err)
		}
	}
	if out.NetFlowRetentionDays < 0 || out.NetFlowRetentionDays > 3650 {
		return out, errors.New("netflowRetentionDays must be between 0 and 3650")
	}
	if out.SyslogPort < 0 || out.SyslogPort > 65535 {
		return out, errors.New("syslogPort must be between 0 and 65535")
	}
	for _, cidr := range out.SyslogAllowedCIDRs {
		if _, _, err := net.ParseCIDR(strings.TrimSpace(cidr)); err != nil {
			return out, fmt.Errorf("invalid syslogAllowedCIDRs entry %q: %w", cidr, err)
		}
	}
	if out.SyslogRetentionDays < 0 || out.SyslogRetentionDays > 3650 {
		return out, errors.New("syslogRetentionDays must be between 0 and 3650")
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
		diag := Diagnose(err)
		return ConnectivityResult{
			OK:          false,
			Reachable:   false,
			LatencyMs:   time.Since(start).Milliseconds(),
			Message:     fmt.Sprintf("TCP dial failed to %s: %s", address, diag.Summary),
			CheckedAt:   time.Now().UTC(),
			EndpointURL: endpoint,
			Stage:       diag.Stage,
			Guidance:    diag.Guidance,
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
			Stage:       "config",
		}
	}

	leases, err := client.FetchDHCPLeases(ctx)
	if err != nil {
		diag := Diagnose(err)
		return ConnectivityResult{
			OK:          false,
			Reachable:   true,
			LatencyMs:   time.Since(start).Milliseconds(),
			Message:     fmt.Sprintf("TCP reachable on %s, but the RouterOS REST request failed: %s", address, diag.Summary),
			CheckedAt:   time.Now().UTC(),
			EndpointURL: endpoint,
			Stage:       diag.Stage,
			Guidance:    diag.Guidance,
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
		Stage:       "ok",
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

// CollectIdentities fetches HotSpot and PPP active sessions and maps them to network identities and device sessions.
func (c *MikroTikCollector) CollectIdentities(ctx context.Context) ([]model.NetworkIdentity, []model.DeviceSession, error) {
	client, err := mikrotik.NewClient(mikrotik.ClientConfig{
		BaseURL:  BaseURL(c.profile),
		Username: c.profile.Username,
		Password: c.password,
		Timeout:  10 * time.Second,
	})
	if err != nil {
		return nil, nil, err
	}

	var identities []model.NetworkIdentity
	var sessions []model.DeviceSession
	now := time.Now().UTC()

	// Fetch HotSpot active sessions
	hotspotSessions, hotspotErr := client.FetchHotspotActiveSessions(ctx)
	if hotspotErr == nil {
		for _, hs := range hotspotSessions {
			// Create or update network identity
			mac := strings.TrimSpace(hs.MACAddress)
			if mac == "" {
				continue
			}
			ni := model.NetworkIdentity{
				ID:         "ni-" + c.profile.ID + "-" + strings.ReplaceAll(mac, ":", ""),
				MACAddress: mac,
				IPAddress:  hs.Address,
				// The HotSpot login name is a network authentication label, not a hostname
				// and not a person; keep it in Username only.
				Username:   hs.Username,
				SourceType: "hotspot",
				RouterID:   c.profile.ID,
				FirstSeen:  now,
				LastSeen:   now,
				IsActive:   true,
				CreatedAt:  now,
				UpdatedAt:  now,
			}
			identities = append(identities, ni)

			// Create device session
			uptimeSec := mikrotik.ParseUptime(hs.Uptime)
			idleSec := mikrotik.ParseUptime(hs.IdleTime)
			session := model.DeviceSession{
				ID:                "ds-" + c.profile.ID + "-hotspot-" + hs.ID,
				NetworkIdentityID: ni.ID,
				SessionType:       "hotspot",
				SessionID:         hs.ID,
				Username:          hs.Username,
				IPAddress:         hs.Address,
				RxBytes:           hs.BytesIn,
				TxBytes:           hs.BytesOut,
				RxPackets:         hs.PacketsIn,
				TxPackets:         hs.PacketsOut,
				UptimeSeconds:     uptimeSec,
				IdleTimeSeconds:   idleSec,
				StartedAt:         now.Add(-time.Duration(uptimeSec) * time.Second),
				IsActive:          true,
				DiscoveredAt:      now,
				CreatedAt:         now,
			}
			sessions = append(sessions, session)
		}
	}

	// Fetch PPP active sessions
	pppSessions, pppErr := client.FetchPPPActiveSessions(ctx)
	if hotspotErr != nil && pppErr != nil {
		// Both sources failed: report the failure instead of an empty, healthy-looking result.
		return nil, nil, fmt.Errorf("identity collection failed (hotspot: %v; ppp: %v)", hotspotErr, pppErr)
	}
	if pppErr == nil {
		for _, ps := range pppSessions {
			mac := strings.TrimSpace(ps.CallerID) // PPP uses caller-id as MAC-ish identifier
			if mac == "" {
				mac = "ppp-" + ps.ID
			}
			ni := model.NetworkIdentity{
				ID:         "ni-" + c.profile.ID + "-" + strings.ReplaceAll(mac, ":", ""),
				MACAddress: mac,
				IPAddress:  ps.Address,
				Hostname:   ps.Name,
				Username:   ps.Name,
				SourceType: "ppp",
				RouterID:   c.profile.ID,
				FirstSeen:  now,
				LastSeen:   now,
				IsActive:   true,
				CreatedAt:  now,
				UpdatedAt:  now,
			}
			identities = append(identities, ni)

			uptimeSec := mikrotik.ParseUptime(ps.Uptime)
			session := model.DeviceSession{
				ID:                "ds-" + c.profile.ID + "-ppp-" + ps.ID,
				NetworkIdentityID: ni.ID,
				SessionType:       strings.ToLower(ps.Service),
				SessionID:         ps.ID,
				Username:          ps.Name,
				CallerID:          ps.CallerID,
				IPAddress:         ps.Address,
				Encoding:          ps.Encoding,
				RxBytes:           ps.BytesIn,
				TxBytes:           ps.BytesOut,
				RxPackets:         ps.PacketsIn,
				TxPackets:         ps.PacketsOut,
				UptimeSeconds:     uptimeSec,
				StartedAt:         now.Add(-time.Duration(uptimeSec) * time.Second),
				IsActive:          true,
				DiscoveredAt:      now,
				CreatedAt:         now,
			}
			sessions = append(sessions, session)
		}
	}

	return identities, sessions, nil
}

// DiscoverRouter performs comprehensive router discovery including identity, interfaces,
// capabilities, resources, and active sessions.
func (c *MikroTikCollector) DiscoverRouter(ctx context.Context) (*RouterDiscoveryResult, error) {
	client, err := mikrotik.NewClient(mikrotik.ClientConfig{
		BaseURL:  BaseURL(c.profile),
		Username: c.profile.Username,
		Password: c.password,
		Timeout:  10 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("create client for discovery: %w", err)
	}

	result := &RouterDiscoveryResult{DiscoveredAt: time.Now().UTC()}

	// Discover identity
	identity, err := client.DiscoverIdentity(ctx)
	if err != nil {
		// Non-fatal, continue with other discoveries
		fmt.Fprintf(os.Stderr, "warning: identity discovery failed: %v\n", err)
		result.Unavailable = append(result.Unavailable, "identity")
	} else {
		result.Identity = identity
	}

	// Discover interfaces
	interfaces, err := client.DiscoverInterfaces(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: interface discovery failed: %v\n", err)
		result.Unavailable = append(result.Unavailable, "interfaces")
	} else {
		result.Interfaces = interfaces
	}

	// Discover capabilities
	capabilities, err := client.DiscoverCapabilities(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: capability discovery failed: %v\n", err)
		result.Unavailable = append(result.Unavailable, "capabilities")
	} else {
		result.Capabilities = capabilities
	}

	// Discover resources
	resources, err := client.DiscoverResources(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: resource discovery failed: %v\n", err)
		result.Unavailable = append(result.Unavailable, "resources")
	} else {
		result.Resources = resources
	}

	// Fetch HotSpot active sessions if supported
	if result.Capabilities != nil && result.Capabilities.SupportsHotspot {
		hotspotSessions, err := client.FetchHotspotActiveSessions(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: hotspot session fetch failed: %v\n", err)
			result.Unavailable = append(result.Unavailable, "hotspotSessions")
		} else {
			result.HotspotSessions = hotspotSessions
		}
	}

	// Fetch PPP active sessions if supported
	if result.Capabilities != nil && (result.Capabilities.SupportsPPP || result.Capabilities.SupportsPPPoE) {
		pppSessions, err := client.FetchPPPActiveSessions(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: ppp session fetch failed: %v\n", err)
			result.Unavailable = append(result.Unavailable, "pppSessions")
		} else {
			result.PPPSessions = pppSessions
		}
	}

	return result, nil
}

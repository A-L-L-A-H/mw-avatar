package mikrotik

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// DiscoverIdentity fetches router identity and version information.
func (c *Client) DiscoverIdentity(ctx context.Context) (*model.RouterOSIdentity, error) {
	var raw map[string]any
	if err := c.getJSON(ctx, "/rest/system/resource", &raw); err != nil {
		// Try alternative endpoint for older RouterOS versions
		if err := c.getJSON(ctx, "/rest/system/identity", &raw); err != nil {
			return nil, fmt.Errorf("discover identity: %w", err)
		}
	}

	identity := &model.RouterOSIdentity{DiscoveredAt: time.Now().UTC()}

	if v, ok := raw["model"].(string); ok {
		identity.Model = v
	}
	if v, ok := raw["board-name"].(string); ok {
		identity.BoardName = v
	}
	if v, ok := raw["architecture-name"].(string); ok {
		identity.Architecture = v
	}
	if v, ok := raw["version"].(string); ok {
		identity.Version = v
	}
	if v, ok := raw["build-time"].(string); ok {
		identity.BuildTime = v
	}
	if v, ok := raw["factory-firmware"].(string); ok {
		identity.FactoryFirmware = v
	}
	if v, ok := raw["free-memory"].(float64); ok {
		identity.FreeMemory = int64(v)
	}
	if v, ok := raw["total-memory"].(float64); ok {
		identity.TotalMemory = int64(v)
	}
	if v, ok := raw["free-hdd-space"].(float64); ok {
		identity.FreeHDDSpace = int64(v)
	}
	if v, ok := raw["total-hdd-space"].(float64); ok {
		identity.TotalHDDSpace = int64(v)
	}
	if v, ok := raw["cpu-count"].(float64); ok {
		identity.CPUCount = int(v)
	}
	if v, ok := raw["cpu-frequency"].(float64); ok {
		identity.CPUFrequency = int(v)
	}
	if v, ok := raw["cpu-load"].(float64); ok {
		identity.CPULoad = int(v)
	}
	if v, ok := raw["uptime"].(string); ok {
		identity.Uptime = v
	}

	return identity, nil
}

// DiscoverInterfaces fetches all network interfaces with counters.
func (c *Client) DiscoverInterfaces(ctx context.Context) ([]model.RouterOSInterface, error) {
	var raw []map[string]any
	if err := c.getJSON(ctx, "/rest/interface", &raw); err != nil {
		return nil, fmt.Errorf("discover interfaces: %w", err)
	}

	interfaces := make([]model.RouterOSInterface, 0, len(raw))
	for _, iface := range raw {
		i := model.RouterOSInterface{}

		if v, ok := iface["name"].(string); ok {
			i.Name = v
		}
		if v, ok := iface["type"].(string); ok {
			i.Type = v
		}
		if v, ok := iface["mtu"].(float64); ok {
			i.MTU = int(v)
		}
		if v, ok := iface["mac-address"].(string); ok {
			i.MACAddress = v
		}
		if v, ok := iface["running"].(bool); ok {
			i.Running = v
		}
		if v, ok := iface["disabled"].(bool); ok {
			i.Disabled = v
		}
		if v, ok := iface["slave"].(bool); ok {
			i.Slave = v
		}
		if v, ok := iface["master-port"].(string); ok {
			i.MasterName = v
		}
		if v, ok := iface["rx-byte"].(float64); ok {
			i.RxBytes = int64(v)
		}
		if v, ok := iface["tx-byte"].(float64); ok {
			i.TxBytes = int64(v)
		}
		if v, ok := iface["rx-packet"].(float64); ok {
			i.RxPackets = int64(v)
		}
		if v, ok := iface["tx-packet"].(float64); ok {
			i.TxPackets = int64(v)
		}
		if v, ok := iface["rx-drop"].(float64); ok {
			i.RxDrops = int64(v)
		}
		if v, ok := iface["tx-drop"].(float64); ok {
			i.TxDrops = int64(v)
		}
		if v, ok := iface["rx-error"].(float64); ok {
			i.RxErrors = int64(v)
		}
		if v, ok := iface["tx-error"].(float64); ok {
			i.TxErrors = int64(v)
		}
		if v, ok := iface["last-link-up-time"].(string); ok {
			i.LastLinkUp = v
		}
		if v, ok := iface["last-link-down-time"].(string); ok {
			i.LastLinkDown = v
		}
		if v, ok := iface["comment"].(string); ok {
			i.Comment = v
		}

		interfaces = append(interfaces, i)
	}

	return interfaces, nil
}

// DiscoverResources fetches current resource utilization.
func (c *Client) DiscoverResources(ctx context.Context) (*model.RouterOSResources, error) {
	var raw map[string]any
	if err := c.getJSON(ctx, "/rest/system/resource", &raw); err != nil {
		return nil, fmt.Errorf("discover resources: %w", err)
	}

	res := &model.RouterOSResources{DiscoveredAt: time.Now().UTC()}

	if v, ok := raw["cpu-load"].(float64); ok {
		res.CPUUsage = int(v)
	}
	if v, ok := raw["free-memory"].(float64); ok {
		res.FreeMemory = int64(v)
	}
	if v, ok := raw["total-memory"].(float64); ok {
		res.TotalMemory = int64(v)
	}
	if res.TotalMemory > 0 && res.FreeMemory >= 0 {
		res.MemoryUsage = int((1.0 - float64(res.FreeMemory)/float64(res.TotalMemory)) * 100)
	}
	if v, ok := raw["free-hdd-space"].(float64); ok {
		res.FreeDisk = int64(v)
	}
	if v, ok := raw["total-hdd-space"].(float64); ok {
		res.TotalDisk = int64(v)
	}
	if res.TotalDisk > 0 && res.FreeDisk >= 0 {
		res.DiskUsage = int((1.0 - float64(res.FreeDisk)/float64(res.TotalDisk)) * 100)
	}
	if v, ok := raw["uptime"].(string); ok {
		// Parse uptime string (format: "1w2d3h4m5s")
		res.UptimeSeconds = ParseUptime(v)
	}

	return res, nil
}

// DiscoverCapabilities detects supported features and packages.
func (c *Client) DiscoverCapabilities(ctx context.Context) (*model.RouterOSCapabilities, error) {
	caps := &model.RouterOSCapabilities{DiscoveredAt: time.Now().UTC()}

	// REST is the only RouterOS transport this client implements, and it can only be claimed
	// after a real call succeeds. The binary API (8728/8729) is not implemented, so
	// SupportsAPI/SupportsAPISSL remain false rather than being inferred from REST.
	var restProbe map[string]any
	caps.SupportsREST = c.getJSON(ctx, "/rest/system/identity", &restProbe) == nil

	// Probe the menus RADAR reads instead of guessing from package names. RouterOS 7 ships
	// most features inside a single "routeros" package, so package names under-report
	// support; a successful read of the menu is direct evidence that it exists.
	probe := func(path string) bool {
		var v any
		return c.getJSON(ctx, path, &v) == nil
	}
	caps.SupportsHotspot = probe("/rest/ip/hotspot")
	caps.SupportsPPP = probe("/rest/ppp")
	caps.SupportsDNS = probe("/rest/ip/dns")
	caps.SupportsDHCP = probe("/rest/ip/dhcp-server")

	// Traffic Flow: one read proves the menu exists and carries the configured version.
	var tfConfig map[string]any
	if err := c.getJSON(ctx, "/rest/ip/traffic-flow", &tfConfig); err == nil {
		caps.SupportsTrafficFlow = true
		if v, ok := tfConfig["version"].(string); ok {
			switch v {
			case "9", "ipfix":
				caps.SupportsNetFlow = true
				caps.SupportsIPFIX = true
			case "5":
				caps.SupportsNetFlow = true
			}
		}
	}

	// Check installed packages. Packages are recorded as evidence; flags are not derived from
	// them because v7 package names do not map one-to-one to features.
	var packages []map[string]any
	if err := c.getJSON(ctx, "/rest/system/package", &packages); err == nil {
		for _, pkg := range packages {
			if name, ok := pkg["name"].(string); ok {
				caps.SupportedPackages = append(caps.SupportedPackages, name)
			}
		}
	}

	// Discover available REST endpoints. Only paths the router actually reported are listed:
	// advertising a fixed menu would claim commands that may not exist on this device.
	var endpoints []map[string]any
	if err := c.getJSON(ctx, "/rest", &endpoints); err == nil {
		for _, ep := range endpoints {
			if path, ok := ep["path"].(string); ok {
				caps.RESTEndpoints = append(caps.RESTEndpoints, path)
			}
		}
	}

	return caps, nil
}

// FetchHotspotActiveSessions reads active HotSpot sessions.
func (c *Client) FetchHotspotActiveSessions(ctx context.Context) ([]model.HotspotActiveSession, error) {
	var raw []map[string]any
	if err := c.getJSON(ctx, "/rest/ip/hotspot/active", &raw); err != nil {
		// Check if hotspot is available
		var check map[string]any
		if err := c.getJSON(ctx, "/rest/ip/hotspot", &check); err != nil {
			return nil, errors.New("hotspot not configured or not supported")
		}
		return []model.HotspotActiveSession{}, nil
	}

	sessions := make([]model.HotspotActiveSession, 0, len(raw))
	now := time.Now().UTC()
	for _, s := range raw {
		session := model.HotspotActiveSession{DiscoveredAt: now}

		if v, ok := s[".id"].(string); ok {
			session.ID = v
		}
		if v, ok := s["user"].(string); ok {
			session.Username = v
		}
		if v, ok := s["address"].(string); ok {
			session.Address = v
		}
		if v, ok := s["mac-address"].(string); ok {
			session.MACAddress = v
		}
		if v, ok := s["server"].(string); ok {
			session.Server = v
		}
		if v, ok := s["uptime"].(string); ok {
			session.Uptime = v
		}
		if v, ok := s["idle-time"].(string); ok {
			session.IdleTime = v
		}
		if v, ok := s["bytes-in"].(float64); ok {
			session.BytesIn = int64(v)
		}
		if v, ok := s["bytes-out"].(float64); ok {
			session.BytesOut = int64(v)
		}
		if v, ok := s["packets-in"].(float64); ok {
			session.PacketsIn = int64(v)
		}
		if v, ok := s["packets-out"].(float64); ok {
			session.PacketsOut = int64(v)
		}

		sessions = append(sessions, session)
	}

	return sessions, nil
}

// FetchPPPActiveSessions reads active PPP/PPPoE sessions.
func (c *Client) FetchPPPActiveSessions(ctx context.Context) ([]model.PPPActiveSession, error) {
	var raw []map[string]any
	if err := c.getJSON(ctx, "/rest/ppp/active", &raw); err != nil {
		// Surfacing the error lets callers distinguish "no active PPP sessions" from
		// "the PPP endpoint could not be read"; callers that tolerate absence handle it.
		return nil, err
	}

	sessions := make([]model.PPPActiveSession, 0, len(raw))
	now := time.Now().UTC()
	for _, s := range raw {
		session := model.PPPActiveSession{DiscoveredAt: now}

		if v, ok := s[".id"].(string); ok {
			session.ID = v
		}
		if v, ok := s["name"].(string); ok {
			session.Name = v
		}
		if v, ok := s["service"].(string); ok {
			session.Service = v
		}
		if v, ok := s["caller-id"].(string); ok {
			session.CallerID = v
		}
		if v, ok := s["address"].(string); ok {
			session.Address = v
		}
		if v, ok := s["uptime"].(string); ok {
			session.Uptime = v
		}
		if v, ok := s["encoding"].(string); ok {
			session.Encoding = v
		}
		if v, ok := s["bytes-in"].(float64); ok {
			session.BytesIn = int64(v)
		}
		if v, ok := s["bytes-out"].(float64); ok {
			session.BytesOut = int64(v)
		}
		if v, ok := s["packets-in"].(float64); ok {
			session.PacketsIn = int64(v)
		}
		if v, ok := s["packets-out"].(float64); ok {
			session.PacketsOut = int64(v)
		}

		sessions = append(sessions, session)
	}

	return sessions, nil
}

// ParseUptime converts a RouterOS uptime string to seconds. RouterOS reports uptime either as
// a unit suffix chain ("1w2d3h4m5s") or with a trailing clock ("1w2d03:04:05"); both forms are
// accepted. Unrecognised text is ignored rather than rejected, because uptime is descriptive
// metadata and must never break collection.
func ParseUptime(uptime string) int64 {
	s := strings.TrimSpace(uptime)
	if s == "" {
		return 0
	}

	var total int64

	// Split off a trailing HH:MM:SS clock, if present, and count it right-to-left as
	// seconds, minutes, hours.
	if colon := strings.IndexByte(s, ':'); colon >= 0 {
		start := colon
		for start > 0 && s[start-1] >= '0' && s[start-1] <= '9' {
			start--
		}
		clock := strings.Split(s[start:], ":")
		multipliers := []int64{1, 60, 3600}
		for i := 0; i < len(clock) && i < len(multipliers); i++ {
			if n, err := strconv.ParseInt(clock[len(clock)-1-i], 10, 64); err == nil {
				total += n * multipliers[i]
			}
		}
		s = s[:start]
	}

	// Remaining "1w2d3h4m5s" unit chain.
	var value int64
	haveDigits := false
	for _, r := range s {
		if r >= '0' && r <= '9' {
			value = value*10 + int64(r-'0')
			haveDigits = true
			continue
		}
		if !haveDigits {
			continue
		}
		switch r {
		case 'w':
			total += value * 7 * 24 * 3600
		case 'd':
			total += value * 24 * 3600
		case 'h':
			total += value * 3600
		case 'm':
			total += value * 60
		case 's':
			total += value
		}
		value = 0
		haveDigits = false
	}
	return total
}

// FetchDHCPServerConfigs reads DHCP server configurations.
func (c *Client) FetchDHCPServerConfigs(ctx context.Context) ([]map[string]any, error) {
	var raw []map[string]any
	if err := c.getJSON(ctx, "/rest/ip/dhcp-server", &raw); err != nil {
		return nil, fmt.Errorf("fetch dhcp servers: %w", err)
	}
	return raw, nil
}

// FetchDHCPLeasesByServer reads DHCP leases for a specific server.
func (c *Client) FetchDHCPLeasesByServer(ctx context.Context, serverName string) ([]model.Device, error) {
	// Fetch all leases and filter by server
	allLeases, err := c.FetchDHCPLeases(ctx)
	if err != nil {
		return nil, err
	}

	var filtered []model.Device
	for _, lease := range allLeases {
		if lease.Interface == serverName || serverName == "" {
			filtered = append(filtered, lease)
		}
	}
	return filtered, nil
}
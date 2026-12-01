package model

import "time"

// Version identifies the RADAR Go engine build.
const Version = "0.2.0"

// Device represents a mapped host observed via DHCP, ARP, or traffic logs.
type Device struct {
	ID           string    `json:"id"`
	IP           string    `json:"ip"`
	MAC          string    `json:"mac"`
	Hostname     string    `json:"hostname"`
	Label        string    `json:"label"`
	Owner        string    `json:"owner"`
	Group        string    `json:"group"`
	Interface    string    `json:"interface"`
	RxBytes      int64     `json:"rxBytes"`
	TxBytes      int64     `json:"txBytes"`
	QueryCount   int       `json:"queryCount"`
	TopCategory  string    `json:"topCategory"`
	LastSeen     time.Time `json:"lastSeen"`
	RouterSource string    `json:"routerSource"`
}

// Observation represents one observable network metadata event (DNS query,
// connection metadata, or RouterOS firewall/accounting log).
type Observation struct {
	ID          string    `json:"id"`
	Timestamp   time.Time `json:"timestamp"`
	SourceIP    string    `json:"sourceIp"`
	DeviceID    string    `json:"deviceId"`
	DeviceLabel string    `json:"deviceLabel"`
	Domain      string    `json:"domain"`
	Category    string    `json:"category"`
	MatchedRule string    `json:"matchedRule"`
	Protocol    string    `json:"protocol"`
	Port        int       `json:"port"`
	RxBytes     int64     `json:"rxBytes"`
	TxBytes     int64     `json:"txBytes"`
	SignalType  string    `json:"signalType"` // "dns", "connection", "dhcp", "mikrotik-syslog"
	Router      string    `json:"router"`
}

// CategoryStat aggregates observable traffic by domain category.
type CategoryStat struct {
	Category   string   `json:"category"`
	Queries    int      `json:"queries"`
	TotalBytes int64    `json:"totalBytes"`
	SharePct   float64  `json:"sharePct"`
	TopDomains []string `json:"topDomains"`
}

// TrafficBucket represents an hourly traffic pattern point.
type TrafficBucket struct {
	HourLabel string `json:"hourLabel"`
	RxBytes   int64  `json:"rxBytes"`
	TxBytes   int64  `json:"txBytes"`
	Queries   int    `json:"queries"`
}

// ClassificationResult explains how RADAR categorized an observable domain.
type ClassificationResult struct {
	Domain      string `json:"domain"`
	Normalized  string `json:"normalized"`
	Category    string `json:"category"`
	MatchedRule string `json:"matchedRule"`
	Confidence  string `json:"confidence"`
	Note        string `json:"note"`
}

// Overview is the complete snapshot served by /api/v1/overview.
type Overview struct {
	Engine        string          `json:"engine"`
	Version       string          `json:"version"`
	GeneratedAt   time.Time       `json:"generatedAt"`
	TotalRxBytes  int64           `json:"totalRxBytes"`
	TotalTxBytes  int64           `json:"totalTxBytes"`
	ActiveDevices int             `json:"activeDevices"`
	TotalSignals  int             `json:"totalSignals"`
	TopCategory   string          `json:"topCategory"`
	PeakHour      string          `json:"peakHour"`
	Categories    []CategoryStat  `json:"categories"`
	TrafficSeries []TrafficBucket `json:"trafficSeries"`
	Devices       []Device        `json:"devices"`
	Observations  []Observation   `json:"observations"`
}

// IngestResult summarizes a MikroTik log ingestion batch.
type IngestResult struct {
	ParsedCount  int           `json:"parsedCount"`
	SkippedCount int           `json:"skippedCount"`
	NewDevices   int           `json:"newDevices"`
	Observations []Observation `json:"observations"`
	Warnings     []string      `json:"warnings,omitempty"`
}

// SetupState tracks first-run onboarding and legacy state migration safely.
type SetupState struct {
	Completed                bool      `json:"completed"`
	CompletedAt              time.Time `json:"completedAt,omitempty"`
	LegacyDetected           bool      `json:"legacyDetected"`
	EnvMonitoringAutoEnabled bool      `json:"envMonitoringAutoEnabled"`
}

// SuperuserRecord stores the local RADAR superuser identity and PBKDF2-HMAC-SHA256 hash.
// PasswordHash is never serialized into public API responses.
type SuperuserRecord struct {
	Username     string    `json:"username"`
	Email        string    `json:"email,omitempty"`
	PasswordHash string    `json:"passwordHash"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// RouterProfile describes a persisted router collector target (MikroTik-first, extensible).
type RouterProfile struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Vendor          string    `json:"vendor"`   // "mikrotik" (primary), extensible
	Host            string    `json:"host"`
	Protocol        string    `json:"protocol"` // "http" or "https"
	Port            int       `json:"port"`
	Username        string    `json:"username,omitempty"`
	PasswordEnvVar  string    `json:"passwordEnvVar,omitempty"` // Env var name; never persist raw passwords
	PollIntervalSec int       `json:"pollIntervalSec"`
	Location        string    `json:"location,omitempty"`
	Enabled         bool      `json:"enabled"`
	LastCheckedAt   time.Time `json:"lastCheckedAt,omitempty"`
	LastCheckOK     bool      `json:"lastCheckOk"`
	LastCheckNote   string    `json:"lastCheckNote,omitempty"`
}

// EnvMonitorConfig controls automatic real host/network environment monitoring.
type EnvMonitorConfig struct {
	Enabled                bool      `json:"enabled"`
	AutoEnabledAt          time.Time `json:"autoEnabledAt,omitempty"`
	IncludeHostInterfaces  bool      `json:"includeHostInterfaces"`
	IncludeRuntimeMetrics  bool      `json:"includeRuntimeMetrics"`
	IncludeCollectorHealth bool      `json:"includeCollectorHealth"`
	IncludeStorageHealth   bool      `json:"includeStorageHealth"`
}

// StateSnapshot is persisted to disk in offline-first JSON format.
// New fields use omitempty to remain 100% backward compatible with v0.1.0 snapshots.
type StateSnapshot struct {
	Version       string            `json:"version"`
	SavedAt       time.Time         `json:"savedAt"`
	SeededDemo    bool              `json:"seededDemo,omitempty"`
	Setup         *SetupState       `json:"setup,omitempty"`
	Superuser     *SuperuserRecord  `json:"superuser,omitempty"`
	Routers       []RouterProfile   `json:"routers,omitempty"`
	EnvMonitoring *EnvMonitorConfig `json:"envMonitoring,omitempty"`
	Devices       []Device          `json:"devices"`
	Observations  []Observation     `json:"observations"`
}

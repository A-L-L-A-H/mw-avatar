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
	CreatedAt   time.Time `json:"createdAt,omitempty"`
}

// CategoryStat aggregates observable traffic by domain category.
type CategoryStat struct {
	Category   string   `json:"category"`
	Queries    int      `json:"queries"`
	TotalBytes int64    `json:"totalBytes"`
	SharePct   float64  `json:"sharePct"`
	TopDomains []string `json:"topDomains"`
}

// ClassificationResult explains how RADAR categorized an observable domain.
type ClassificationResult struct {
	Domain      string `json:"domain"`
	Normalized  string `json:"normalized"`
	Category    string `json:"category"`
	MatchedRule string `json:"matchedRule"`
	Confidence  string `json:"confidence"`
	Note        string `json:"note"`
	// Source records which rule source produced the match, or "builtin" for the compiled
	// default table. SourceVersion makes an old classification explainable after a source
	// is edited, and ExpiresAt tells consumers when the evidence must be re-checked.
	Source        string     `json:"source,omitempty"`
	SourceVersion string     `json:"sourceVersion,omitempty"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
}

// ClassificationSource is a versioned, attributable set of domain rules. The label is a
// plain provenance record: RADAR cannot verify that a third-party list is accurate, so the
// authority field states where the list came from rather than claiming correctness.
type ClassificationSource struct {
	ID        string               `json:"id"`
	Name      string               `json:"name"`
	Version   string               `json:"version"`
	Kind      string               `json:"kind"`
	Authority string               `json:"authority"`
	Enabled   bool                 `json:"enabled"`
	ExpiresAt *time.Time           `json:"expiresAt,omitempty"`
	UpdatedAt time.Time            `json:"updatedAt"`
	CreatedAt time.Time            `json:"createdAt"`
	Rules     []ClassificationRule `json:"rules,omitempty"`
}

// ClassificationRule is one domain-suffix mapping inside a source.
type ClassificationRule struct {
	ID         string     `json:"id"`
	SourceID   string     `json:"sourceId"`
	Suffix     string     `json:"suffix"`
	Category   string     `json:"category"`
	Confidence string     `json:"confidence"`
	ExpiresAt  *time.Time `json:"expiresAt,omitempty"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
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

// Role represents an application role for RBAC.
type Role string

const (
	RoleSuperAdmin Role = "superadmin"
	RoleAdmin      Role = "admin"
	RoleAnalyst    Role = "analyst"
	RoleViewer     Role = "viewer"
	RoleMember     Role = "member"
)

// User represents an application user with RBAC role and optional network identity mapping.
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email,omitempty"`
	PasswordHash string    `json:"passwordHash"` // Argon2id or legacy PBKDF2
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	// NetworkIdentityID links this user to a network device for scoped "My Usage" access.
	// Only populated for Member role after admin confirms evidence-backed mapping.
	NetworkIdentityID string `json:"networkIdentityId,omitempty"`
}

// SuperuserRecord stores the local RADAR superuser identity and Argon2id/PBKDF2 hash.
// PasswordHash is never serialized into public API responses.
// Deprecated: Use User with RoleSuperAdmin instead.
type SuperuserRecord struct {
	Username     string    `json:"username"`
	Email        string    `json:"email,omitempty"`
	PasswordHash string    `json:"passwordHash"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// RouterProfile describes a persisted router collector target (MikroTik-first, extensible).
type RouterProfile struct {
	ID                string   `json:"id"`
	SiteID            string   `json:"siteId,omitempty"`
	Tags              []string `json:"tags,omitempty"`
	Name              string   `json:"name"`
	Vendor            string   `json:"vendor"` // "mikrotik" (primary), extensible
	Host              string   `json:"host"`
	Protocol          string   `json:"protocol"` // "http" or "https"
	Port              int      `json:"port"`
	Username          string   `json:"username,omitempty"`
	PasswordEnvVar    string   `json:"passwordEnvVar,omitempty"`    // Env var name; never persist raw passwords
	EncryptedPassword string   `json:"encryptedPassword,omitempty"` // Ciphertext at rest; never accepted from clients or returned by the API
	PollIntervalSec   int      `json:"pollIntervalSec"`
	Location          string   `json:"location,omitempty"`
	Enabled           bool     `json:"enabled"`

	// NetFlow/IPFIX exporter receiver settings (AV-023). NetFlowPort == 0 disables the UDP
	// listener for this router. NetFlowAllowedCIDRs is an allowlist of exporter sources.
	NetFlowPort          int      `json:"netflowPort,omitempty"`
	NetFlowAllowedCIDRs  []string `json:"netflowAllowedCidrs,omitempty"`
	NetFlowRetentionDays int      `json:"netflowRetentionDays,omitempty"`

	// Syslog receiver settings (AV-024). SyslogPort == 0 disables the listener.
	SyslogPort          int      `json:"syslogPort,omitempty"`
	SyslogAllowedCIDRs  []string `json:"syslogAllowedCidrs,omitempty"`
	SyslogRetentionDays int      `json:"syslogRetentionDays,omitempty"`

	LastCheckedAt time.Time `json:"lastCheckedAt,omitempty"`
	LastCheckOK   bool      `json:"lastCheckOk"`
	LastCheckNote string    `json:"lastCheckNote,omitempty"`

	// RuntimePassword holds a decrypted password for internal use only.
	// It is never serialized to JSON or persisted to disk.
	RuntimePassword string `json:"-"`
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
type Site struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Location    string    `json:"location,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type EdgeSyncBatch struct {
	BatchID      string        `json:"batchId"`
	SiteID       string        `json:"siteId,omitempty"`
	RouterID     string        `json:"routerId,omitempty"`
	SentAt       time.Time     `json:"sentAt"`
	Devices      []Device      `json:"devices,omitempty"`
	Observations []Observation `json:"observations,omitempty"`
}

type EdgeSyncRecord struct {
	BatchID          string    `json:"batchId"`
	SiteID           string    `json:"siteId,omitempty"`
	RouterID         string    `json:"routerId,omitempty"`
	ReceivedAt       time.Time `json:"receivedAt"`
	ObservationCount int       `json:"observationCount"`
	DeviceCount      int       `json:"deviceCount"`
}

// EdgeSpoolEntry represents a spooled batch waiting to be forwarded to a central RADAR server.
type EdgeSpoolEntry struct {
	ID           string    `json:"id"`
	BatchID      string    `json:"batchId"`
	SiteID       string    `json:"siteId,omitempty"`
	RouterID     string    `json:"routerId,omitempty"`
	Payload      []byte    `json:"payload"`
	CreatedAt    time.Time `json:"createdAt"`
	AttemptCount int       `json:"attemptCount"`
	NextAttempt  time.Time `json:"nextAttempt"`
	LastError    string    `json:"lastError,omitempty"`
	Status       string    `json:"status"` // "pending", "sent", "poisoned"
}

type StateSnapshot struct {
	Version           string            `json:"version"`
	SavedAt           time.Time         `json:"savedAt"`
	SeededDemo        bool              `json:"seededDemo,omitempty"`
	Setup             *SetupState       `json:"setup,omitempty"`
	Superuser         *SuperuserRecord  `json:"superuser,omitempty"`
	Routers           []RouterProfile   `json:"routers,omitempty"`
	Sites             []Site            `json:"sites,omitempty"`
	EnvMonitoring     *EnvMonitorConfig `json:"envMonitoring,omitempty"`
	Devices           []Device          `json:"devices"`
	Observations      []Observation     `json:"observations"`
	Users             []*User           `json:"users,omitempty"`
	NetworkIdentities []NetworkIdentity `json:"networkIdentities,omitempty"`
	DeviceSessions    []DeviceSession   `json:"deviceSessions,omitempty"`
	TrafficBuckets    []TrafficBucket   `json:"trafficBuckets,omitempty"`
	FlowRecords       []FlowRecord      `json:"flowRecords,omitempty"`
	SyslogEvents      []SyslogEvent     `json:"syslogEvents,omitempty"`
	EdgeSyncHistory   []EdgeSyncRecord  `json:"edgeSyncHistory,omitempty"`
}

// AuditLogEntry represents an audit log entry for privileged actions.
type AuditLogEntry struct {
	ID            string    `json:"id"`
	Timestamp     time.Time `json:"timestamp"`
	ActorUsername string    `json:"actorUsername"`
	Action        string    `json:"action"`
	TargetType    string    `json:"targetType"`
	TargetID      string    `json:"targetId,omitempty"`
	Details       string    `json:"details,omitempty"`
	IPAddress     string    `json:"ipAddress,omitempty"`
	UserAgent     string    `json:"userAgent,omitempty"`
}

// RouterOSIdentity holds discovered router identity and version information.
type RouterOSIdentity struct {
	Model           string    `json:"model"`
	BoardName       string    `json:"boardName"`
	Architecture    string    `json:"architecture"`
	Version         string    `json:"version"`
	BuildTime       string    `json:"buildTime"`
	FactoryFirmware string    `json:"factoryFirmware"`
	FreeMemory      int64     `json:"freeMemory"`
	TotalMemory     int64     `json:"totalMemory"`
	FreeHDDSpace    int64     `json:"freeHddSpace"`
	TotalHDDSpace   int64     `json:"totalHddSpace"`
	CPUCount        int       `json:"cpuCount"`
	CPUFrequency    int       `json:"cpuFrequency"`
	CPULoad         int       `json:"cpuLoad"`
	Uptime          string    `json:"uptime"`
	DiscoveredAt    time.Time `json:"discoveredAt"`
}

// RouterOSInterface represents a network interface discovered on the router.
type RouterOSInterface struct {
	Name         string `json:"name"`
	Type         string `json:"type"` // ether, bridge, wlan, vlan, pppoe, pptp, l2tp, sstp, ovpn, etc.
	MTU          int    `json:"mtu"`
	MACAddress   string `json:"macAddress"`
	Running      bool   `json:"running"`
	Disabled     bool   `json:"disabled"`
	Slave        bool   `json:"slave"`
	MasterName   string `json:"masterName,omitempty"`
	RxBytes      int64  `json:"rxBytes"`
	TxBytes      int64  `json:"txBytes"`
	RxPackets    int64  `json:"rxPackets"`
	TxPackets    int64  `json:"txPackets"`
	RxDrops      int64  `json:"rxDrops"`
	TxDrops      int64  `json:"txDrops"`
	RxErrors     int64  `json:"rxErrors"`
	TxErrors     int64  `json:"txErrors"`
	LastLinkUp   string `json:"lastLinkUp,omitempty"`
	LastLinkDown string `json:"lastLinkDown,omitempty"`
	Comment      string `json:"comment,omitempty"`
}

// RouterOSCapabilities represents discovered capabilities and supported features.
type RouterOSCapabilities struct {
	SupportsREST        bool      `json:"supportsRest"`
	SupportsAPI         bool      `json:"supportsApi"`
	SupportsAPISSL      bool      `json:"supportsApiSsl"`
	SupportsHotspot     bool      `json:"supportsHotspot"`
	SupportsPPP         bool      `json:"supportsPpp"`
	SupportsPPPoE       bool      `json:"supportsPppoe"`
	SupportsRADIUS      bool      `json:"supportsRadius"`
	SupportsTrafficFlow bool      `json:"supportsTrafficFlow"`
	SupportsNetFlow     bool      `json:"supportsNetflow"`
	SupportsIPFIX       bool      `json:"supportsIpfix"`
	SupportsDNS         bool      `json:"supportsDns"`
	SupportsDHCP        bool      `json:"supportsDhcp"`
	SupportsWireGuard   bool      `json:"supportsWireguard"`
	SupportsOpenVPN     bool      `json:"supportsOpenvpn"`
	SupportsSSTP        bool      `json:"supportsSstp"`
	SupportsL2TP        bool      `json:"supportsL2tp"`
	SupportsPPTP        bool      `json:"supportsPptp"`
	SupportsIPSec       bool      `json:"supportsIpsec"`
	SupportedPackages   []string  `json:"supportedPackages"`
	RESTEndpoints       []string  `json:"restEndpoints"`
	DiscoveredAt        time.Time `json:"discoveredAt"`
}

// RouterOSResources represents current router resource utilization.
type RouterOSResources struct {
	CPUUsage      int       `json:"cpuUsage"`    // percentage
	MemoryUsage   int       `json:"memoryUsage"` // percentage
	DiskUsage     int       `json:"diskUsage"`   // percentage
	TotalMemory   int64     `json:"totalMemory"` // bytes
	FreeMemory    int64     `json:"freeMemory"`  // bytes
	TotalDisk     int64     `json:"totalDisk"`   // bytes
	FreeDisk      int64     `json:"freeDisk"`    // bytes
	UptimeSeconds int64     `json:"uptimeSeconds"`
	Load1Min      float64   `json:"load1Min"`
	Load5Min      float64   `json:"load5Min"`
	Load15Min     float64   `json:"load15Min"`
	DiscoveredAt  time.Time `json:"discoveredAt"`
}

// HotspotActiveSession represents an active HotSpot session.
type HotspotActiveSession struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Address      string    `json:"address"`
	MACAddress   string    `json:"macAddress"`
	Server       string    `json:"server"`
	Uptime       string    `json:"uptime"`
	IdleTime     string    `json:"idleTime"`
	BytesIn      int64     `json:"bytesIn"`
	BytesOut     int64     `json:"bytesOut"`
	PacketsIn    int64     `json:"packetsIn"`
	PacketsOut   int64     `json:"packetsOut"`
	DiscoveredAt time.Time `json:"discoveredAt"`
}

// PPPActiveSession represents an active PPP/PPPoE session.
type PPPActiveSession struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Service      string    `json:"service"` // pppoe, pptp, l2tp, sstp, ovpn
	CallerID     string    `json:"callerId"`
	Address      string    `json:"address"`
	Uptime       string    `json:"uptime"`
	Encoding     string    `json:"encoding"`
	BytesIn      int64     `json:"bytesIn"`
	BytesOut     int64     `json:"bytesOut"`
	PacketsIn    int64     `json:"packetsIn"`
	PacketsOut   int64     `json:"packetsOut"`
	DiscoveredAt time.Time `json:"discoveredAt"`
}

// RouterSnapshot combines all discovered router information.
type RouterSnapshot struct {
	RouterID        string                 `json:"routerId"`
	Identity        *RouterOSIdentity      `json:"identity,omitempty"`
	Interfaces      []RouterOSInterface    `json:"interfaces,omitempty"`
	Capabilities    *RouterOSCapabilities  `json:"capabilities,omitempty"`
	Resources       *RouterOSResources     `json:"resources,omitempty"`
	HotspotSessions []HotspotActiveSession `json:"hotspotSessions,omitempty"`
	PPPSessions     []PPPActiveSession     `json:"pppSessions,omitempty"`
	DiscoveredAt    time.Time              `json:"discoveredAt"`
}

// NetworkIdentity represents a network identity discovered via DHCP, HotSpot, or PPP.
type NetworkIdentity struct {
	ID         string    `json:"id"`
	MACAddress string    `json:"macAddress"`
	IPAddress  string    `json:"ipAddress,omitempty"`
	Hostname   string    `json:"hostname,omitempty"`
	Username   string    `json:"username,omitempty"`
	SourceType string    `json:"sourceType"` // "dhcp", "hotspot", "ppp", "manual"
	RouterID   string    `json:"routerId"`
	FirstSeen  time.Time `json:"firstSeen"`
	LastSeen   time.Time `json:"lastSeen"`
	IsActive   bool      `json:"isActive"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// DeviceSession represents an active or historical device session (HotSpot, PPPoE, etc.).
type DeviceSession struct {
	ID                string     `json:"id"`
	NetworkIdentityID string     `json:"networkIdentityId"`
	SessionType       string     `json:"sessionType"`         // "hotspot", "pppoe", "pptp", "l2tp", "sstp", "ovpn"
	SessionID         string     `json:"sessionId,omitempty"` // router's internal session ID
	Username          string     `json:"username,omitempty"`
	CallerID          string     `json:"callerId,omitempty"`
	IPAddress         string     `json:"ipAddress,omitempty"`
	Encoding          string     `json:"encoding,omitempty"`
	RxBytes           int64      `json:"rxBytes"`
	TxBytes           int64      `json:"txBytes"`
	RxPackets         int64      `json:"rxPackets"`
	TxPackets         int64      `json:"txPackets"`
	UptimeSeconds     int64      `json:"uptimeSeconds,omitempty"`
	IdleTimeSeconds   int64      `json:"idleTimeSeconds,omitempty"`
	StartedAt         time.Time  `json:"startedAt"`
	EndedAt           *time.Time `json:"endedAt,omitempty"`
	IsActive          bool       `json:"isActive"`
	DiscoveredAt      time.Time  `json:"discoveredAt"`
	CreatedAt         time.Time  `json:"createdAt"`
}

// TrafficBucket represents aggregated traffic data for a time bucket.
type TrafficBucket struct {
	ID             string    `json:"id"`
	RouterID       string    `json:"routerId"`
	BucketType     string    `json:"bucketType"` // "hourly", "daily"
	BucketStart    time.Time `json:"bucketStart"`
	BucketEnd      time.Time `json:"bucketEnd"`
	RxBytes        int64     `json:"rxBytes"`
	TxBytes        int64     `json:"txBytes"`
	TotalBytes     int64     `json:"totalBytes"`
	PacketCount    int64     `json:"packetCount"`
	UniqueDevices  int       `json:"uniqueDevices"`
	UniqueSessions int       `json:"uniqueSessions"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// FlowRecord represents a NetFlow v5/v9 or IPFIX flow record.
// Only store what the exporter template provides; keep it minimal and schema-flexible.
type FlowRecord struct {
	ID              string    `json:"id"`
	RouterID        string    `json:"routerId"`
	ExporterID      string    `json:"exporterId"`
	TemplateID      int       `json:"templateId"`
	FlowStart       time.Time `json:"flowStart"`
	FlowEnd         time.Time `json:"flowEnd"`
	SrcIP           string    `json:"srcIp"`
	DstIP           string    `json:"dstIp"`
	SrcPort         int       `json:"srcPort"`
	DstPort         int       `json:"dstPort"`
	Protocol        int       `json:"protocol"`
	TCPFlags        int       `json:"tcpFlags"`
	BytesIn         int64     `json:"bytesIn"`
	BytesOut        int64     `json:"bytesOut"`
	PacketsIn       int64     `json:"packetsIn"`
	PacketsOut      int64     `json:"packetsOut"`
	InputIface      int       `json:"inputIface"`
	OutputIface     int       `json:"outputIface"`
	IsSampled       bool      `json:"isSampled"`
	SamplingRate    int       `json:"samplingRate"`
	ObservationTime time.Time `json:"observationTime"`
	CreatedAt       time.Time `json:"createdAt"`
}

// SyslogEvent is a minimized network event received from an authorized syslog exporter.
// Messages are bounded and must never be treated as payload or content inspection data.
type SyslogEvent struct {
	ID         string    `json:"id"`
	RouterID   string    `json:"routerId"`
	SourceIP   string    `json:"sourceIp"`
	Facility   int       `json:"facility"`
	Severity   int       `json:"severity"`
	Timestamp  time.Time `json:"timestamp"`
	Hostname   string    `json:"hostname,omitempty"`
	AppName    string    `json:"appName,omitempty"`
	Message    string    `json:"message"`
	ReceivedAt time.Time `json:"receivedAt"`
	CreatedAt  time.Time `json:"createdAt"`
}

// BackupMetadata represents a backup record.
type BackupMetadata struct {
	ID               string    `json:"id"`
	Filename         string    `json:"filename"`
	SizeBytes        int64     `json:"sizeBytes"`
	SHA256           string    `json:"sha256"`
	DeviceCount      int       `json:"deviceCount"`
	ObservationCount int       `json:"observationCount"`
	RouterCount      int       `json:"routerCount"`
	UserCount        int       `json:"userCount"`
	CreatedAt        time.Time `json:"createdAt"`
	Description      string    `json:"description,omitempty"`
}

// FlowTemplate represents a NetFlow v9/IPFIX template definition.
type FlowTemplate struct {
	ID         string    `json:"id"`
	RouterID   string    `json:"routerId"`
	ExporterID string    `json:"exporterId"`
	TemplateID uint16    `json:"templateId"`
	FieldCount uint16    `json:"fieldCount"`
	Fields     string    `json:"fields"` // JSON array of field types
	ObservedAt time.Time `json:"observedAt"`
	CreatedAt  time.Time `json:"createdAt"`
}

// RetentionPolicy defines age-based retention limits in days (0 = keep forever).
type RetentionPolicy struct {
	ObservationDays     int        `json:"observationDays"`
	TrafficBucketDays   int        `json:"trafficBucketDays"`
	DeviceSessionDays   int        `json:"deviceSessionDays"`
	AuditLogDays        int        `json:"auditLogDays"`
	EdgeSyncHistoryDays int        `json:"edgeSyncHistoryDays"`
	EdgeSpoolSentDays   int        `json:"edgeSpoolSentDays"`
	UpdatedAt           *time.Time `json:"updatedAt,omitempty"`
	UpdatedBy           string     `json:"updatedBy,omitempty"`
}

// RetentionPurgeResult summarizes records removed during a retention enforcement pass.
type RetentionPurgeResult struct {
	ExecutedAt            time.Time `json:"executedAt"`
	ObservationsDeleted   int       `json:"observationsDeleted"`
	TrafficBucketsDeleted int       `json:"trafficBucketsDeleted"`
	DeviceSessionsDeleted int       `json:"deviceSessionsDeleted"`
	AuditLogsDeleted      int       `json:"auditLogsDeleted"`
	EdgeSyncDeleted       int       `json:"edgeSyncDeleted"`
	EdgeSpoolDeleted      int       `json:"edgeSpoolDeleted"`
	FlowRecordsDeleted    int       `json:"flowRecordsDeleted"`
	SyslogEventsDeleted   int       `json:"syslogEventsDeleted"`
}

package store

import (
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// Store defines the common interface for all store implementations.
type Store interface {
	DataFile() string
	IsSeededDemo() bool
	LastPersistError() error

	// Ping reports whether the backing store is reachable. It is used by the readiness
	// endpoint so a broken database cannot masquerade as healthy.
	Ping() error

	// Setup & superuser (legacy, for backward compatibility)
	SetupStatus() (state model.SetupState, hasSuperuser bool, superuserName string)
	CompleteSetup(username, email, password string, initialRouter *model.RouterProfile) error
	ResetSuperuserPassword(username, newPassword string) error
	VerifySuperuser(username, password string) bool

	// RBAC User management
	CreateUser(username, email, password string, role model.Role) (*model.User, error)
	GetUserByUsername(username string) (*model.User, error)
	GetUserByID(id string) (*model.User, error)
	ListUsers() ([]*model.User, error)
	UpdateUser(user *model.User) error
	DeleteUser(id string) error
	VerifyUserPassword(username, password string) bool
	LinkUserToNetworkIdentity(userID, networkIdentityID string) error

	// Site management (AV-027)
	ListSites() []model.Site
	GetSite(id string) (*model.Site, error)
	UpsertSite(site model.Site) (model.Site, error)
	DeleteSite(id string) (bool, error)

	// Router management
	ListRouters() []model.RouterProfile
	UpsertRouter(profile model.RouterProfile) (model.RouterProfile, error)
	UpdateRouterHealth(routerID string, ok bool, note string, checkedAt time.Time) error
	DeleteRouter(routerID string) (bool, error)
	GetRouterWithCredentials(routerID string) (*model.RouterProfile, error)

	// Environment monitoring
	EnvMonitorConfig() model.EnvMonitorConfig
	SaveEnvMonitorConfig(cfg model.EnvMonitorConfig) error

	// Analytics data
	Snapshot() ([]model.Device, []model.Observation)
	UpsertDevices(incoming []model.Device) int
	AddObservations(incoming []model.Observation) int
	UpdateDeviceMapping(id, label, owner, group string) (model.Device, bool)

	// Audit log
	WriteAuditLog(entry *model.AuditLogEntry) error
	GetAuditLog(limit, offset int) ([]*model.AuditLogEntry, error)

	// Network Identity & Device Sessions (AV-019)
	UpsertNetworkIdentity(ni *model.NetworkIdentity) error
	GetNetworkIdentityByMAC(routerID, macAddress string) (*model.NetworkIdentity, error)
	ListNetworkIdentities(routerID string) ([]*model.NetworkIdentity, error)
	UpsertDeviceSession(ds *model.DeviceSession) error
	GetActiveDeviceSessions(networkIdentityID string) ([]*model.DeviceSession, error)
	ListDeviceSessions(routerID, sessionType string, activeOnly bool, limit int) ([]*model.DeviceSession, error)
	EndDeviceSession(sessionID string, endedAt time.Time) error

	// Traffic Aggregation (AV-020)
	UpsertTrafficBucket(tb *model.TrafficBucket) error
	GetTrafficBuckets(routerID, bucketType string, limit int) ([]*model.TrafficBucket, error)
	UpdateRouterSourceHealth(routerID, health, lastError string, consecutiveFailures int) error
	GetRouterSourceHealth(routerID string) (health string, lastError string, consecutiveFailures int, err error)

	// Backup/Restore (AV-022)
	CreateBackupMetadata(bm *model.BackupMetadata) error
	ListBackupMetadata(limit int) ([]*model.BackupMetadata, error)
	// BackupTo performs a consistent online backup of the database to the given file path
	// using SQLite's VACUUM INTO (atomic, WAL-safe). Returns error on failure.
	BackupTo(destPath string) error
	ExportFullSnapshot() (model.StateSnapshot, error)
	ImportFullSnapshot(snap model.StateSnapshot) error

	// Flow Records (AV-023 NetFlow/IPFIX)
	UpsertFlowRecords(records []model.FlowRecord) int
	GetFlowRecords(routerID, exporterID string, limit int) ([]*model.FlowRecord, error)
	GetFlowRecordsByTime(routerID string, start, end time.Time, limit int) ([]*model.FlowRecord, error)

	// Syslog Events (AV-024)
	UpsertSyslogEvents(events []model.SyslogEvent) int
	GetSyslogEvents(routerID string, severity *int, limit int) ([]*model.SyslogEvent, error)
	GetSyslogEventsByTime(routerID string, start, end time.Time, severity *int, limit int) ([]*model.SyslogEvent, error)
	DeleteSyslogEventsBefore(routerID string, cutoff time.Time) int

	// Edge synchronization replay protection (AV-028)
	IngestEdgeSyncBatch(batch model.EdgeSyncBatch) (alreadyProcessed bool, observationsIngested, devicesIngested int, err error)

	// Edge spool for durable outbound forwarding (AV-028)
	GetPendingEdgeSpool(limit int) ([]model.EdgeSpoolEntry, error)
	InsertEdgeSpool(entry model.EdgeSpoolEntry) error
	MarkEdgeSpoolSent(id string) error
	UpdateEdgeSpoolAttempt(id string, attempt int, nextAttempt time.Time, lastError string) error
	PoisonEdgeSpool(id string, reason string) error

	// Classification Sources (AV-025)
	UpsertClassificationSource(source model.ClassificationSource) error
	ListClassificationSources(includeDisabled bool) ([]model.ClassificationSource, error)
	GetClassificationSource(id string) (*model.ClassificationSource, error)
	DeleteClassificationSource(id string) (bool, error)
	UpsertClassificationRule(rule model.ClassificationRule) error
	DeleteClassificationRule(id string) (bool, error)
	ActiveClassificationRules(now time.Time) ([]model.ClassificationRule, error)

	// Retention & Governance (AV-030)
	GetRetentionPolicy() (model.RetentionPolicy, error)
	SaveRetentionPolicy(policy model.RetentionPolicy) error
	EnforceRetention(now time.Time) (model.RetentionPurgeResult, error)

	Close() error
}

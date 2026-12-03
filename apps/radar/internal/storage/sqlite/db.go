package sqlite

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Open opens a SQLite database with WAL mode and busy timeout.
func Open(path string) (*sql.DB, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("mkdir %s: %w", dir, err)
	}

	db, err := sql.Open("sqlite", path+"?_busy_timeout=5000&_journal_mode=WAL")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Verify WAL mode
	var journalMode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&journalMode); err != nil {
		return nil, fmt.Errorf("pragma journal_mode: %w", err)
	}
	if journalMode != "wal" {
		return nil, fmt.Errorf("expected WAL journal mode, got %s", journalMode)
	}

	// Set busy timeout
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		return nil, fmt.Errorf("pragma busy_timeout: %w", err)
	}

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, fmt.Errorf("pragma foreign_keys: %w", err)
	}

	return db, nil
}

// Migration represents a single schema migration.
type Migration struct {
	Version     int
	Description string
	Up          string
	Down        string
	Checksum    string
}

// AllMigrations returns all migrations in order.
func AllMigrations() []Migration {
	return []Migration{
		{
			Version:     1,
			Description: "Initial schema: devices, observations, routers, superusers, sessions, migration_history",
			Up: `
CREATE TABLE IF NOT EXISTS devices (
    id TEXT PRIMARY KEY,
    ip TEXT NOT NULL,
    mac TEXT NOT NULL,
    hostname TEXT,
    label TEXT,
    owner TEXT,
    group_name TEXT,
    interface_name TEXT,
    rx_bytes INTEGER DEFAULT 0,
    tx_bytes INTEGER DEFAULT 0,
    query_count INTEGER DEFAULT 0,
    top_category TEXT,
    last_seen DATETIME NOT NULL,
    router_source TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_devices_ip ON devices(ip);
CREATE INDEX IF NOT EXISTS idx_devices_last_seen ON devices(last_seen);

CREATE TABLE IF NOT EXISTS observations (
    id TEXT PRIMARY KEY,
    timestamp DATETIME NOT NULL,
    source_ip TEXT NOT NULL,
    device_id TEXT NOT NULL,
    device_label TEXT,
    domain TEXT,
    category TEXT,
    matched_rule TEXT,
    protocol TEXT,
    port INTEGER,
    rx_bytes INTEGER DEFAULT 0,
    tx_bytes INTEGER DEFAULT 0,
    signal_type TEXT NOT NULL,
    router TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_observations_timestamp ON observations(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_observations_device_id ON observations(device_id);
CREATE INDEX IF NOT EXISTS idx_observations_source_ip ON observations(source_ip);
CREATE INDEX IF NOT EXISTS idx_observations_signal_type ON observations(signal_type);

CREATE TABLE IF NOT EXISTS routers (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    vendor TEXT NOT NULL,
    host TEXT NOT NULL,
    protocol TEXT NOT NULL,
    port INTEGER NOT NULL,
    username TEXT,
    password_env_var TEXT,
    poll_interval_sec INTEGER NOT NULL DEFAULT 60,
    location TEXT,
    enabled BOOLEAN NOT NULL DEFAULT 1,
    last_checked_at DATETIME,
    last_check_ok BOOLEAN,
    last_check_note TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS superusers (
    username TEXT PRIMARY KEY,
    email TEXT,
    password_hash TEXT NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
    token_id TEXT PRIMARY KEY,
    username TEXT NOT NULL,
    issued_at DATETIME NOT NULL,
    expires_at DATETIME NOT NULL,
    revoked_at DATETIME,
    FOREIGN KEY (username) REFERENCES superusers(username)
);

CREATE INDEX IF NOT EXISTS idx_sessions_username ON sessions(username);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS env_monitoring (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    enabled BOOLEAN NOT NULL DEFAULT 1,
    auto_enabled_at DATETIME,
    include_host_interfaces BOOLEAN NOT NULL DEFAULT 1,
    include_runtime_metrics BOOLEAN NOT NULL DEFAULT 1,
    include_collector_health BOOLEAN NOT NULL DEFAULT 1,
    include_storage_health BOOLEAN NOT NULL DEFAULT 1,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS migration_history (
    version INTEGER PRIMARY KEY,
    description TEXT NOT NULL,
    checksum TEXT NOT NULL,
    applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    rolled_back_at DATETIME
);

CREATE TABLE IF NOT EXISTS setup_state (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    completed BOOLEAN NOT NULL DEFAULT 0,
    completed_at DATETIME,
    legacy_detected BOOLEAN NOT NULL DEFAULT 0,
    env_monitoring_auto_enabled BOOLEAN NOT NULL DEFAULT 1,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`,
			Down: `
DROP TABLE IF EXISTS setup_state;
DROP TABLE IF EXISTS env_monitoring;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS superusers;
DROP TABLE IF EXISTS routers;
DROP TABLE IF EXISTS observations;
DROP TABLE IF EXISTS devices;
`,
			Checksum: "f0d54d20333daeb0b0035c5ee3999c6d4f23000fab7737cf435cff6f6cc05b66",
		},
		{
			Version:     2,
			Description: "RBAC users table, audit log, router credential encryption",
			Up: `
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    email TEXT,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'viewer',
    network_identity_id TEXT,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

CREATE TABLE IF NOT EXISTS audit_log (
    id TEXT PRIMARY KEY,
    timestamp DATETIME NOT NULL,
    actor_username TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id TEXT,
    details TEXT,
    ip_address TEXT,
    user_agent TEXT
);

CREATE INDEX IF NOT EXISTS idx_audit_log_timestamp ON audit_log(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_audit_log_actor ON audit_log(actor_username);

-- Add encrypted_password column to routers for storing encrypted credentials
ALTER TABLE routers ADD COLUMN encrypted_password TEXT;
`,
			Down: `
DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS users;
-- SQLite doesn't support DROP COLUMN easily, so we leave encrypted_password
`,
			Checksum: "v2-rbac-audit-encryption",
		},
		{
			Version:     3,
			Description: "Network identities and device sessions for HotSpot/PPP tracking",
			Up: `
	CREATE TABLE IF NOT EXISTS network_identities (
	    id TEXT PRIMARY KEY,
	    mac_address TEXT NOT NULL,
	    ip_address TEXT,
	    hostname TEXT,
	    username TEXT,
	    source_type TEXT NOT NULL, -- 'dhcp', 'hotspot', 'ppp', 'manual'
	    router_id TEXT NOT NULL,
	    first_seen DATETIME NOT NULL,
	    last_seen DATETIME NOT NULL,
	    is_active BOOLEAN NOT NULL DEFAULT 1,
	    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_network_identities_mac ON network_identities(mac_address);
	CREATE INDEX IF NOT EXISTS idx_network_identities_ip ON network_identities(ip_address);
	CREATE INDEX IF NOT EXISTS idx_network_identities_router ON network_identities(router_id);
	CREATE INDEX IF NOT EXISTS idx_network_identities_active ON network_identities(is_active);

	CREATE TABLE IF NOT EXISTS device_sessions (
	    id TEXT PRIMARY KEY,
	    network_identity_id TEXT NOT NULL,
	    session_type TEXT NOT NULL, -- 'hotspot', 'pppoe', 'pptp', 'l2tp', 'sstp', 'ovpn'
	    session_id TEXT, -- router's internal session ID
	    username TEXT,
	    caller_id TEXT,
	    ip_address TEXT,
	    encoding TEXT,
	    rx_bytes INTEGER DEFAULT 0,
	    tx_bytes INTEGER DEFAULT 0,
	    rx_packets INTEGER DEFAULT 0,
	    tx_packets INTEGER DEFAULT 0,
	    uptime_seconds INTEGER,
	    idle_time_seconds INTEGER,
	    started_at DATETIME NOT NULL,
	    ended_at DATETIME,
	    is_active BOOLEAN NOT NULL DEFAULT 1,
	    discovered_at DATETIME NOT NULL,
	    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	    FOREIGN KEY (network_identity_id) REFERENCES network_identities(id)
	);

	CREATE INDEX IF NOT EXISTS idx_device_sessions_identity ON device_sessions(network_identity_id);
	CREATE INDEX IF NOT EXISTS idx_device_sessions_type ON device_sessions(session_type);
	CREATE INDEX IF NOT EXISTS idx_device_sessions_active ON device_sessions(is_active);
	CREATE INDEX IF NOT EXISTS idx_device_sessions_started ON device_sessions(started_at DESC);

	-- Add source_health and last_poll_error to routers for AV-020
	ALTER TABLE routers ADD COLUMN source_health TEXT NOT NULL DEFAULT 'unknown'; -- 'healthy', 'degraded', 'unhealthy', 'unknown'
	ALTER TABLE routers ADD COLUMN last_poll_error TEXT;
	ALTER TABLE routers ADD COLUMN consecutive_failures INTEGER NOT NULL DEFAULT 0;
	`,
			Down: `
	DROP TABLE IF EXISTS device_sessions;
	DROP TABLE IF EXISTS network_identities;
	-- SQLite doesn't support DROP COLUMN easily, so we leave source_health, last_poll_error, consecutive_failures
	`,
			Checksum: "v3-network-identities-sessions",
		},
		{
			Version:     4,
			Description: "Traffic aggregation buckets for hourly/daily analytics",
			Up: `
	CREATE TABLE IF NOT EXISTS traffic_buckets (
	    id TEXT PRIMARY KEY,
	    router_id TEXT NOT NULL,
	    bucket_type TEXT NOT NULL, -- 'hourly', 'daily'
	    bucket_start DATETIME NOT NULL,
	    bucket_end DATETIME NOT NULL,
	    rx_bytes INTEGER NOT NULL DEFAULT 0,
	    tx_bytes INTEGER NOT NULL DEFAULT 0,
	    total_bytes INTEGER NOT NULL DEFAULT 0,
	    packet_count INTEGER NOT NULL DEFAULT 0,
	    unique_devices INTEGER NOT NULL DEFAULT 0,
	    unique_sessions INTEGER NOT NULL DEFAULT 0,
	    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_traffic_buckets_router ON traffic_buckets(router_id);
	CREATE INDEX IF NOT EXISTS idx_traffic_buckets_type_start ON traffic_buckets(bucket_type, bucket_start DESC);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_traffic_buckets_unique ON traffic_buckets(router_id, bucket_type, bucket_start);

	-- Add backup metadata table for AV-022
	CREATE TABLE IF NOT EXISTS backup_metadata (
	    id TEXT PRIMARY KEY,
	    filename TEXT NOT NULL,
	    size_bytes INTEGER NOT NULL,
	    sha256 TEXT NOT NULL,
	    device_count INTEGER NOT NULL,
	    observation_count INTEGER NOT NULL,
	    router_count INTEGER NOT NULL,
	    user_count INTEGER NOT NULL,
	    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	    description TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_backup_metadata_created ON backup_metadata(created_at DESC);
	`,
			Down: `
	DROP TABLE IF EXISTS backup_metadata;
	DROP TABLE IF EXISTS traffic_buckets;
	`,
			Checksum: "v4-traffic-buckets-backup-metadata",
		},
		{
			Version:     5,
			Description: "Flow records table for NetFlow v5/v9/IPFIX ingestion (AV-023)",
			Up: `
		CREATE TABLE IF NOT EXISTS flow_records (
		    id TEXT PRIMARY KEY,
		    router_id TEXT NOT NULL,
		    exporter_id TEXT NOT NULL,
		    template_id INTEGER NOT NULL,
		    flow_start DATETIME NOT NULL,
		    flow_end DATETIME NOT NULL,
		    src_ip TEXT NOT NULL,
		    dst_ip TEXT NOT NULL,
		    src_port INTEGER NOT NULL DEFAULT 0,
		    dst_port INTEGER NOT NULL DEFAULT 0,
		    protocol INTEGER NOT NULL DEFAULT 0,
		    tcp_flags INTEGER NOT NULL DEFAULT 0,
		    bytes_in INTEGER NOT NULL DEFAULT 0,
		    bytes_out INTEGER NOT NULL DEFAULT 0,
		    packets_in INTEGER NOT NULL DEFAULT 0,
		    packets_out INTEGER NOT NULL DEFAULT 0,
		    input_iface INTEGER NOT NULL DEFAULT 0,
		    output_iface INTEGER NOT NULL DEFAULT 0,
		    is_sampled BOOLEAN NOT NULL DEFAULT 0,
		    sampling_rate INTEGER NOT NULL DEFAULT 0,
		    observation_time DATETIME NOT NULL,
		    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_flow_records_router ON flow_records(router_id);
		CREATE INDEX IF NOT EXISTS idx_flow_records_exporter ON flow_records(exporter_id);
		CREATE INDEX IF NOT EXISTS idx_flow_records_time ON flow_records(observation_time DESC);
		CREATE INDEX IF NOT EXISTS idx_flow_records_src_dst ON flow_records(src_ip, dst_ip);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_flow_records_unique ON flow_records(router_id, exporter_id, template_id, flow_start, src_ip, dst_ip, src_port, dst_port, protocol);
		`,
			Down: `
		DROP TABLE IF EXISTS flow_records;
		`,
			Checksum: "v5-flow-records-netflow-ipfix",
		},
		{
			Version:     6,
			Description: "NetFlow receiver settings and syslog events (AV-023/AV-024)",
			Up: `
		ALTER TABLE routers ADD COLUMN netflow_port INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE routers ADD COLUMN netflow_allowed_cidrs TEXT NOT NULL DEFAULT '';
		ALTER TABLE routers ADD COLUMN netflow_retention_days INTEGER NOT NULL DEFAULT 0;

		CREATE TABLE IF NOT EXISTS syslog_events (
		    id TEXT PRIMARY KEY,
		    router_id TEXT NOT NULL,
		    source_ip TEXT NOT NULL,
		    facility INTEGER NOT NULL DEFAULT 0,
		    severity INTEGER NOT NULL DEFAULT 0,
		    timestamp DATETIME NOT NULL,
		    hostname TEXT,
		    app_name TEXT,
		    message TEXT NOT NULL,
		    received_at DATETIME NOT NULL,
		    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_syslog_events_router ON syslog_events(router_id);
		CREATE INDEX IF NOT EXISTS idx_syslog_events_time ON syslog_events(timestamp DESC);
		`,
			Down: `
		DROP TABLE IF EXISTS syslog_events;
		`,
			Checksum: "v6-netflow-receiver-syslog-events",
		},
		{
			Version:     7,
			Description: "Syslog receiver settings (AV-024)",
			Up: `
		ALTER TABLE routers ADD COLUMN syslog_port INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE routers ADD COLUMN syslog_allowed_cidrs TEXT NOT NULL DEFAULT '';
		ALTER TABLE routers ADD COLUMN syslog_retention_days INTEGER NOT NULL DEFAULT 0;
		`,
			Down: `
		-- SQLite cannot drop columns without a table rebuild; settings are additive and harmless.
		`,
			Checksum: "v7-syslog-receiver-settings",
		},
		{
			Version:     8,
			Description: "Configurable classification rule sources (AV-025)",
			Up: `
		CREATE TABLE IF NOT EXISTS classification_sources (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			version TEXT NOT NULL,
			kind TEXT NOT NULL,
			authority TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			expires_at DATETIME,
			updated_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL
		);
		CREATE TABLE IF NOT EXISTS classification_rules (
			id TEXT PRIMARY KEY,
			source_id TEXT NOT NULL,
			suffix TEXT NOT NULL,
			category TEXT NOT NULL,
			confidence TEXT NOT NULL DEFAULT 'medium',
			expires_at DATETIME,
			updated_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL,
			UNIQUE (source_id, suffix)
		);
		CREATE INDEX IF NOT EXISTS idx_classification_rules_suffix ON classification_rules(suffix);
		CREATE INDEX IF NOT EXISTS idx_classification_rules_source ON classification_rules(source_id);
		`,
			Down: `
		-- SQLite cannot drop tables without rebuilding; rule data is additive.
		`,
			Checksum: "v8-classification-rule-sources",
		},
		{
			Version:     9,
			Description: "Sites and router grouping (AV-027)",
			Up: `
		CREATE TABLE IF NOT EXISTS sites (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			location TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
		ALTER TABLE routers ADD COLUMN site_id TEXT NOT NULL DEFAULT '';
		ALTER TABLE routers ADD COLUMN tags TEXT NOT NULL DEFAULT '';
		CREATE INDEX IF NOT EXISTS idx_routers_site_id ON routers(site_id);
		`,
			Down: `
			-- SQLite cannot drop columns without a table rebuild. Site metadata is additive.
		`,
			Checksum: "v9-sites-router-grouping",
		},
		{
			Version:     10,
			Description: "Site name uniqueness and referential integrity (AV-027)",
			Up: `
		-- Enforce unique site names at database level.
		CREATE UNIQUE INDEX IF NOT EXISTS idx_sites_name ON sites(name);
		-- Referential integrity is enforced at application layer (DeleteSite refuses when routers reference the site).
		-- Adding a FOREIGN KEY to existing routers.site_id requires table rebuild in SQLite; migration skipped.
		`,
			Down: `
			DROP INDEX IF EXISTS idx_sites_name;
		`,
			Checksum: "v10-site-uniqueness-referential",
		},
		{
			Version:     11,
			Description: "Edge sync replay protection (AV-028)",
			Up: `
		CREATE TABLE IF NOT EXISTS edge_sync_history (
			batch_id TEXT PRIMARY KEY,
			site_id TEXT NOT NULL DEFAULT '',
			router_id TEXT NOT NULL DEFAULT '',
			received_at DATETIME NOT NULL,
			observation_count INTEGER NOT NULL DEFAULT 0,
			device_count INTEGER NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_edge_sync_received_at ON edge_sync_history(received_at);
		`,
			Down: `
			DROP INDEX IF EXISTS idx_edge_sync_received_at;
			DROP TABLE IF EXISTS edge_sync_history;
		`,
			Checksum: "v11-edge-sync-replay-protection",
		},
		{
			Version:     12,
			Description: "Edge spool for durable outbound forwarding (AV-028)",
			Up: `
		CREATE TABLE IF NOT EXISTS edge_spool (
			id TEXT PRIMARY KEY,
			batch_id TEXT NOT NULL,
			site_id TEXT NOT NULL DEFAULT '',
			router_id TEXT NOT NULL DEFAULT '',
			payload BLOB NOT NULL,
			created_at DATETIME NOT NULL,
			attempt_count INTEGER NOT NULL DEFAULT 0,
			next_attempt DATETIME NOT NULL,
			last_error TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'poisoned'))
		);
		CREATE INDEX IF NOT EXISTS idx_edge_spool_status_next ON edge_spool(status, next_attempt);
		CREATE INDEX IF NOT EXISTS idx_edge_spool_batch_id ON edge_spool(batch_id);
		`,
			Down: `
		DROP INDEX IF EXISTS idx_edge_spool_status_next;
		DROP INDEX IF EXISTS idx_edge_spool_batch_id;
		DROP TABLE IF EXISTS edge_spool;
		`,
			Checksum: "v12-edge-spool-durable-forwarding",
		},
		{
			Version:     13,
			Description: "Retention policy configuration table (AV-030)",
			Up: `
		CREATE TABLE IF NOT EXISTS retention_policy (
			id TEXT PRIMARY KEY,
			observation_days INTEGER NOT NULL DEFAULT 0,
			traffic_bucket_days INTEGER NOT NULL DEFAULT 0,
			device_session_days INTEGER NOT NULL DEFAULT 0,
			audit_log_days INTEGER NOT NULL DEFAULT 0,
			edge_sync_history_days INTEGER NOT NULL DEFAULT 0,
			edge_spool_sent_days INTEGER NOT NULL DEFAULT 0,
			updated_at DATETIME,
			updated_by TEXT NOT NULL DEFAULT ''
		);
		`,
			Down: `
		DROP TABLE IF EXISTS retention_policy;
		`,
			Checksum: "v13-retention-policy",
		},
	}
}

// ApplyMigrations applies all pending migrations.
func ApplyMigrations(db *sql.DB) error {
	// Ensure migration_history table exists
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS migration_history (
			version INTEGER PRIMARY KEY,
			description TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			rolled_back_at DATETIME
		);
	`); err != nil {
		return fmt.Errorf("create migration_history: %w", err)
	}

	migrations := AllMigrations()
	for _, m := range migrations {
		// Check if already applied and not rolled back
		var appliedVersion int
		err := db.QueryRow("SELECT version FROM migration_history WHERE version = ? AND rolled_back_at IS NULL", m.Version).Scan(&appliedVersion)
		if err == nil {
			// Already applied, verify checksum
			var storedChecksum string
			if err := db.QueryRow("SELECT checksum FROM migration_history WHERE version = ? AND rolled_back_at IS NULL", m.Version).Scan(&storedChecksum); err != nil {
				return fmt.Errorf("check checksum for version %d: %w", m.Version, err)
			}
			if m.Version == 1 && storedChecksum == "d41d8cd98f00b204e9800998ecf8427e" {
				if _, err := db.Exec("UPDATE migration_history SET checksum = ? WHERE version = 1 AND rolled_back_at IS NULL", m.Checksum); err != nil {
					return fmt.Errorf("normalize migration 1 checksum: %w", err)
				}
				continue
			}
			if storedChecksum != m.Checksum {
				return fmt.Errorf("checksum mismatch for migration %d: stored=%s computed=%s", m.Version, storedChecksum, m.Checksum)
			}
			continue
		}
		if err != sql.ErrNoRows {
			return fmt.Errorf("check migration %d: %w", m.Version, err)
		}

		// Check if previously rolled back
		var rolledBackAt sql.NullTime
		err = db.QueryRow("SELECT rolled_back_at FROM migration_history WHERE version = ?", m.Version).Scan(&rolledBackAt)
		if err == nil && rolledBackAt.Valid {
			// Previously rolled back, re-apply by updating the existing row
			tx, err := db.Begin()
			if err != nil {
				return fmt.Errorf("begin tx for re-apply migration %d: %w", m.Version, err)
			}

			if _, err := tx.Exec(m.Up); err != nil {
				tx.Rollback()
				return fmt.Errorf("re-apply migration %d (%s): %w", m.Version, m.Description, err)
			}

			if _, err := tx.Exec("UPDATE migration_history SET rolled_back_at = NULL, applied_at = ?, checksum = ? WHERE version = ?",
				time.Now().UTC(), m.Checksum, m.Version); err != nil {
				tx.Rollback()
				return fmt.Errorf("record re-apply migration %d: %w", m.Version, err)
			}

			if err := tx.Commit(); err != nil {
				return fmt.Errorf("commit re-apply migration %d: %w", m.Version, err)
			}
			continue
		}
		if err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("check rolled-back migration %d: %w", m.Version, err)
		}

		// Apply migration (first time)
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin tx for migration %d: %w", m.Version, err)
		}

		if _, err := tx.Exec(m.Up); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply migration %d (%s): %w", m.Version, m.Description, err)
		}

		if _, err := tx.Exec("INSERT INTO migration_history (version, description, checksum, applied_at) VALUES (?, ?, ?, ?)",
			m.Version, m.Description, m.Checksum, time.Now().UTC()); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %d: %w", m.Version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", m.Version, err)
		}
	}

	return nil
}

// GetAppliedVersion returns the highest applied migration version.
func GetAppliedVersion(db *sql.DB) (int, error) {
	var version int
	err := db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM migration_history WHERE rolled_back_at IS NULL").Scan(&version)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return version, err
}

// RollbackMigration rolls back a specific migration version.
func RollbackMigration(db *sql.DB, version int) error {
	migrations := AllMigrations()
	var migration Migration
	found := false
	for _, m := range migrations {
		if m.Version == version {
			migration = m
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("migration version %d not found", version)
	}

	// Check if applied and not already rolled back
	var rolledBackAt sql.NullTime
	err := db.QueryRow("SELECT rolled_back_at FROM migration_history WHERE version = ?", version).Scan(&rolledBackAt)
	if err == sql.ErrNoRows {
		return fmt.Errorf("migration %d not applied", version)
	}
	if err != nil {
		return fmt.Errorf("check migration %d: %w", version, err)
	}
	if rolledBackAt.Valid {
		return fmt.Errorf("migration %d already rolled back", version)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx for rollback %d: %w", version, err)
	}

	if _, err := tx.Exec(migration.Down); err != nil {
		tx.Rollback()
		return fmt.Errorf("rollback migration %d: %w", version, err)
	}

	if _, err := tx.Exec("UPDATE migration_history SET rolled_back_at = ? WHERE version = ?", time.Now().UTC(), version); err != nil {
		tx.Rollback()
		return fmt.Errorf("record rollback %d: %w", version, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rollback %d: %w", version, err)
	}

	return nil
}

// MigrationReceipt represents a migration receipt.
type MigrationReceipt struct {
	Timestamp   time.Time `json:"timestamp"`
	FromVersion int       `json:"fromVersion"`
	ToVersion   int       `json:"toVersion"`
	Checksum    string    `json:"checksum"`
	DBPath      string    `json:"dbPath"`
}

// WriteReceipt writes a migration receipt to file.
func WriteReceipt(path string, receipt MigrationReceipt) error {
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal receipt: %w", err)
	}
	return os.WriteFile(path, data, 0o600)
}

// EnsureSingleSuperAdminIndex installs a partial unique index guaranteeing that at most one
// superadmin row can exist. This is the SQL-layer backstop behind the bootstrap check in
// CreateUser: two processes (or two store instances) racing to create the first administrator
// cannot both succeed, because the database itself rejects the second insert.
//
// It is intentionally tolerant. A legacy database that already contains multiple superadmin
// rows must still open, so in that case the index is skipped and a human-readable reason is
// returned instead of failing startup.
func EnsureSingleSuperAdminIndex(db *sql.DB) (string, error) {
	var superAdmins int
	if err := db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'superadmin'").Scan(&superAdmins); err != nil {
		return "", fmt.Errorf("count superadmins: %w", err)
	}
	if superAdmins > 1 {
		return fmt.Sprintf("skipped: %d superadmin rows already exist; resolve duplicates before the single-superadmin index can be installed", superAdmins), nil
	}
	if _, err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_single_superadmin ON users(role) WHERE role = 'superadmin'`); err != nil {
		return "", fmt.Errorf("create single-superadmin index: %w", err)
	}
	return "installed", nil
}

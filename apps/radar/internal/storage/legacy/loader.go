package legacy

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/storage/sqlite"
)

// LegacyStateSnapshot represents the v0.1.0 JSON state format.
type LegacyStateSnapshot struct {
	Version       string              `json:"version"`
	SavedAt       time.Time           `json:"savedAt"`
	SeededDemo    bool                `json:"seededDemo,omitempty"`
	Setup         *model.SetupState   `json:"setup,omitempty"`
	Superuser     *model.SuperuserRecord `json:"superuser,omitempty"`
	Routers       []model.RouterProfile `json:"routers,omitempty"`
	EnvMonitoring *model.EnvMonitorConfig `json:"envMonitoring,omitempty"`
	Devices       []model.Device      `json:"devices"`
	Observations  []model.Observation `json:"observations"`
}

// Validate validates the legacy snapshot structure.
func Validate(snap *LegacyStateSnapshot) error {
	if snap.Version == "" {
		return errors.New("missing version")
	}
	if snap.Devices == nil {
		snap.Devices = []model.Device{}
	}
	if snap.Observations == nil {
		snap.Observations = []model.Observation{}
	}
	if snap.Routers == nil {
		snap.Routers = []model.RouterProfile{}
	}
	return nil
}

// LoadLegacy loads and validates a legacy JSON state file.
func LoadLegacy(path string) (*LegacyStateSnapshot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read legacy file: %w", err)
	}

	var snap LegacyStateSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, fmt.Errorf("unmarshal legacy JSON: %w", err)
	}

	if err := Validate(&snap); err != nil {
		return nil, fmt.Errorf("validate legacy: %w", err)
	}

	return &snap, nil
}

// MigrateToSQLite migrates legacy data to SQLite database.
func MigrateToSQLite(legacyPath, dbPath string) (*sqlite.MigrationReceipt, error) {
	snap, err := LoadLegacy(legacyPath)
	if err != nil {
		return nil, err
	}

	db, err := sqlite.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	defer db.Close()

	if err := sqlite.ApplyMigrations(db); err != nil {
		return nil, fmt.Errorf("apply migrations: %w", err)
	}

	// Migrate devices
	deviceStmt, err := db.Prepare(`
		INSERT OR REPLACE INTO devices (
			id, ip, mac, hostname, label, owner, group_name, interface_name,
			rx_bytes, tx_bytes, query_count, top_category, last_seen, router_source,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return nil, fmt.Errorf("prepare device stmt: %w", err)
	}
	defer deviceStmt.Close()

	now := time.Now().UTC()
	for _, d := range snap.Devices {
		if d.ID == "" {
			continue
		}
		_, err := deviceStmt.Exec(
			d.ID, d.IP, d.MAC, d.Hostname, d.Label, d.Owner, d.Group, d.Interface,
			d.RxBytes, d.TxBytes, d.QueryCount, d.TopCategory, d.LastSeen.UTC(), d.RouterSource,
			now, now,
		)
		if err != nil {
			return nil, fmt.Errorf("insert device %s: %w", d.ID, err)
		}
	}

	// Migrate observations
	obsStmt, err := db.Prepare(`
		INSERT OR REPLACE INTO observations (
			id, timestamp, source_ip, device_id, device_label, domain, category,
			matched_rule, protocol, port, rx_bytes, tx_bytes, signal_type, router, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return nil, fmt.Errorf("prepare observation stmt: %w", err)
	}
	defer obsStmt.Close()

	for _, o := range snap.Observations {
		if o.ID == "" {
			continue
		}
		_, err := obsStmt.Exec(
			o.ID, o.Timestamp.UTC(), o.SourceIP, o.DeviceID, o.DeviceLabel,
			o.Domain, o.Category, o.MatchedRule, o.Protocol, o.Port,
			o.RxBytes, o.TxBytes, o.SignalType, o.Router, now,
		)
		if err != nil {
			return nil, fmt.Errorf("insert observation %s: %w", o.ID, err)
		}
	}

	// Migrate routers
	routerStmt, err := db.Prepare(`
		INSERT OR REPLACE INTO routers (
			id, name, vendor, host, protocol, port, username, password_env_var,
			poll_interval_sec, location, enabled, last_checked_at, last_check_ok,
			last_check_note, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return nil, fmt.Errorf("prepare router stmt: %w", err)
	}
	defer routerStmt.Close()

	for _, r := range snap.Routers {
		if r.ID == "" {
			continue
		}
		var lastCheckedAt *time.Time
		if !r.LastCheckedAt.IsZero() {
			utc := r.LastCheckedAt.UTC()
			lastCheckedAt = &utc
		}
		_, err := routerStmt.Exec(
			r.ID, r.Name, r.Vendor, r.Host, r.Protocol, r.Port, r.Username,
			r.PasswordEnvVar, r.PollIntervalSec, r.Location, r.Enabled,
			lastCheckedAt, r.LastCheckOK, r.LastCheckNote, now, now,
		)
		if err != nil {
			return nil, fmt.Errorf("insert router %s: %w", r.ID, err)
		}
	}

	// Migrate superuser
	if snap.Superuser != nil && snap.Superuser.PasswordHash != "" {
		suStmt, err := db.Prepare(`
			INSERT OR REPLACE INTO superusers (username, email, password_hash, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)
		`)
		if err != nil {
			return nil, fmt.Errorf("prepare superuser stmt: %w", err)
		}
		defer suStmt.Close()

		_, err = suStmt.Exec(
			snap.Superuser.Username, snap.Superuser.Email, snap.Superuser.PasswordHash,
			snap.Superuser.CreatedAt.UTC(), snap.Superuser.UpdatedAt.UTC(),
		)
		if err != nil {
			return nil, fmt.Errorf("insert superuser: %w", err)
		}
	}

	// Migrate env monitoring
	if snap.EnvMonitoring != nil {
		envStmt, err := db.Prepare(`
			INSERT OR REPLACE INTO env_monitoring (
				id, enabled, auto_enabled_at, include_host_interfaces, include_runtime_metrics,
				include_collector_health, include_storage_health, updated_at
			) VALUES (1, ?, ?, ?, ?, ?, ?, ?)
		`)
		if err != nil {
			return nil, fmt.Errorf("prepare env_monitoring stmt: %w", err)
		}
		defer envStmt.Close()

		autoEnabledAt := snap.EnvMonitoring.AutoEnabledAt
		if autoEnabledAt.IsZero() {
			autoEnabledAt = now
		}
		_, err = envStmt.Exec(
			snap.EnvMonitoring.Enabled, autoEnabledAt.UTC(),
			snap.EnvMonitoring.IncludeHostInterfaces, snap.EnvMonitoring.IncludeRuntimeMetrics,
			snap.EnvMonitoring.IncludeCollectorHealth, snap.EnvMonitoring.IncludeStorageHealth, now,
		)
		if err != nil {
			return nil, fmt.Errorf("insert env_monitoring: %w", err)
		}
	}

	// Migrate setup state
	if snap.Setup != nil {
		setupStmt, err := db.Prepare(`
			INSERT OR REPLACE INTO setup_state (
				id, completed, completed_at, legacy_detected, env_monitoring_auto_enabled, updated_at
			) VALUES (1, ?, ?, ?, ?, ?)
		`)
		if err != nil {
			return nil, fmt.Errorf("prepare setup_state stmt: %w", err)
		}
		defer setupStmt.Close()

		var completedAt *time.Time
		if !snap.Setup.CompletedAt.IsZero() {
			utc := snap.Setup.CompletedAt.UTC()
			completedAt = &utc
		}
		_, err = setupStmt.Exec(
			snap.Setup.Completed, completedAt, snap.Setup.LegacyDetected,
			snap.Setup.EnvMonitoringAutoEnabled, now,
		)
		if err != nil {
			return nil, fmt.Errorf("insert setup_state: %w", err)
		}
	} else if len(snap.Devices) > 0 || len(snap.Observations) > 0 {
		// Backward compatibility: legacy data without setup = legacy detected
		setupStmt, err := db.Prepare(`
			INSERT OR REPLACE INTO setup_state (
				id, completed, legacy_detected, env_monitoring_auto_enabled, updated_at
			) VALUES (1, 0, 1, 1, ?)
		`)
		if err != nil {
			return nil, fmt.Errorf("prepare setup_state stmt: %w", err)
		}
		defer setupStmt.Close()

		_, err = setupStmt.Exec(now)
		if err != nil {
			return nil, fmt.Errorf("insert setup_state (legacy): %w", err)
		}
	}

	// Get applied version for receipt
	version, err := sqlite.GetAppliedVersion(db)
	if err != nil {
		return nil, fmt.Errorf("get applied version: %w", err)
	}

	// Create migration receipt
	receipt := &sqlite.MigrationReceipt{
		Timestamp:   now,
		FromVersion: 0,
		ToVersion:   version,
		Checksum:    fmt.Sprintf("%x", len(snap.Devices)+len(snap.Observations)), // simple checksum
		DBPath:      dbPath,
	}

	// Write receipt file
	receiptPath := filepath.Join(filepath.Dir(dbPath), fmt.Sprintf("migration-%s-v%d.json", now.Format("20060102-150405"), version))
	if err := sqlite.WriteReceipt(receiptPath, *receipt); err != nil {
		return nil, fmt.Errorf("write receipt: %w", err)
	}

	return receipt, nil
}
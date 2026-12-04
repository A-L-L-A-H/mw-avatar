package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/avatar-workshop/radar/internal/auth"
	"github.com/avatar-workshop/radar/internal/crypto"
	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/router"
	"github.com/avatar-workshop/radar/internal/storage/sqlite"
	"github.com/google/uuid"
)

// SQLiteStore holds RADAR devices, observations, onboarding state, superuser hash,
// router profiles, users (RBAC), and environment monitoring configuration with SQLite persistence.
type SQLiteStore struct {
	mu             sync.RWMutex
	db             *sql.DB
	dbPath         string
	seededDemo     bool
	setup          model.SetupState
	superuser      *model.SuperuserRecord // legacy, for backward compat
	bootstrapMode  string                 // "installed" when the single-superadmin index is enforced, else the skip reason
	users          map[string]*model.User
	routers        map[string]model.RouterProfile
	envMonitoring  model.EnvMonitorConfig
	devices        map[string]model.Device
	observations   []model.Observation
	lastPersistErr error
	encryptionKey  string // for router password encryption
}

// NewSQLiteStore creates a new SQLiteStore. Opens the database with WAL mode, applies migrations,
// and loads existing data. If the database is empty and seedDemo is true, seeds demo data.
func NewSQLiteStore(dbPath string, seedDemo bool) (*SQLiteStore, error) {
	dbPath = strings.TrimSpace(dbPath)
	if dbPath == "" {
		return nil, errors.New("database path cannot be empty")
	}

	encryptionKey, _, err := resolveEncryptionKey(dbPath)
	if err != nil {
		return nil, fmt.Errorf("resolve encryption key: %w", err)
	}

	now := time.Now().UTC()
	s := &SQLiteStore{
		dbPath:        dbPath,
		routers:       make(map[string]model.RouterProfile),
		users:         make(map[string]*model.User),
		envMonitoring: DefaultEnvMonitorConfig(now),
		devices:       make(map[string]model.Device),
		observations:  make([]model.Observation, 0, 128),
		encryptionKey: encryptionKey,
	}

	// Open database with WAL mode
	db, err := sqlite.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	s.db = db

	// Apply migrations
	if err := sqlite.ApplyMigrations(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply migrations: %w", err)
	}

	// Install the SQL-layer guarantee that at most one superadmin can exist. This backs the
	// in-store bootstrap check so concurrent bootstrappers (same process or separate processes)
	// cannot both create a first administrator. Tolerant by design: legacy databases that
	// already contain duplicates still open, with a recorded reason.
	bootstrapMode, err := sqlite.EnsureSingleSuperAdminIndex(db)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("ensure single-superadmin index: %w", err)
	}
	s.bootstrapMode = bootstrapMode
	if bootstrapMode != "installed" {
		fmt.Fprintf(os.Stderr, "radar: single-superadmin index %s\n", bootstrapMode)
	}

	// Load data from database
	if err := s.loadFromDB(); err != nil {
		db.Close()
		return nil, fmt.Errorf("load from database: %w", err)
	}

	// Databases written by earlier builds used a hard-coded key. Re-encrypt any such
	// credentials with the per-installation key now that it has been resolved.
	s.migrateLegacyRouterCredentialsLocked()

	// Seed demo data if empty
	if len(s.devices) == 0 && len(s.observations) == 0 && seedDemo {
		devices, observations := DefaultSeed(now)
		for _, d := range devices {
			if err := s.insertDeviceLocked(&d); err != nil {
				db.Close()
				return nil, fmt.Errorf("seed device: %w", err)
			}
			s.devices[d.ID] = d
		}
		for _, obs := range observations {
			if err := s.insertObservationLocked(&obs); err != nil {
				db.Close()
				return nil, fmt.Errorf("seed observation: %w", err)
			}
			s.observations = append([]model.Observation{obs}, s.observations...)
		}
		s.seededDemo = true
	}

	return s, nil
}

// migrateLegacyRouterCredentialsLocked re-encrypts router passwords that were written with the
// retired hard-coded key. Callers hold the store lock (or run during construction).
func (s *SQLiteStore) migrateLegacyRouterCredentialsLocked() {
	for id, r := range s.routers {
		if r.EncryptedPassword == "" {
			continue
		}
		if _, err := crypto.Decrypt(s.encryptionKey, r.EncryptedPassword); err == nil {
			continue
		}
		plain, legacyErr := crypto.Decrypt(legacyEncryptionKey, r.EncryptedPassword)
		if legacyErr != nil {
			// Leave the value untouched; the operator must re-enter the router password.
			fmt.Fprintf(os.Stderr, "radar: router %s credential cannot be decrypted with the current key; re-enter its password\n", id)
			continue
		}
		encrypted, err := crypto.Encrypt(s.encryptionKey, plain)
		if err != nil {
			fmt.Fprintf(os.Stderr, "radar: re-encrypt router %s credential: %v\n", id, err)
			continue
		}
		r.EncryptedPassword = encrypted
		if err := s.upsertRouterLocked(&r); err != nil {
			fmt.Fprintf(os.Stderr, "radar: persist re-encrypted router %s credential: %v\n", id, err)
			continue
		}
		s.routers[id] = r
		fmt.Fprintf(os.Stderr, "radar: re-encrypted router %s credential with the current key\n", id)
	}
}

// DataFile returns the configured database file path.
func (s *SQLiteStore) DataFile() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.dbPath
}

// Ping verifies that the database connection is alive. A nil database is treated as
// unavailable so the readiness probe fails closed.
func (s *SQLiteStore) Ping() error {
	s.mu.RLock()
	db := s.db
	s.mu.RUnlock()
	if db == nil {
		return errors.New("database connection is not initialized")
	}
	return db.Ping()
}

// IsSeededDemo reports whether current observations include demo workshop seed data.
func (s *SQLiteStore) IsSeededDemo() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.seededDemo
}

// LastPersistError returns the most recent disk write error, if any.
func (s *SQLiteStore) LastPersistError() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastPersistErr
}

// SetupStatus returns current onboarding state and whether a superuser is configured.
func (s *SQLiteStore) SetupStatus() (state model.SetupState, hasSuperuser bool, superuserName string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// Check if any user exists (prefer users table over legacy superuser)
	if len(s.users) > 0 {
		// Find first superadmin or admin user
		for _, u := range s.users {
			if u.Role == model.RoleSuperAdmin || u.Role == model.RoleAdmin {
				return s.setup, true, u.Username
			}
		}
		// Fallback to first user
		for _, u := range s.users {
			return s.setup, true, u.Username
		}
	}
	// Fallback to legacy superuser
	if s.superuser != nil && s.superuser.PasswordHash != "" {
		return s.setup, true, s.superuser.Username
	}
	return s.setup, false, ""
}

// CompleteSetup atomically registers the initial superuser via CreateUser (which does atomic bootstrap check),
// optionally saves an initial router profile, automatically enables real environment monitoring, and locks setup.
func (s *SQLiteStore) CompleteSetup(
	username string,
	email string,
	password string,
	initialRouter *model.RouterProfile,
) error {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(email)
	if len(username) < 3 || len(username) > 64 {
		return errors.New("superuser username must be between 3 and 64 characters")
	}

	var validatedRouter *model.RouterProfile
	if initialRouter != nil && strings.TrimSpace(initialRouter.Host) != "" {
		v, err := router.ValidateProfile(*initialRouter)
		if err != nil {
			return fmt.Errorf("invalid initial router configuration: %w", err)
		}
		v.Enabled = true
		validatedRouter = &v
	}

	// Use CreateUser for atomic superadmin bootstrap check
	_, err := s.CreateUser(username, email, password, model.RoleSuperAdmin)
	if err != nil {
		return err
	}

	// Now persist setup state and router (user already created)
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	s.setup.Completed = true
	s.setup.CompletedAt = now
	s.setup.EnvMonitoringAutoEnabled = true
	s.envMonitoring = DefaultEnvMonitorConfig(now)

	// Persist setup state
	if err := s.upsertSetupStateLocked(); err != nil {
		return fmt.Errorf("persist setup state: %w", err)
	}

	// Persist env monitoring config
	if err := s.upsertEnvMonitoringLocked(); err != nil {
		return fmt.Errorf("persist env monitoring: %w", err)
	}

	if validatedRouter != nil {
		if err := s.upsertRouterLocked(validatedRouter); err != nil {
			return fmt.Errorf("persist router: %w", err)
		}
		s.routers[validatedRouter.ID] = *validatedRouter
	}

	return nil
}

// ResetSuperuserPassword is a local CLI operator recovery path that updates the superuser
// password hash without deleting observed devices or router profiles.
func (s *SQLiteStore) ResetSuperuserPassword(username, newPassword string) error {
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	if s.superuser == nil {
		if strings.TrimSpace(username) == "" {
			username = "admin"
		}
		s.superuser = &model.SuperuserRecord{
			Username:     strings.TrimSpace(username),
			PasswordHash: hash,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		s.setup.Completed = true
		s.setup.CompletedAt = now
	} else {
		if strings.TrimSpace(username) != "" {
			s.superuser.Username = strings.TrimSpace(username)
		}
		s.superuser.PasswordHash = hash
		s.superuser.UpdatedAt = now
	}

	if err := s.upsertSuperuserLocked(s.superuser); err != nil {
		return fmt.Errorf("persist superuser: %w", err)
	}
	if err := s.upsertSetupStateLocked(); err != nil {
		return fmt.Errorf("persist setup state: %w", err)
	}

	return nil
}

// VerifySuperuser checks credentials against the stored PBKDF2-HMAC-SHA256 hash.
func (s *SQLiteStore) VerifySuperuser(username, password string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.superuser == nil || s.superuser.PasswordHash == "" {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(username), s.superuser.Username) {
		return false
	}
	return auth.VerifyPassword(password, s.superuser.PasswordHash)
}

// ListRouters returns a sorted copy of all configured router profiles.
func (s *SQLiteStore) ListRouters() []model.RouterProfile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]model.RouterProfile, 0, len(s.routers))
	for _, r := range s.routers {
		// Never expose stored credential ciphertext through list responses.
		r.EncryptedPassword = ""
		list = append(list, r)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})
	return list
}

// UpsertRouter validates and persists a router profile.
func (s *SQLiteStore) UpsertRouter(profile model.RouterProfile) (model.RouterProfile, error) {
	validated, err := router.ValidateProfile(profile)
	if err != nil {
		return model.RouterProfile{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	// RuntimePassword is an input-only field: encrypt it at the boundary and never keep the
	// plaintext in memory or in the profile returned to callers.
	if plain := strings.TrimSpace(validated.RuntimePassword); plain != "" {
		encrypted, err := crypto.Encrypt(s.encryptionKey, []byte(plain))
		if err != nil {
			return model.RouterProfile{}, fmt.Errorf("encrypt router password: %w", err)
		}
		validated.EncryptedPassword = encrypted
	}
	validated.RuntimePassword = ""

	if exists, err := s.siteExistsLocked(validated.SiteID); err != nil {
		return model.RouterProfile{}, fmt.Errorf("validate router site: %w", err)
	} else if !exists {
		return model.RouterProfile{}, errors.New("router site does not exist")
	}
	validated.Tags = normalizeTags(validated.Tags)

	if existing, ok := s.routers[validated.ID]; ok {
		validated.LastCheckedAt = existing.LastCheckedAt
		validated.LastCheckOK = existing.LastCheckOK
		validated.LastCheckNote = existing.LastCheckNote
		if validated.EncryptedPassword == "" {
			// Editing other router fields must not silently erase the stored credential.
			validated.EncryptedPassword = existing.EncryptedPassword
		}
	}
	if err := s.upsertRouterLocked(&validated); err != nil {
		return model.RouterProfile{}, err
	}
	s.routers[validated.ID] = validated
	saved := validated
	saved.EncryptedPassword = ""
	return saved, nil
}

// UpdateRouterHealth records the latest real connectivity check result for a router.
func (s *SQLiteStore) UpdateRouterHealth(routerID string, ok bool, note string, checkedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, exists := s.routers[routerID]
	if !exists {
		return errors.New("router profile not found")
	}
	r.LastCheckOK = ok
	r.LastCheckNote = strings.TrimSpace(note)
	r.LastCheckedAt = checkedAt.UTC()
	s.routers[routerID] = r
	return s.upsertRouterLocked(&r)
}

// DeleteRouter removes a configured router profile by ID.
func (s *SQLiteStore) DeleteRouter(routerID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.routers[routerID]; !ok {
		return false, nil
	}
	if err := s.deleteRouterLocked(routerID); err != nil {
		return false, err
	}
	delete(s.routers, routerID)
	return true, nil
}

// EnvMonitorConfig returns the current environment monitoring configuration.
func (s *SQLiteStore) EnvMonitorConfig() model.EnvMonitorConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.envMonitoring
}

// SaveEnvMonitorConfig updates environment monitoring toggles and persists them.
func (s *SQLiteStore) SaveEnvMonitorConfig(cfg model.EnvMonitorConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.envMonitoring = cfg
	return s.upsertEnvMonitoringLocked()
}

// Snapshot returns copies of all devices and observations.
func (s *SQLiteStore) Snapshot() ([]model.Device, []model.Observation) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	devices := make([]model.Device, 0, len(s.devices))
	for _, d := range s.devices {
		devices = append(devices, d)
	}
	sort.Slice(devices, func(i, j int) bool {
		return devices[i].IP < devices[j].IP
	})

	obs := make([]model.Observation, len(s.observations))
	copy(obs, s.observations)
	return devices, obs
}

// UpsertDevices inserts or merges device records and returns how many were newly created.
func (s *SQLiteStore) UpsertDevices(incoming []model.Device) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	created := 0
	for _, d := range incoming {
		if d.ID == "" {
			continue
		}
		existing, ok := s.devices[d.ID]
		if !ok {
			s.devices[d.ID] = d
			if err := s.insertDeviceLocked(&d); err != nil {
				s.lastPersistErr = err
				continue
			}
			created++
			continue
		}
		if d.MAC != "" {
			existing.MAC = d.MAC
		}
		if d.Hostname != "" {
			existing.Hostname = d.Hostname
		}
		if existing.Label == "" || existing.Label == existing.IP {
			existing.Label = d.Label
		}
		if d.LastSeen.After(existing.LastSeen) {
			existing.LastSeen = d.LastSeen
		}
		if d.RouterSource != "" {
			existing.RouterSource = d.RouterSource
		}
		s.devices[d.ID] = existing
		if err := s.updateDeviceLocked(&existing); err != nil {
			s.lastPersistErr = err
		}
	}

	if len(incoming) > 0 {
		s.seededDemo = false
	}
	return created
}

// AddObservations records parsed network signals and ensures each source IP has a device entry.
func (s *SQLiteStore) AddObservations(incoming []model.Observation) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	newDevices := 0
	for i := range incoming {
		obs := incoming[i]
		dev, exists := s.devices[obs.DeviceID]
		if !exists {
			dev = model.Device{
				ID:           obs.DeviceID,
				IP:           obs.SourceIP,
				MAC:          "OBSERVED-L3",
				Hostname:     obs.SourceIP,
				Label:        "Host " + obs.SourceIP,
				Owner:        "Unassigned",
				Group:        "LAN",
				Interface:    "bridge-local",
				LastSeen:     obs.Timestamp,
				RouterSource: obs.Router,
			}
			s.devices[dev.ID] = dev
			if err := s.insertDeviceLocked(&dev); err != nil {
				s.lastPersistErr = err
			}
			newDevices++
		} else if obs.Timestamp.After(dev.LastSeen) {
			dev.LastSeen = obs.Timestamp
			s.devices[dev.ID] = dev
			if err := s.updateDeviceLocked(&dev); err != nil {
				s.lastPersistErr = err
			}
		}
		obs.DeviceLabel = dev.Label
		s.observations = append([]model.Observation{obs}, s.observations...)
		if err := s.insertObservationLocked(&obs); err != nil {
			s.lastPersistErr = err
		}
	}

	if len(incoming) > 0 {
		s.seededDemo = false
	}
	if len(s.observations) > maxStoredObservations {
		s.observations = s.observations[:maxStoredObservations]
	}
	return newDevices
}

// UpdateDeviceMapping updates user-defined identity metadata for an existing device.
func (s *SQLiteStore) UpdateDeviceMapping(id, label, owner, group string) (model.Device, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dev, ok := s.devices[id]
	if !ok {
		return model.Device{}, false
	}
	if strings.TrimSpace(label) != "" {
		dev.Label = strings.TrimSpace(label)
	}
	if strings.TrimSpace(owner) != "" {
		dev.Owner = strings.TrimSpace(owner)
	}
	if strings.TrimSpace(group) != "" {
		dev.Group = strings.TrimSpace(group)
	}
	s.devices[id] = dev

	for i := range s.observations {
		if s.observations[i].DeviceID == id {
			s.observations[i].DeviceLabel = dev.Label
		}
	}

	if err := s.updateDeviceLocked(&dev); err != nil {
		s.lastPersistErr = err
	}
	return dev, true
}

// Close closes the database connection.
func (s *SQLiteStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		err := s.db.Close()
		s.db = nil
		return err
	}
	return nil
}

// Internal database operations (must be called with lock held)

func (s *SQLiteStore) loadFromDB() error {
	// Load setup state
	var setupCompleted, legacyDetected, envMonitoringAutoEnabled bool
	var completedAt sql.NullTime
	err := s.db.QueryRow(`
		SELECT completed, completed_at, legacy_detected, env_monitoring_auto_enabled
		FROM setup_state WHERE id = 1
	`).Scan(&setupCompleted, &completedAt, &legacyDetected, &envMonitoringAutoEnabled)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("load setup_state: %w", err)
	}
	s.setup = model.SetupState{
		Completed:                setupCompleted,
		CompletedAt:              completedAt.Time,
		LegacyDetected:           legacyDetected,
		EnvMonitoringAutoEnabled: envMonitoringAutoEnabled,
	}

	// Load superuser
	var suUsername, suEmail, suPasswordHash string
	var suCreatedAt, suUpdatedAt time.Time
	err = s.db.QueryRow(`
		SELECT username, email, password_hash, created_at, updated_at
		FROM superusers
	`).Scan(&suUsername, &suEmail, &suPasswordHash, &suCreatedAt, &suUpdatedAt)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("load superuser: %w", err)
	}
	if err == nil && suPasswordHash != "" {
		s.superuser = &model.SuperuserRecord{
			Username:     suUsername,
			Email:        suEmail,
			PasswordHash: suPasswordHash,
			CreatedAt:    suCreatedAt,
			UpdatedAt:    suUpdatedAt,
		}
	}

	// Load routers
	rows, err := s.db.Query(`
		SELECT id, name, vendor, host, protocol, port, username, password_env_var,
		       encrypted_password, poll_interval_sec, location, enabled,
		       last_checked_at, last_check_ok, last_check_note,
		       netflow_port, netflow_allowed_cidrs, netflow_retention_days,
		       syslog_port, syslog_allowed_cidrs, syslog_retention_days,
		       site_id, tags
		FROM routers
	`)
	if err != nil {
		return fmt.Errorf("load routers: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var r model.RouterProfile
		var encryptedPassword sql.NullString
		var lastCheckedAt sql.NullTime
		var lastCheckOK sql.NullBool
		var lastCheckNote sql.NullString
		var netflowAllowedCIDRs sql.NullString
		var syslogAllowedCIDRs sql.NullString
		var tags sql.NullString
		if err := rows.Scan(
			&r.ID, &r.Name, &r.Vendor, &r.Host, &r.Protocol, &r.Port,
			&r.Username, &r.PasswordEnvVar, &encryptedPassword, &r.PollIntervalSec, &r.Location,
			&r.Enabled, &lastCheckedAt, &lastCheckOK, &lastCheckNote,
			&r.NetFlowPort, &netflowAllowedCIDRs, &r.NetFlowRetentionDays,
			&r.SyslogPort, &syslogAllowedCIDRs, &r.SyslogRetentionDays,
			&r.SiteID, &tags,
		); err != nil {
			return fmt.Errorf("scan router: %w", err)
		}
		if encryptedPassword.Valid {
			r.EncryptedPassword = encryptedPassword.String
		}
		if lastCheckedAt.Valid {
			r.LastCheckedAt = lastCheckedAt.Time
		}
		if lastCheckOK.Valid {
			r.LastCheckOK = lastCheckOK.Bool
		}
		if lastCheckNote.Valid {
			r.LastCheckNote = lastCheckNote.String
		}
		if netflowAllowedCIDRs.Valid && strings.TrimSpace(netflowAllowedCIDRs.String) != "" {
			r.NetFlowAllowedCIDRs = strings.Split(netflowAllowedCIDRs.String, ",")
		}
		if syslogAllowedCIDRs.Valid && strings.TrimSpace(syslogAllowedCIDRs.String) != "" {
			r.SyslogAllowedCIDRs = strings.Split(syslogAllowedCIDRs.String, ",")
		}
		if tags.Valid && strings.TrimSpace(tags.String) != "" {
			r.Tags = strings.Split(tags.String, ",")
		}
		s.routers[r.ID] = r
	}

	// Load env monitoring config
	var emEnabled bool
	var emAutoEnabledAt sql.NullTime
	var emIncludeHostInterfaces, emIncludeRuntimeMetrics, emIncludeCollectorHealth, emIncludeStorageHealth bool
	err = s.db.QueryRow(`
		SELECT enabled, auto_enabled_at, include_host_interfaces, include_runtime_metrics,
		       include_collector_health, include_storage_health
		FROM env_monitoring WHERE id = 1
	`).Scan(&emEnabled, &emAutoEnabledAt, &emIncludeHostInterfaces, &emIncludeRuntimeMetrics,
		&emIncludeCollectorHealth, &emIncludeStorageHealth)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("load env_monitoring: %w", err)
	}
	if err == nil {
		s.envMonitoring = model.EnvMonitorConfig{
			Enabled:                emEnabled,
			AutoEnabledAt:          emAutoEnabledAt.Time,
			IncludeHostInterfaces:  emIncludeHostInterfaces,
			IncludeRuntimeMetrics:  emIncludeRuntimeMetrics,
			IncludeCollectorHealth: emIncludeCollectorHealth,
			IncludeStorageHealth:   emIncludeStorageHealth,
		}
	}

	// Load users
	rows, err = s.db.Query(`
		SELECT id, username, email, password_hash, role, network_identity_id, created_at, updated_at
		FROM users
	`)
	if err != nil {
		return fmt.Errorf("load users: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var u model.User
		var networkIdentityID sql.NullString
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &networkIdentityID, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return fmt.Errorf("scan user: %w", err)
		}
		if networkIdentityID.Valid {
			u.NetworkIdentityID = networkIdentityID.String
		}
		s.users[u.ID] = &u
	}

	// Load devices
	rows, err = s.db.Query(`
		SELECT id, ip, mac, hostname, label, owner, group_name, interface_name,
		       rx_bytes, tx_bytes, query_count, top_category, last_seen, router_source
		FROM devices
	`)
	if err != nil {
		return fmt.Errorf("load devices: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var d model.Device
		if err := rows.Scan(
			&d.ID, &d.IP, &d.MAC, &d.Hostname, &d.Label, &d.Owner, &d.Group,
			&d.Interface, &d.RxBytes, &d.TxBytes, &d.QueryCount, &d.TopCategory,
			&d.LastSeen, &d.RouterSource,
		); err != nil {
			return fmt.Errorf("scan device: %w", err)
		}
		s.devices[d.ID] = d
	}

	// Load observations (limit to maxStoredObservations, most recent first)
	rows, err = s.db.Query(`
		SELECT id, timestamp, source_ip, device_id, device_label, domain, category,
		       matched_rule, protocol, port, rx_bytes, tx_bytes, signal_type, router
		FROM observations
		ORDER BY timestamp DESC
		LIMIT ?
	`, maxStoredObservations)
	if err != nil {
		return fmt.Errorf("load observations: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var o model.Observation
		if err := rows.Scan(
			&o.ID, &o.Timestamp, &o.SourceIP, &o.DeviceID, &o.DeviceLabel,
			&o.Domain, &o.Category, &o.MatchedRule, &o.Protocol, &o.Port,
			&o.RxBytes, &o.TxBytes, &o.SignalType, &o.Router,
		); err != nil {
			return fmt.Errorf("scan observation: %w", err)
		}
		s.observations = append(s.observations, o)
	}

	// The observations are loaded in descending order (newest first), which is what we want
	return nil
}

// reloadObservationsLocked refreshes the in-memory observations cache from the database.
// Called after retention purges to keep the cache consistent with the persisted state.
// Must be called with s.mu held.
func (s *SQLiteStore) reloadObservationsLocked() error {
	s.observations = s.observations[:0]

	rows, err := s.db.Query(`
		SELECT id, timestamp, source_ip, device_id, device_label, domain, category,
		       matched_rule, protocol, port, rx_bytes, tx_bytes, signal_type, router
		FROM observations
		ORDER BY timestamp DESC
		LIMIT ?
	`, maxStoredObservations)
	if err != nil {
		return fmt.Errorf("reload observations: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var o model.Observation
		if err := rows.Scan(
			&o.ID, &o.Timestamp, &o.SourceIP, &o.DeviceID, &o.DeviceLabel,
			&o.Domain, &o.Category, &o.MatchedRule, &o.Protocol, &o.Port,
			&o.RxBytes, &o.TxBytes, &o.SignalType, &o.Router,
		); err != nil {
			return fmt.Errorf("scan observation: %w", err)
		}
		s.observations = append(s.observations, o)
	}
	return nil
}

func (s *SQLiteStore) upsertSuperuserLocked(su *model.SuperuserRecord) error {
	_, err := s.db.Exec(`
		INSERT INTO superusers (username, email, password_hash, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(username) DO UPDATE SET
			email = excluded.email,
			password_hash = excluded.password_hash,
			updated_at = excluded.updated_at
	`, su.Username, su.Email, su.PasswordHash, su.CreatedAt, su.UpdatedAt)
	return err
}

func (s *SQLiteStore) upsertSetupStateLocked() error {
	_, err := s.db.Exec(`
		INSERT INTO setup_state (id, completed, completed_at, legacy_detected, env_monitoring_auto_enabled, updated_at)
		VALUES (1, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			completed = excluded.completed,
			completed_at = excluded.completed_at,
			legacy_detected = excluded.legacy_detected,
			env_monitoring_auto_enabled = excluded.env_monitoring_auto_enabled,
			updated_at = excluded.updated_at
	`, s.setup.Completed, s.setup.CompletedAt, s.setup.LegacyDetected, s.setup.EnvMonitoringAutoEnabled, time.Now().UTC())
	return err
}

func (s *SQLiteStore) upsertEnvMonitoringLocked() error {
	_, err := s.db.Exec(`
		INSERT INTO env_monitoring (id, enabled, auto_enabled_at, include_host_interfaces,
			include_runtime_metrics, include_collector_health, include_storage_health, updated_at)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			enabled = excluded.enabled,
			auto_enabled_at = excluded.auto_enabled_at,
			include_host_interfaces = excluded.include_host_interfaces,
			include_runtime_metrics = excluded.include_runtime_metrics,
			include_collector_health = excluded.include_collector_health,
			include_storage_health = excluded.include_storage_health,
			updated_at = excluded.updated_at
	`, s.envMonitoring.Enabled, s.envMonitoring.AutoEnabledAt, s.envMonitoring.IncludeHostInterfaces,
		s.envMonitoring.IncludeRuntimeMetrics, s.envMonitoring.IncludeCollectorHealth,
		s.envMonitoring.IncludeStorageHealth, time.Now().UTC())
	return err
}

func (s *SQLiteStore) upsertRouterLocked(r *model.RouterProfile) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
		INSERT INTO routers (id, name, vendor, host, protocol, port, username, password_env_var,
			encrypted_password, poll_interval_sec, location, enabled,
			last_checked_at, last_check_ok, last_check_note,
			netflow_port, netflow_allowed_cidrs, netflow_retention_days,
			syslog_port, syslog_allowed_cidrs, syslog_retention_days, site_id, tags,
			created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			vendor = excluded.vendor,
			host = excluded.host,
			protocol = excluded.protocol,
			port = excluded.port,
			username = excluded.username,
			password_env_var = excluded.password_env_var,
			encrypted_password = excluded.encrypted_password,
			poll_interval_sec = excluded.poll_interval_sec,
			location = excluded.location,
			enabled = excluded.enabled,
			last_checked_at = excluded.last_checked_at,
			last_check_ok = excluded.last_check_ok,
			last_check_note = excluded.last_check_note,
			netflow_port = excluded.netflow_port,
			netflow_allowed_cidrs = excluded.netflow_allowed_cidrs,
			netflow_retention_days = excluded.netflow_retention_days,
			syslog_port = excluded.syslog_port,
			syslog_allowed_cidrs = excluded.syslog_allowed_cidrs,
			syslog_retention_days = excluded.syslog_retention_days,
			site_id = excluded.site_id,
			tags = excluded.tags,
			updated_at = excluded.updated_at
	`, r.ID, r.Name, r.Vendor, r.Host, r.Protocol, r.Port, r.Username, r.PasswordEnvVar,
		nullIfEmpty(r.EncryptedPassword), r.PollIntervalSec, r.Location, r.Enabled,
		r.LastCheckedAt, r.LastCheckOK, r.LastCheckNote,
		r.NetFlowPort, strings.Join(r.NetFlowAllowedCIDRs, ","), r.NetFlowRetentionDays,
		r.SyslogPort, strings.Join(r.SyslogAllowedCIDRs, ","), r.SyslogRetentionDays,
		r.SiteID, strings.Join(normalizeTags(r.Tags), ","), now, now)
	return err
}

func nullIfEmpty(v string) any {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return v
}

func (s *SQLiteStore) deleteRouterLocked(routerID string) error {
	_, err := s.db.Exec(`DELETE FROM routers WHERE id = ?`, routerID)
	return err
}

func (s *SQLiteStore) insertDeviceLocked(d *model.Device) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
		INSERT INTO devices (id, ip, mac, hostname, label, owner, group_name, interface_name,
			rx_bytes, tx_bytes, query_count, top_category, last_seen, router_source, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, d.ID, d.IP, d.MAC, d.Hostname, d.Label, d.Owner, d.Group, d.Interface,
		d.RxBytes, d.TxBytes, d.QueryCount, d.TopCategory, d.LastSeen, d.RouterSource,
		now, now)
	return err
}

func (s *SQLiteStore) updateDeviceLocked(d *model.Device) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
		UPDATE devices SET
			ip = ?, mac = ?, hostname = ?, label = ?, owner = ?, group_name = ?,
			interface_name = ?, rx_bytes = ?, tx_bytes = ?, query_count = ?, top_category = ?,
			last_seen = ?, router_source = ?, updated_at = ?
		WHERE id = ?
	`, d.IP, d.MAC, d.Hostname, d.Label, d.Owner, d.Group, d.Interface,
		d.RxBytes, d.TxBytes, d.QueryCount, d.TopCategory, d.LastSeen, d.RouterSource,
		now, d.ID)
	return err
}

func (s *SQLiteStore) insertObservationLocked(o *model.Observation) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
		INSERT INTO observations (id, timestamp, source_ip, device_id, device_label, domain, category,
			matched_rule, protocol, port, rx_bytes, tx_bytes, signal_type, router, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, o.ID, o.Timestamp, o.SourceIP, o.DeviceID, o.DeviceLabel, o.Domain, o.Category,
		o.MatchedRule, o.Protocol, o.Port, o.RxBytes, o.TxBytes, o.SignalType, o.Router, now)
	return err
}

// ExportSnapshot returns a JSON-serializable snapshot for migration/backup purposes.
func (s *SQLiteStore) ExportSnapshot() (model.StateSnapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	devices := make([]model.Device, 0, len(s.devices))
	for _, d := range s.devices {
		devices = append(devices, d)
	}

	routers := make([]model.RouterProfile, 0, len(s.routers))
	for _, r := range s.routers {
		// Exports leave the installation; never carry router credential ciphertext with them.
		// Restored profiles require the operator to re-enter the router password.
		r.EncryptedPassword = ""
		routers = append(routers, r)
	}

	setupCopy := s.setup
	envCopy := s.envMonitoring

	sites, err := querySites(s.db)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load sites: %w", err)
	}
	edgeSyncHistory, err := queryEdgeSyncHistory(s.db)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load edge sync history: %w", err)
	}

	return model.StateSnapshot{
		Version:         model.Version,
		SavedAt:         time.Now().UTC(),
		SeededDemo:      s.seededDemo,
		Setup:           &setupCopy,
		Superuser:       s.superuser,
		Routers:         routers,
		Sites:           sites,
		EdgeSyncHistory: edgeSyncHistory,
		EnvMonitoring:   &envCopy,
		Devices:         devices,
		Observations:    s.observations,
	}, nil
}

// ImportSnapshot imports a StateSnapshot (for migration from JSON).
func (s *SQLiteStore) ImportSnapshot(snap model.StateSnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Clear existing data
	if _, err := tx.Exec(`DELETE FROM observations`); err != nil {
		return fmt.Errorf("clear observations: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM devices`); err != nil {
		return fmt.Errorf("clear devices: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM routers`); err != nil {
		return fmt.Errorf("clear routers: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM sites`); err != nil {
		return fmt.Errorf("clear sites: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM edge_sync_history`); err != nil {
		return fmt.Errorf("clear edge sync history: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM superusers`); err != nil {
		return fmt.Errorf("clear superusers: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM env_monitoring`); err != nil {
		return fmt.Errorf("clear env_monitoring: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM setup_state`); err != nil {
		return fmt.Errorf("clear setup_state: %w", err)
	}

	now := time.Now().UTC()

	// Import devices
	for _, d := range snap.Devices {
		if _, err := tx.Exec(`
			INSERT INTO devices (id, ip, mac, hostname, label, owner, group_name, interface_name,
				rx_bytes, tx_bytes, query_count, top_category, last_seen, router_source, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, d.ID, d.IP, d.MAC, d.Hostname, d.Label, d.Owner, d.Group, d.Interface,
			d.RxBytes, d.TxBytes, d.QueryCount, d.TopCategory, d.LastSeen, d.RouterSource,
			now, now); err != nil {
			return fmt.Errorf("import device %s: %w", d.ID, err)
		}
		s.devices[d.ID] = d
	}

	// Import observations
	for _, o := range snap.Observations {
		if _, err := tx.Exec(`
			INSERT INTO observations (id, timestamp, source_ip, device_id, device_label, domain, category,
				matched_rule, protocol, port, rx_bytes, tx_bytes, signal_type, router, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, o.ID, o.Timestamp, o.SourceIP, o.DeviceID, o.DeviceLabel, o.Domain, o.Category,
			o.MatchedRule, o.Protocol, o.Port, o.RxBytes, o.TxBytes, o.SignalType, o.Router, now); err != nil {
			return fmt.Errorf("import observation %s: %w", o.ID, err)
		}
		s.observations = append(s.observations, o)
	}

	// Import sites before routers so site assignments can be restored.
	for _, site := range snap.Sites {
		if strings.TrimSpace(site.ID) == "" || strings.TrimSpace(site.Name) == "" {
			return errors.New("import site: id and name are required")
		}
		if _, err := tx.Exec(`INSERT INTO sites (id, name, description, location, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			site.ID, site.Name, site.Description, site.Location, site.CreatedAt, site.UpdatedAt); err != nil {
			return fmt.Errorf("import site %s: %w", site.ID, err)
		}
	}

	// Import routers
	for _, r := range snap.Routers {
		if _, err := tx.Exec(`
			INSERT INTO routers (id, name, vendor, host, protocol, port, username, password_env_var,
				encrypted_password, poll_interval_sec, location, enabled, last_checked_at, last_check_ok, last_check_note,
				netflow_port, netflow_allowed_cidrs, netflow_retention_days,
				syslog_port, syslog_allowed_cidrs, syslog_retention_days, site_id, tags,
				source_health, last_poll_error, consecutive_failures, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, r.ID, r.Name, r.Vendor, r.Host, r.Protocol, r.Port, r.Username, r.PasswordEnvVar,
			r.EncryptedPassword, r.PollIntervalSec, r.Location, r.Enabled, r.LastCheckedAt, r.LastCheckOK, r.LastCheckNote,
			r.NetFlowPort, strings.Join(r.NetFlowAllowedCIDRs, ","), r.NetFlowRetentionDays,
			r.SyslogPort, strings.Join(r.SyslogAllowedCIDRs, ","), r.SyslogRetentionDays,
			r.SiteID, strings.Join(normalizeTags(r.Tags), ","),
			"unknown", "", 0, now, now); err != nil {
			return fmt.Errorf("import router %s: %w", r.ID, err)
		}
		s.routers[r.ID] = r
	}

	// Import edge sync history after sites and routers, preserving replay protection across restores.
	for _, record := range snap.EdgeSyncHistory {
		if strings.TrimSpace(record.BatchID) == "" {
			return errors.New("import edge sync history: batch id is required")
		}
		if _, err := tx.Exec(`INSERT INTO edge_sync_history (batch_id, site_id, router_id, received_at, observation_count, device_count) VALUES (?, ?, ?, ?, ?, ?)`,
			record.BatchID, record.SiteID, record.RouterID, record.ReceivedAt, record.ObservationCount, record.DeviceCount); err != nil {
			return fmt.Errorf("import edge sync history %s: %w", record.BatchID, err)
		}
	}

	// Import superuser
	if snap.Superuser != nil && snap.Superuser.PasswordHash != "" {
		if _, err := tx.Exec(`
			INSERT INTO superusers (username, email, password_hash, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)
		`, snap.Superuser.Username, snap.Superuser.Email, snap.Superuser.PasswordHash,
			snap.Superuser.CreatedAt, snap.Superuser.UpdatedAt); err != nil {
			return fmt.Errorf("import superuser: %w", err)
		}
		s.superuser = snap.Superuser
	}

	// Import env monitoring
	if snap.EnvMonitoring != nil {
		if _, err := tx.Exec(`
			INSERT INTO env_monitoring (id, enabled, auto_enabled_at, include_host_interfaces,
				include_runtime_metrics, include_collector_health, include_storage_health, updated_at)
			VALUES (1, ?, ?, ?, ?, ?, ?, ?)
		`, snap.EnvMonitoring.Enabled, snap.EnvMonitoring.AutoEnabledAt, snap.EnvMonitoring.IncludeHostInterfaces,
			snap.EnvMonitoring.IncludeRuntimeMetrics, snap.EnvMonitoring.IncludeCollectorHealth,
			snap.EnvMonitoring.IncludeStorageHealth, time.Now().UTC()); err != nil {
			return fmt.Errorf("import env_monitoring: %w", err)
		}
		s.envMonitoring = *snap.EnvMonitoring
	} else {
		now := time.Now().UTC()
		s.envMonitoring = DefaultEnvMonitorConfig(now)
		if _, err := tx.Exec(`
			INSERT INTO env_monitoring (id, enabled, auto_enabled_at, include_host_interfaces,
				include_runtime_metrics, include_collector_health, include_storage_health, updated_at)
			VALUES (1, ?, ?, ?, ?, ?, ?, ?)
		`, s.envMonitoring.Enabled, s.envMonitoring.AutoEnabledAt, s.envMonitoring.IncludeHostInterfaces,
			s.envMonitoring.IncludeRuntimeMetrics, s.envMonitoring.IncludeCollectorHealth,
			s.envMonitoring.IncludeStorageHealth, now); err != nil {
			return fmt.Errorf("import default env_monitoring: %w", err)
		}
	}

	// Import setup state
	if snap.Setup != nil {
		if _, err := tx.Exec(`
			INSERT INTO setup_state (id, completed, completed_at, legacy_detected, env_monitoring_auto_enabled, updated_at)
			VALUES (1, ?, ?, ?, ?, ?)
		`, snap.Setup.Completed, snap.Setup.CompletedAt, snap.Setup.LegacyDetected,
			snap.Setup.EnvMonitoringAutoEnabled, time.Now().UTC()); err != nil {
			return fmt.Errorf("import setup_state: %w", err)
		}
		s.setup = *snap.Setup
	} else if len(snap.Devices) > 0 || len(snap.Observations) > 0 {
		s.setup = model.SetupState{
			Completed:                false,
			LegacyDetected:           true,
			EnvMonitoringAutoEnabled: true,
		}
		if _, err := tx.Exec(`
			INSERT INTO setup_state (id, completed, completed_at, legacy_detected, env_monitoring_auto_enabled, updated_at)
			VALUES (1, ?, ?, ?, ?, ?)
		`, s.setup.Completed, s.setup.CompletedAt, s.setup.LegacyDetected,
			s.setup.EnvMonitoringAutoEnabled, time.Now().UTC()); err != nil {
			return fmt.Errorf("import legacy setup_state: %w", err)
		}
	}

	s.seededDemo = snap.SeededDemo

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit import: %w", err)
	}

	return nil
}

// MigrateFromJSON migrates data from a JSON state file to SQLite.
func (s *SQLiteStore) MigrateFromJSON(jsonPath string) error {
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil // No file to migrate
		}
		return fmt.Errorf("read JSON file: %w", err)
	}

	var snap model.StateSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return fmt.Errorf("unmarshal JSON: %w", err)
	}

	return s.ImportSnapshot(snap)
}

// ============================================================
// RBAC User Management Methods
// ============================================================

// CreateUser creates a new user. If role is superadmin, it only succeeds
// when no users exist in the database (atomic bootstrap check).
func (s *SQLiteStore) CreateUser(username, email, password string, role model.Role) (*model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Hash password using Argon2id
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()
	userID := uuid.NewString()

	// Check if superadmin bootstrap is needed
	if role == model.RoleSuperAdmin {
		var count int
		err := s.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
		if err != nil {
			return nil, fmt.Errorf("check existing users: %w", err)
		}
		if count > 0 {
			// Truthful conflict signal: the HTTP layer maps this to 409, so the losing
			// side of a concurrent bootstrap gets "already set up" rather than a generic 400.
			return nil, ErrSetupAlreadyCompleted
		}
	}

	// Check username uniqueness
	var existingID string
	err = s.db.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&existingID)
	if err != sql.ErrNoRows {
		if err != nil {
			return nil, fmt.Errorf("check username: %w", err)
		}
		return nil, fmt.Errorf("username already exists")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		INSERT INTO users (id, username, email, password_hash, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, userID, username, email, passwordHash, string(role), now, now)
	if err != nil {
		// The partial unique index on superadmin is the cross-process backstop: if another
		// writer won the race after our COUNT check, the database rejects this insert here.
		// Report it as the same conflict so the caller sees one consistent answer.
		if role == model.RoleSuperAdmin && strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrSetupAlreadyCompleted
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit user: %w", err)
	}

	user := &model.User{
		ID:           userID,
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.users[userID] = user

	// Write audit log
	auditEntry := &model.AuditLogEntry{
		ID:            uuid.NewString(),
		Timestamp:     now,
		ActorUsername: username,
		Action:        "create_user",
		TargetType:    "user",
		TargetID:      userID,
		Details:       fmt.Sprintf("Created user with role %s", role),
	}
	if err := s.writeAuditLogLocked(auditEntry); err != nil {
		// Non-fatal, just log
		fmt.Fprintf(os.Stderr, "audit log write failed: %v\n", err)
	}

	return user, nil
}

func (s *SQLiteStore) GetUserByUsername(username string) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var u model.User
	var networkIdentityID sql.NullString
	err := s.db.QueryRow(`
		SELECT id, username, email, password_hash, role, network_identity_id, created_at, updated_at
		FROM users WHERE username = ?
	`, username).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &networkIdentityID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	if networkIdentityID.Valid {
		u.NetworkIdentityID = networkIdentityID.String
	}
	return &u, nil
}

func (s *SQLiteStore) GetUserByID(id string) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var u model.User
	var networkIdentityID sql.NullString
	err := s.db.QueryRow(`
		SELECT id, username, email, password_hash, role, network_identity_id, created_at, updated_at
		FROM users WHERE id = ?
	`, id).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &networkIdentityID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	if networkIdentityID.Valid {
		u.NetworkIdentityID = networkIdentityID.String
	}
	return &u, nil
}

func (s *SQLiteStore) ListUsers() ([]*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(`
		SELECT id, username, email, password_hash, role, network_identity_id, created_at, updated_at
		FROM users ORDER BY created_at
	`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		var u model.User
		var networkIdentityID sql.NullString
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &networkIdentityID, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		if networkIdentityID.Valid {
			u.NetworkIdentityID = networkIdentityID.String
		}
		users = append(users, &u)
	}
	return users, nil
}

func (s *SQLiteStore) UpdateUser(user *model.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	user.UpdatedAt = now

	_, err := s.db.Exec(`
		UPDATE users SET
			username = ?, email = ?, password_hash = ?, role = ?, network_identity_id = ?, updated_at = ?
		WHERE id = ?
	`, user.Username, user.Email, user.PasswordHash, user.Role, user.NetworkIdentityID, now, user.ID)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}

	s.users[user.ID] = user

	// Write audit log
	auditEntry := &model.AuditLogEntry{
		ID:            uuid.NewString(),
		Timestamp:     now,
		ActorUsername: user.Username,
		Action:        "update_user",
		TargetType:    "user",
		TargetID:      user.ID,
		Details:       "Updated user",
	}
	if err := s.writeAuditLogLocked(auditEntry); err != nil {
		fmt.Fprintf(os.Stderr, "audit log write failed: %v\n", err)
	}

	return nil
}

func (s *SQLiteStore) DeleteUser(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Get username for audit log before deletion
	var username string
	err := s.db.QueryRow("SELECT username FROM users WHERE id = ?", id).Scan(&username)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("user not found")
		}
		return fmt.Errorf("get user for delete: %w", err)
	}

	_, err = s.db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	delete(s.users, id)

	// Write audit log
	auditEntry := &model.AuditLogEntry{
		ID:            uuid.NewString(),
		Timestamp:     time.Now().UTC(),
		ActorUsername: username,
		Action:        "delete_user",
		TargetType:    "user",
		TargetID:      id,
		Details:       "Deleted user",
	}
	if err := s.writeAuditLogLocked(auditEntry); err != nil {
		fmt.Fprintf(os.Stderr, "audit log write failed: %v\n", err)
	}

	return nil
}

func (s *SQLiteStore) VerifyUserPassword(username, password string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var passwordHash string
	err := s.db.QueryRow("SELECT password_hash FROM users WHERE username = ?", username).Scan(&passwordHash)
	if err != nil {
		return false
	}
	return auth.VerifyPassword(password, passwordHash)
}

func (s *SQLiteStore) LinkUserToNetworkIdentity(userID, networkIdentityID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	_, err := s.db.Exec(
		"UPDATE users SET network_identity_id = ?, updated_at = ? WHERE id = ?",
		networkIdentityID, now, userID,
	)
	if err != nil {
		return fmt.Errorf("link user to network identity: %w", err)
	}

	if u, ok := s.users[userID]; ok {
		u.NetworkIdentityID = networkIdentityID
		u.UpdatedAt = now
	}

	// Write audit log
	var username string
	s.db.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)
	auditEntry := &model.AuditLogEntry{
		ID:            uuid.NewString(),
		Timestamp:     now,
		ActorUsername: username,
		Action:        "link_network_identity",
		TargetType:    "user",
		TargetID:      userID,
		Details:       fmt.Sprintf("Linked to network identity %s", networkIdentityID),
	}
	if err := s.writeAuditLogLocked(auditEntry); err != nil {
		fmt.Fprintf(os.Stderr, "audit log write failed: %v\n", err)
	}

	return nil
}

// ============================================================
// Router Credential Encryption
// ============================================================

func (s *SQLiteStore) GetRouterWithCredentials(routerID string) (*model.RouterProfile, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var r model.RouterProfile
	var lastCheckedAt sql.NullTime
	var lastCheckOK sql.NullBool
	var lastCheckNote sql.NullString
	var encryptedPassword sql.NullString
	var netflowAllowedCIDRs sql.NullString
	var syslogAllowedCIDRs sql.NullString
	var tags sql.NullString

	err := s.db.QueryRow(`
		SELECT id, name, vendor, host, protocol, port, username, password_env_var,
		       encrypted_password, poll_interval_sec, location, enabled,
		       last_checked_at, last_check_ok, last_check_note,
		       netflow_port, netflow_allowed_cidrs, netflow_retention_days,
		       syslog_port, syslog_allowed_cidrs, syslog_retention_days,
		       site_id, tags
		FROM routers WHERE id = ?
	`, routerID).Scan(
		&r.ID, &r.Name, &r.Vendor, &r.Host, &r.Protocol, &r.Port,
		&r.Username, &r.PasswordEnvVar, &encryptedPassword,
		&r.PollIntervalSec, &r.Location, &r.Enabled,
		&lastCheckedAt, &lastCheckOK, &lastCheckNote,
		&r.NetFlowPort, &netflowAllowedCIDRs, &r.NetFlowRetentionDays,
		&r.SyslogPort, &syslogAllowedCIDRs, &r.SyslogRetentionDays,
		&r.SiteID, &tags,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get router with credentials: %w", err)
	}

	if lastCheckedAt.Valid {
		r.LastCheckedAt = lastCheckedAt.Time
	}
	if lastCheckOK.Valid {
		r.LastCheckOK = lastCheckOK.Bool
	}
	if lastCheckNote.Valid {
		r.LastCheckNote = lastCheckNote.String
	}
	if netflowAllowedCIDRs.Valid && strings.TrimSpace(netflowAllowedCIDRs.String) != "" {
		r.NetFlowAllowedCIDRs = strings.Split(netflowAllowedCIDRs.String, ",")
	}
	if syslogAllowedCIDRs.Valid && strings.TrimSpace(syslogAllowedCIDRs.String) != "" {
		r.SyslogAllowedCIDRs = strings.Split(syslogAllowedCIDRs.String, ",")
	}
	if tags.Valid && strings.TrimSpace(tags.String) != "" {
		r.Tags = strings.Split(tags.String, ",")
	}

	// Decrypt password if encryption key is available and password exists.
	// The value is stored only in RuntimePassword (json:"-") for internal collector use.
	if encryptedPassword.Valid && encryptedPassword.String != "" && s.encryptionKey != "" {
		plaintext, err := crypto.Decrypt(s.encryptionKey, encryptedPassword.String)
		if err != nil {
			return nil, fmt.Errorf("decrypt router password: %w", err)
		}
		r.RuntimePassword = string(plaintext)
	} else if encryptedPassword.Valid && encryptedPassword.String != "" {
		return nil, fmt.Errorf("encrypted router password exists but no encryption key is configured")
	}

	return &r, nil
}

// ============================================================
// Audit Log
// ============================================================

func (s *SQLiteStore) WriteAuditLog(entry *model.AuditLogEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeAuditLogLocked(entry)
}

func (s *SQLiteStore) writeAuditLogLocked(entry *model.AuditLogEntry) error {
	if entry.ID == "" {
		entry.ID = uuid.NewString()
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	_, err := s.db.Exec(`
		INSERT INTO audit_log (id, timestamp, actor_username, action, target_type, target_id, details, ip_address, user_agent)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, entry.ID, entry.Timestamp, entry.ActorUsername, entry.Action,
		entry.TargetType, entry.TargetID, entry.Details, entry.IPAddress, entry.UserAgent)
	return err
}

func (s *SQLiteStore) GetAuditLog(limit, offset int) ([]*model.AuditLogEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := s.db.Query(`
		SELECT id, timestamp, actor_username, action, target_type, target_id, details, ip_address, user_agent
		FROM audit_log
		ORDER BY timestamp DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get audit log: %w", err)
	}
	defer rows.Close()

	var entries []*model.AuditLogEntry
	for rows.Next() {
		var e model.AuditLogEntry
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.ActorUsername, &e.Action,
			&e.TargetType, &e.TargetID, &e.Details, &e.IPAddress, &e.UserAgent); err != nil {
			return nil, fmt.Errorf("scan audit log: %w", err)
		}
		entries = append(entries, &e)
	}
	return entries, nil
}

// ============================================================
// Network Identity & Device Session Management (AV-019)
// ============================================================

// UpsertNetworkIdentity creates or updates a network identity.
func (s *SQLiteStore) UpsertNetworkIdentity(ni *model.NetworkIdentity) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	_, err := s.db.Exec(`
		INSERT INTO network_identities (id, mac_address, ip_address, hostname, username, source_type, router_id,
			first_seen, last_seen, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			mac_address = excluded.mac_address,
			ip_address = excluded.ip_address,
			hostname = excluded.hostname,
			username = excluded.username,
			source_type = excluded.source_type,
			router_id = excluded.router_id,
			last_seen = excluded.last_seen,
			is_active = excluded.is_active,
			updated_at = excluded.updated_at
	`, ni.ID, ni.MACAddress, ni.IPAddress, ni.Hostname, ni.Username, ni.SourceType, ni.RouterID,
		ni.FirstSeen, ni.LastSeen, ni.IsActive, ni.CreatedAt, now)
	return err
}

// GetNetworkIdentityByMAC retrieves a network identity by MAC address and router.
func (s *SQLiteStore) GetNetworkIdentityByMAC(routerID, macAddress string) (*model.NetworkIdentity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var ni model.NetworkIdentity
	err := s.db.QueryRow(`
		SELECT id, mac_address, ip_address, hostname, username, source_type, router_id,
			first_seen, last_seen, is_active, created_at, updated_at
		FROM network_identities WHERE router_id = ? AND mac_address = ?
	`, routerID, macAddress).Scan(
		&ni.ID, &ni.MACAddress, &ni.IPAddress, &ni.Hostname, &ni.Username, &ni.SourceType, &ni.RouterID,
		&ni.FirstSeen, &ni.LastSeen, &ni.IsActive, &ni.CreatedAt, &ni.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get network identity by MAC: %w", err)
	}
	return &ni, nil
}

// ListNetworkIdentities returns all network identities for a router.
func (s *SQLiteStore) ListNetworkIdentities(routerID string) ([]*model.NetworkIdentity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(`
		SELECT id, mac_address, ip_address, hostname, username, source_type, router_id,
			first_seen, last_seen, is_active, created_at, updated_at
		FROM network_identities WHERE router_id = ? ORDER BY last_seen DESC
	`, routerID)
	if err != nil {
		return nil, fmt.Errorf("list network identities: %w", err)
	}
	defer rows.Close()

	var identities []*model.NetworkIdentity
	for rows.Next() {
		var ni model.NetworkIdentity
		if err := rows.Scan(&ni.ID, &ni.MACAddress, &ni.IPAddress, &ni.Hostname, &ni.Username,
			&ni.SourceType, &ni.RouterID, &ni.FirstSeen, &ni.LastSeen, &ni.IsActive, &ni.CreatedAt, &ni.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan network identity: %w", err)
		}
		identities = append(identities, &ni)
	}
	return identities, nil
}

// UpsertDeviceSession creates or updates a device session.
func (s *SQLiteStore) UpsertDeviceSession(ds *model.DeviceSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	var endedAt interface{}
	if ds.EndedAt != nil {
		endedAt = *ds.EndedAt
	}
	_, err := s.db.Exec(`
		INSERT INTO device_sessions (id, network_identity_id, session_type, session_id, username, caller_id,
			ip_address, encoding, rx_bytes, tx_bytes, rx_packets, tx_packets, uptime_seconds,
			idle_time_seconds, started_at, ended_at, is_active, discovered_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			network_identity_id = excluded.network_identity_id,
			session_type = excluded.session_type,
			session_id = excluded.session_id,
			username = excluded.username,
			caller_id = excluded.caller_id,
			ip_address = excluded.ip_address,
			encoding = excluded.encoding,
			rx_bytes = excluded.rx_bytes,
			tx_bytes = excluded.tx_bytes,
			rx_packets = excluded.rx_packets,
			tx_packets = excluded.tx_packets,
			uptime_seconds = excluded.uptime_seconds,
			idle_time_seconds = excluded.idle_time_seconds,
			started_at = excluded.started_at,
			ended_at = excluded.ended_at,
			is_active = excluded.is_active,
			discovered_at = excluded.discovered_at
	`, ds.ID, ds.NetworkIdentityID, ds.SessionType, ds.SessionID, ds.Username, ds.CallerID,
		ds.IPAddress, ds.Encoding, ds.RxBytes, ds.TxBytes, ds.RxPackets, ds.TxPackets,
		ds.UptimeSeconds, ds.IdleTimeSeconds, ds.StartedAt, endedAt, ds.IsActive, ds.DiscoveredAt, now)
	return err
}

// GetActiveDeviceSessions returns active sessions for a network identity.
func (s *SQLiteStore) GetActiveDeviceSessions(networkIdentityID string) ([]*model.DeviceSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(`
		SELECT id, network_identity_id, session_type, session_id, username, caller_id,
			ip_address, encoding, rx_bytes, tx_bytes, rx_packets, tx_packets, uptime_seconds,
			idle_time_seconds, started_at, ended_at, is_active, discovered_at, created_at
		FROM device_sessions WHERE network_identity_id = ? AND is_active = 1 ORDER BY started_at DESC
	`, networkIdentityID)
	if err != nil {
		return nil, fmt.Errorf("get active device sessions: %w", err)
	}
	defer rows.Close()

	var sessions []*model.DeviceSession
	for rows.Next() {
		var ds model.DeviceSession
		var endedAt sql.NullTime
		if err := rows.Scan(&ds.ID, &ds.NetworkIdentityID, &ds.SessionType, &ds.SessionID,
			&ds.Username, &ds.CallerID, &ds.IPAddress, &ds.Encoding, &ds.RxBytes, &ds.TxBytes,
			&ds.RxPackets, &ds.TxPackets, &ds.UptimeSeconds, &ds.IdleTimeSeconds, &ds.StartedAt,
			&endedAt, &ds.IsActive, &ds.DiscoveredAt, &ds.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan device session: %w", err)
		}
		if endedAt.Valid {
			ds.EndedAt = &endedAt.Time
		}
		sessions = append(sessions, &ds)
	}
	return sessions, nil
}

// ListDeviceSessions returns all device sessions with optional filtering.
func (s *SQLiteStore) ListDeviceSessions(routerID, sessionType string, activeOnly bool, limit int) ([]*model.DeviceSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	query := `
		SELECT ds.id, ds.network_identity_id, ds.session_type, ds.session_id, ds.username, ds.caller_id,
			ds.ip_address, ds.encoding, ds.rx_bytes, ds.tx_bytes, ds.rx_packets, ds.tx_packets,
			ds.uptime_seconds, ds.idle_time_seconds, ds.started_at, ds.ended_at, ds.is_active,
			ds.discovered_at, ds.created_at
		FROM device_sessions ds
		LEFT JOIN network_identities ni ON ds.network_identity_id = ni.id
		WHERE 1=1
	`
	args := []any{}
	if routerID != "" {
		query += " AND ni.router_id = ?"
		args = append(args, routerID)
	}
	if sessionType != "" {
		query += " AND ds.session_type = ?"
		args = append(args, sessionType)
	}
	if activeOnly {
		query += " AND ds.is_active = 1"
	}
	query += " ORDER BY ds.started_at DESC"
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list device sessions: %w", err)
	}
	defer rows.Close()

	var sessions []*model.DeviceSession
	for rows.Next() {
		var ds model.DeviceSession
		var endedAt sql.NullTime
		if err := rows.Scan(&ds.ID, &ds.NetworkIdentityID, &ds.SessionType, &ds.SessionID,
			&ds.Username, &ds.CallerID, &ds.IPAddress, &ds.Encoding, &ds.RxBytes, &ds.TxBytes,
			&ds.RxPackets, &ds.TxPackets, &ds.UptimeSeconds, &ds.IdleTimeSeconds, &ds.StartedAt,
			&endedAt, &ds.IsActive, &ds.DiscoveredAt, &ds.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan device session: %w", err)
		}
		if endedAt.Valid {
			ds.EndedAt = &endedAt.Time
		}
		sessions = append(sessions, &ds)
	}
	return sessions, nil
}

// EndDeviceSession marks a session as ended.
func (s *SQLiteStore) EndDeviceSession(sessionID string, endedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`
		UPDATE device_sessions SET is_active = 0, ended_at = ? WHERE id = ?
	`, endedAt, sessionID)
	return err
}

// ============================================================
// Traffic Aggregation (AV-020)
// ============================================================

// UpsertTrafficBucket creates or updates a traffic aggregation bucket.
func (s *SQLiteStore) UpsertTrafficBucket(tb *model.TrafficBucket) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	_, err := s.db.Exec(`
		INSERT INTO traffic_buckets (id, router_id, bucket_type, bucket_start, bucket_end,
			rx_bytes, tx_bytes, total_bytes, packet_count, unique_devices, unique_sessions, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(router_id, bucket_type, bucket_start) DO UPDATE SET
			bucket_end = excluded.bucket_end,
			rx_bytes = excluded.rx_bytes,
			tx_bytes = excluded.tx_bytes,
			total_bytes = excluded.total_bytes,
			packet_count = excluded.packet_count,
			unique_devices = excluded.unique_devices,
			unique_sessions = excluded.unique_sessions,
			updated_at = excluded.updated_at
	`, tb.ID, tb.RouterID, tb.BucketType, tb.BucketStart, tb.BucketEnd,
		tb.RxBytes, tb.TxBytes, tb.TotalBytes, tb.PacketCount, tb.UniqueDevices, tb.UniqueSessions, tb.CreatedAt, now)
	return err
}

// GetTrafficBuckets returns traffic buckets for a router.
func (s *SQLiteStore) GetTrafficBuckets(routerID, bucketType string, limit int) ([]*model.TrafficBucket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	query := `
		SELECT id, router_id, bucket_type, bucket_start, bucket_end,
			rx_bytes, tx_bytes, total_bytes, packet_count, unique_devices, unique_sessions, created_at, updated_at
		FROM traffic_buckets WHERE router_id = ?
	`
	args := []any{routerID}
	if bucketType != "" {
		query += " AND bucket_type = ?"
		args = append(args, bucketType)
	}
	query += " ORDER BY bucket_start DESC"
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get traffic buckets: %w", err)
	}
	defer rows.Close()

	var buckets []*model.TrafficBucket
	for rows.Next() {
		var tb model.TrafficBucket
		if err := rows.Scan(&tb.ID, &tb.RouterID, &tb.BucketType, &tb.BucketStart, &tb.BucketEnd,
			&tb.RxBytes, &tb.TxBytes, &tb.TotalBytes, &tb.PacketCount, &tb.UniqueDevices, &tb.UniqueSessions,
			&tb.CreatedAt, &tb.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan traffic bucket: %w", err)
		}
		buckets = append(buckets, &tb)
	}
	return buckets, nil
}

// ============================================================
// Backup/Restore (AV-022)
// ============================================================

// CreateBackupMetadata records a backup operation.
func (s *SQLiteStore) CreateBackupMetadata(bm *model.BackupMetadata) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`
		INSERT INTO backup_metadata (id, filename, size_bytes, sha256, device_count, observation_count,
			router_count, user_count, created_at, description)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, bm.ID, bm.Filename, bm.SizeBytes, bm.SHA256, bm.DeviceCount, bm.ObservationCount,
		bm.RouterCount, bm.UserCount, bm.CreatedAt, bm.Description)
	return err
}

// ListBackupMetadata returns all backup records.
func (s *SQLiteStore) ListBackupMetadata(limit int) ([]*model.BackupMetadata, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	query := `
		SELECT id, filename, size_bytes, sha256, device_count, observation_count,
			router_count, user_count, created_at, description
		FROM backup_metadata ORDER BY created_at DESC
	`
	args := []any{}
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list backup metadata: %w", err)
	}
	defer rows.Close()

	var backups []*model.BackupMetadata
	for rows.Next() {
		var bm model.BackupMetadata
		if err := rows.Scan(&bm.ID, &bm.Filename, &bm.SizeBytes, &bm.SHA256, &bm.DeviceCount,
			&bm.ObservationCount, &bm.RouterCount, &bm.UserCount, &bm.CreatedAt, &bm.Description); err != nil {
			return nil, fmt.Errorf("scan backup metadata: %w", err)
		}
		backups = append(backups, &bm)
	}
	return backups, nil
}

// BackupTo performs a consistent online backup of the database to the given file path
// using SQLite's VACUUM INTO (atomic, WAL-safe). Returns error on failure.
func (s *SQLiteStore) BackupTo(destPath string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.db == nil {
		return errors.New("database connection is not initialized")
	}

	// Ensure destination directory exists
	destDir := filepath.Dir(destPath)
	if destDir != "" && destDir != "." {
		if err := os.MkdirAll(destDir, 0o750); err != nil {
			return fmt.Errorf("create backup directory: %w", err)
		}
	}

	// Use VACUUM INTO for atomic, WAL-safe online backup
	_, err := s.db.Exec("VACUUM INTO ?", destPath)
	if err != nil {
		return fmt.Errorf("VACUUM INTO backup failed: %w", err)
	}

	// VACUUM INTO creates the file with the process umask (commonly 0644). The backup
	// contains user records and device identities, so tighten it to owner-only access.
	if err := os.Chmod(destPath, 0o600); err != nil {
		return fmt.Errorf("set backup file permissions: %w", err)
	}

	// Verify the backup is a real SQLite database that survived the copy. PRAGMA is run
	// through a separate connection to the backup file, not the live database.
	backupDB, err := sql.Open("sqlite", destPath)
	if err != nil {
		return fmt.Errorf("open backup for integrity check: %w", err)
	}
	defer backupDB.Close()

	var integrity string
	if err := backupDB.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
		return fmt.Errorf("integrity check on backup: %w", err)
	}
	if integrity != "ok" {
		return fmt.Errorf("backup integrity check failed: %s", integrity)
	}

	return nil
}

// ExportFullSnapshot exports all data for backup.
func (s *SQLiteStore) ExportFullSnapshot() (model.StateSnapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	devices := make([]model.Device, 0, len(s.devices))
	for _, d := range s.devices {
		devices = append(devices, d)
	}

	routers := make([]model.RouterProfile, 0, len(s.routers))
	for _, r := range s.routers {
		// Exports leave the installation; never carry router credential ciphertext with them.
		// Restored profiles require the operator to re-enter the router password.
		r.EncryptedPassword = ""
		routers = append(routers, r)
	}

	// Read the cached user map directly. Calling s.ListUsers() here would take the read lock
	// a second time while this function already holds it. Go's RWMutex documents recursive
	// read locking as unsafe: if a writer is queued between the two acquisitions, the second
	// RLock blocks and the writer can never be satisfied, which deadlocks the whole store.
	users := make([]*model.User, 0, len(s.users))
	for _, u := range s.users {
		users = append(users, u)
	}
	usersCopy := make([]*model.User, len(users))
	for i, u := range users {
		usersCopy[i] = u
	}

	setupCopy := s.setup
	envCopy := s.envMonitoring

	// Get observations (all, not limited)
	rows, err := s.db.Query(`
		SELECT id, timestamp, source_ip, device_id, device_label, domain, category,
		       matched_rule, protocol, port, rx_bytes, tx_bytes, signal_type, router, created_at
		FROM observations ORDER BY timestamp DESC
	`)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load all observations: %w", err)
	}
	defer rows.Close()

	var allObservations []model.Observation
	for rows.Next() {
		var o model.Observation
		if err := rows.Scan(&o.ID, &o.Timestamp, &o.SourceIP, &o.DeviceID, &o.DeviceLabel,
			&o.Domain, &o.Category, &o.MatchedRule, &o.Protocol, &o.Port, &o.RxBytes, &o.TxBytes,
			&o.SignalType, &o.Router, &o.CreatedAt); err != nil {
			return model.StateSnapshot{}, fmt.Errorf("scan observation: %w", err)
		}
		allObservations = append(allObservations, o)
	}

	// Get network identities
	niRows, err := s.db.Query(`
		SELECT id, mac_address, ip_address, hostname, username, source_type, router_id,
		       first_seen, last_seen, is_active, created_at, updated_at
		FROM network_identities
	`)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load network identities: %w", err)
	}
	defer niRows.Close()

	var networkIdentities []model.NetworkIdentity
	for niRows.Next() {
		var ni model.NetworkIdentity
		if err := niRows.Scan(&ni.ID, &ni.MACAddress, &ni.IPAddress, &ni.Hostname, &ni.Username,
			&ni.SourceType, &ni.RouterID, &ni.FirstSeen, &ni.LastSeen, &ni.IsActive, &ni.CreatedAt, &ni.UpdatedAt); err != nil {
			return model.StateSnapshot{}, fmt.Errorf("scan network identity: %w", err)
		}
		networkIdentities = append(networkIdentities, ni)
	}

	// Get device sessions
	dsRows, err := s.db.Query(`
		SELECT id, network_identity_id, session_type, session_id, username, caller_id,
		       ip_address, encoding, rx_bytes, tx_bytes, rx_packets, tx_packets, uptime_seconds,
		       idle_time_seconds, started_at, ended_at, is_active, discovered_at, created_at
		FROM device_sessions
	`)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load device sessions: %w", err)
	}
	defer dsRows.Close()

	var deviceSessions []model.DeviceSession
	for dsRows.Next() {
		var ds model.DeviceSession
		var endedAt sql.NullTime
		if err := dsRows.Scan(&ds.ID, &ds.NetworkIdentityID, &ds.SessionType, &ds.SessionID,
			&ds.Username, &ds.CallerID, &ds.IPAddress, &ds.Encoding, &ds.RxBytes, &ds.TxBytes,
			&ds.RxPackets, &ds.TxPackets, &ds.UptimeSeconds, &ds.IdleTimeSeconds, &ds.StartedAt,
			&endedAt, &ds.IsActive, &ds.DiscoveredAt, &ds.CreatedAt); err != nil {
			return model.StateSnapshot{}, fmt.Errorf("scan device session: %w", err)
		}
		if endedAt.Valid {
			ds.EndedAt = &endedAt.Time
		}
		deviceSessions = append(deviceSessions, ds)
	}

	// Get traffic buckets
	tbRows, err := s.db.Query(`
		SELECT id, router_id, bucket_type, bucket_start, bucket_end,
		       rx_bytes, tx_bytes, total_bytes, packet_count, unique_devices, unique_sessions, created_at, updated_at
		FROM traffic_buckets
	`)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load traffic buckets: %w", err)
	}
	defer tbRows.Close()

	var trafficBuckets []model.TrafficBucket
	for tbRows.Next() {
		var tb model.TrafficBucket
		if err := tbRows.Scan(&tb.ID, &tb.RouterID, &tb.BucketType, &tb.BucketStart, &tb.BucketEnd,
			&tb.RxBytes, &tb.TxBytes, &tb.TotalBytes, &tb.PacketCount, &tb.UniqueDevices, &tb.UniqueSessions,
			&tb.CreatedAt, &tb.UpdatedAt); err != nil {
			return model.StateSnapshot{}, fmt.Errorf("scan traffic bucket: %w", err)
		}
		trafficBuckets = append(trafficBuckets, tb)
	}

	// Get flow records
	frRows, err := s.db.Query(`
		SELECT id, router_id, exporter_id, template_id, flow_start, flow_end,
			src_ip, dst_ip, src_port, dst_port, protocol, tcp_flags,
			bytes_in, bytes_out, packets_in, packets_out,
			input_iface, output_iface, is_sampled, sampling_rate,
			observation_time, created_at
		FROM flow_records ORDER BY observation_time DESC
	`)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load flow records: %w", err)
	}
	defer frRows.Close()

	var flowRecords []model.FlowRecord
	for frRows.Next() {
		var fr model.FlowRecord
		if err := frRows.Scan(&fr.ID, &fr.RouterID, &fr.ExporterID, &fr.TemplateID,
			&fr.FlowStart, &fr.FlowEnd, &fr.SrcIP, &fr.DstIP,
			&fr.SrcPort, &fr.DstPort, &fr.Protocol, &fr.TCPFlags,
			&fr.BytesIn, &fr.BytesOut, &fr.PacketsIn, &fr.PacketsOut,
			&fr.InputIface, &fr.OutputIface, &fr.IsSampled, &fr.SamplingRate,
			&fr.ObservationTime, &fr.CreatedAt); err != nil {
			return model.StateSnapshot{}, fmt.Errorf("scan flow record: %w", err)
		}
		flowRecords = append(flowRecords, fr)
	}

	seRows, err := s.db.Query(`
		SELECT id, router_id, source_ip, facility, severity, timestamp, hostname,
		       app_name, message, received_at, created_at
		FROM syslog_events ORDER BY timestamp DESC
	`)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load syslog events: %w", err)
	}
	defer seRows.Close()
	var syslogEvents []model.SyslogEvent
	for seRows.Next() {
		var e model.SyslogEvent
		var hostname, appName sql.NullString
		if err := seRows.Scan(&e.ID, &e.RouterID, &e.SourceIP, &e.Facility, &e.Severity,
			&e.Timestamp, &hostname, &appName, &e.Message, &e.ReceivedAt, &e.CreatedAt); err != nil {
			return model.StateSnapshot{}, fmt.Errorf("scan syslog event: %w", err)
		}
		if hostname.Valid {
			e.Hostname = hostname.String
		}
		if appName.Valid {
			e.AppName = appName.String
		}
		syslogEvents = append(syslogEvents, e)
	}

	sites, err := querySites(s.db)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load sites: %w", err)
	}
	edgeSyncHistory, err := queryEdgeSyncHistory(s.db)
	if err != nil {
		return model.StateSnapshot{}, fmt.Errorf("load edge sync history: %w", err)
	}

	return model.StateSnapshot{
		Version:           model.Version,
		SavedAt:           time.Now().UTC(),
		SeededDemo:        s.seededDemo,
		Setup:             &setupCopy,
		Superuser:         s.superuser,
		Routers:           routers,
		Sites:             sites,
		EnvMonitoring:     &envCopy,
		Devices:           devices,
		Observations:      allObservations,
		Users:             usersCopy,
		NetworkIdentities: networkIdentities,
		DeviceSessions:    deviceSessions,
		TrafficBuckets:    trafficBuckets,
		FlowRecords:       flowRecords,
		SyslogEvents:      syslogEvents,
		EdgeSyncHistory:   edgeSyncHistory,
	}, nil
}

// ImportFullSnapshot imports a complete snapshot (for restore).
func (s *SQLiteStore) ImportFullSnapshot(snap model.StateSnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC()

	// Clear existing data
	tables := []string{"syslog_events", "flow_records", "traffic_buckets", "device_sessions", "network_identities", "observations", "devices", "edge_sync_history", "routers", "sites", "users", "superusers", "env_monitoring", "setup_state", "audit_log", "sessions"}
	for _, table := range tables {
		if _, err := tx.Exec(fmt.Sprintf("DELETE FROM %s", table)); err != nil {
			return fmt.Errorf("clear %s: %w", table, err)
		}
	}

	// Import devices
	for _, d := range snap.Devices {
		if _, err := tx.Exec(`
			INSERT INTO devices (id, ip, mac, hostname, label, owner, group_name, interface_name,
				rx_bytes, tx_bytes, query_count, top_category, last_seen, router_source, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, d.ID, d.IP, d.MAC, d.Hostname, d.Label, d.Owner, d.Group, d.Interface,
			d.RxBytes, d.TxBytes, d.QueryCount, d.TopCategory, d.LastSeen, d.RouterSource,
			now, now); err != nil {
			return fmt.Errorf("import device %s: %w", d.ID, err)
		}
		s.devices[d.ID] = d
	}

	// Import observations
	for _, o := range snap.Observations {
		if _, err := tx.Exec(`
			INSERT INTO observations (id, timestamp, source_ip, device_id, device_label, domain, category,
				matched_rule, protocol, port, rx_bytes, tx_bytes, signal_type, router, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, o.ID, o.Timestamp, o.SourceIP, o.DeviceID, o.DeviceLabel, o.Domain, o.Category,
			o.MatchedRule, o.Protocol, o.Port, o.RxBytes, o.TxBytes, o.SignalType, o.Router, now); err != nil {
			return fmt.Errorf("import observation %s: %w", o.ID, err)
		}
		s.observations = append(s.observations, o)
	}

	// Import sites before routers so site assignments can be restored.
	for _, site := range snap.Sites {
		if strings.TrimSpace(site.ID) == "" || strings.TrimSpace(site.Name) == "" {
			return errors.New("import site: id and name are required")
		}
		if _, err := tx.Exec(`INSERT INTO sites (id, name, description, location, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			site.ID, site.Name, site.Description, site.Location, site.CreatedAt, site.UpdatedAt); err != nil {
			return fmt.Errorf("import site %s: %w", site.ID, err)
		}
	}

	// Import routers
	for _, r := range snap.Routers {
		if _, err := tx.Exec(`
			INSERT INTO routers (id, name, vendor, host, protocol, port, username, password_env_var,
				encrypted_password, poll_interval_sec, location, enabled, last_checked_at, last_check_ok, last_check_note,
				netflow_port, netflow_allowed_cidrs, netflow_retention_days,
				syslog_port, syslog_allowed_cidrs, syslog_retention_days, site_id, tags,
				source_health, last_poll_error, consecutive_failures, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, r.ID, r.Name, r.Vendor, r.Host, r.Protocol, r.Port, r.Username, r.PasswordEnvVar,
			r.EncryptedPassword, r.PollIntervalSec, r.Location, r.Enabled, r.LastCheckedAt, r.LastCheckOK, r.LastCheckNote,
			r.NetFlowPort, strings.Join(r.NetFlowAllowedCIDRs, ","), r.NetFlowRetentionDays,
			r.SyslogPort, strings.Join(r.SyslogAllowedCIDRs, ","), r.SyslogRetentionDays,
			r.SiteID, strings.Join(normalizeTags(r.Tags), ","),
			"unknown", "", 0, now, now); err != nil {
			return fmt.Errorf("import router %s: %w", r.ID, err)
		}
		s.routers[r.ID] = r
	}

	// Import edge sync history after sites and routers, preserving replay protection across restores.
	for _, record := range snap.EdgeSyncHistory {
		if strings.TrimSpace(record.BatchID) == "" {
			return errors.New("import edge sync history: batch id is required")
		}
		if _, err := tx.Exec(`INSERT INTO edge_sync_history (batch_id, site_id, router_id, received_at, observation_count, device_count) VALUES (?, ?, ?, ?, ?, ?)`,
			record.BatchID, record.SiteID, record.RouterID, record.ReceivedAt, record.ObservationCount, record.DeviceCount); err != nil {
			return fmt.Errorf("import edge sync history %s: %w", record.BatchID, err)
		}
	}

	// Import users
	for _, u := range snap.Users {
		if _, err := tx.Exec(`
			INSERT INTO users (id, username, email, password_hash, role, network_identity_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, u.ID, u.Username, u.Email, u.PasswordHash, u.Role, u.NetworkIdentityID, u.CreatedAt, u.UpdatedAt); err != nil {
			return fmt.Errorf("import user %s: %w", u.ID, err)
		}
		s.users[u.ID] = u
	}

	// Import network identities
	for _, ni := range snap.NetworkIdentities {
		if _, err := tx.Exec(`
			INSERT INTO network_identities (id, mac_address, ip_address, hostname, username, source_type, router_id,
				first_seen, last_seen, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, ni.ID, ni.MACAddress, ni.IPAddress, ni.Hostname, ni.Username, ni.SourceType, ni.RouterID,
			ni.FirstSeen, ni.LastSeen, ni.IsActive, ni.CreatedAt, ni.UpdatedAt); err != nil {
			return fmt.Errorf("import network identity %s: %w", ni.ID, err)
		}
	}

	// Import device sessions
	for _, ds := range snap.DeviceSessions {
		var endedAt interface{}
		if ds.EndedAt != nil {
			endedAt = *ds.EndedAt
		}
		if _, err := tx.Exec(`
			INSERT INTO device_sessions (id, network_identity_id, session_type, session_id, username, caller_id,
				ip_address, encoding, rx_bytes, tx_bytes, rx_packets, tx_packets, uptime_seconds,
				idle_time_seconds, started_at, ended_at, is_active, discovered_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, ds.ID, ds.NetworkIdentityID, ds.SessionType, ds.SessionID, ds.Username, ds.CallerID,
			ds.IPAddress, ds.Encoding, ds.RxBytes, ds.TxBytes, ds.RxPackets, ds.TxPackets,
			ds.UptimeSeconds, ds.IdleTimeSeconds, ds.StartedAt, endedAt, ds.IsActive, ds.DiscoveredAt, ds.CreatedAt); err != nil {
			return fmt.Errorf("import device session %s: %w", ds.ID, err)
		}
	}

	// Import traffic buckets
	for _, tb := range snap.TrafficBuckets {
		if _, err := tx.Exec(`
			INSERT INTO traffic_buckets (id, router_id, bucket_type, bucket_start, bucket_end,
				rx_bytes, tx_bytes, total_bytes, packet_count, unique_devices, unique_sessions, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, tb.ID, tb.RouterID, tb.BucketType, tb.BucketStart, tb.BucketEnd,
			tb.RxBytes, tb.TxBytes, tb.TotalBytes, tb.PacketCount, tb.UniqueDevices, tb.UniqueSessions, tb.CreatedAt, tb.UpdatedAt); err != nil {
			return fmt.Errorf("import traffic bucket %s: %w", tb.ID, err)
		}
	}

	// Import flow records (AV-023)
	for _, fr := range snap.FlowRecords {
		if _, err := tx.Exec(`
			INSERT INTO flow_records (id, router_id, exporter_id, template_id, flow_start, flow_end,
				src_ip, dst_ip, src_port, dst_port, protocol, tcp_flags,
				bytes_in, bytes_out, packets_in, packets_out,
				input_iface, output_iface, is_sampled, sampling_rate,
				observation_time, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, fr.ID, fr.RouterID, fr.ExporterID, fr.TemplateID, fr.FlowStart, fr.FlowEnd,
			fr.SrcIP, fr.DstIP, fr.SrcPort, fr.DstPort, fr.Protocol, fr.TCPFlags,
			fr.BytesIn, fr.BytesOut, fr.PacketsIn, fr.PacketsOut,
			fr.InputIface, fr.OutputIface, fr.IsSampled, fr.SamplingRate,
			fr.ObservationTime, fr.CreatedAt); err != nil {
			return fmt.Errorf("import flow record %s: %w", fr.ID, err)
		}
	}

	// Import syslog events (AV-024)
	for _, e := range snap.SyslogEvents {
		if _, err := tx.Exec(`
			INSERT INTO syslog_events (id, router_id, source_ip, facility, severity, timestamp,
				hostname, app_name, message, received_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, e.ID, e.RouterID, e.SourceIP, e.Facility, e.Severity, e.Timestamp,
			nullIfEmpty(e.Hostname), nullIfEmpty(e.AppName), e.Message, e.ReceivedAt, e.CreatedAt); err != nil {
			return fmt.Errorf("import syslog event %s: %w", e.ID, err)
		}
	}

	// Import superuser
	if snap.Superuser != nil && snap.Superuser.PasswordHash != "" {
		if _, err := tx.Exec(`
			INSERT INTO superusers (username, email, password_hash, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)
		`, snap.Superuser.Username, snap.Superuser.Email, snap.Superuser.PasswordHash,
			snap.Superuser.CreatedAt, snap.Superuser.UpdatedAt); err != nil {
			return fmt.Errorf("import superuser: %w", err)
		}
		s.superuser = snap.Superuser
	}

	// Import env monitoring
	if snap.EnvMonitoring != nil {
		if _, err := tx.Exec(`
			INSERT INTO env_monitoring (id, enabled, auto_enabled_at, include_host_interfaces,
				include_runtime_metrics, include_collector_health, include_storage_health, updated_at)
			VALUES (1, ?, ?, ?, ?, ?, ?, ?)
		`, snap.EnvMonitoring.Enabled, snap.EnvMonitoring.AutoEnabledAt, snap.EnvMonitoring.IncludeHostInterfaces,
			snap.EnvMonitoring.IncludeRuntimeMetrics, snap.EnvMonitoring.IncludeCollectorHealth,
			snap.EnvMonitoring.IncludeStorageHealth, now); err != nil {
			return fmt.Errorf("import env_monitoring: %w", err)
		}
		s.envMonitoring = *snap.EnvMonitoring
	}

	// Import setup state
	if snap.Setup != nil {
		if _, err := tx.Exec(`
			INSERT INTO setup_state (id, completed, completed_at, legacy_detected, env_monitoring_auto_enabled, updated_at)
			VALUES (1, ?, ?, ?, ?, ?)
		`, snap.Setup.Completed, snap.Setup.CompletedAt, snap.Setup.LegacyDetected,
			snap.Setup.EnvMonitoringAutoEnabled, now); err != nil {
			return fmt.Errorf("import setup_state: %w", err)
		}
		s.setup = *snap.Setup
	} else if len(snap.Devices) > 0 || len(snap.Observations) > 0 {
		s.setup = model.SetupState{
			Completed:                false,
			LegacyDetected:           true,
			EnvMonitoringAutoEnabled: true,
		}
		if _, err := tx.Exec(`
			INSERT INTO setup_state (id, completed, completed_at, legacy_detected, env_monitoring_auto_enabled, updated_at)
			VALUES (1, ?, ?, ?, ?, ?)
		`, s.setup.Completed, s.setup.CompletedAt, s.setup.LegacyDetected,
			s.setup.EnvMonitoringAutoEnabled, now); err != nil {
			return fmt.Errorf("import legacy setup_state: %w", err)
		}
	}

	s.seededDemo = snap.SeededDemo

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit import: %w", err)
	}

	return nil
}

// ============================================================
// Router Health & Source Health (AV-020)
// ============================================================

// UpdateRouterSourceHealth updates the source health status for a router.
// IngestEdgeSyncBatch atomically claims and imports one batch, so replay protection
// and the telemetry writes either all commit or all roll back together.
func (s *SQLiteStore) IngestEdgeSyncBatch(batch model.EdgeSyncBatch) (alreadyProcessed bool, observationsIngested, devicesIngested int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return false, 0, 0, fmt.Errorf("begin edge sync transaction: %w", err)
	}
	defer tx.Rollback()
	result, err := tx.Exec(`
		INSERT INTO edge_sync_history (batch_id, site_id, router_id, received_at, observation_count, device_count)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(batch_id) DO NOTHING
	`, batch.BatchID, batch.SiteID, batch.RouterID, time.Now().UTC(), len(batch.Observations), len(batch.Devices))
	if err != nil {
		return false, 0, 0, fmt.Errorf("claim edge sync batch: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, 0, 0, fmt.Errorf("check edge sync batch claim: %w", err)
	}
	if inserted == 0 {
		return true, 0, 0, nil
	}

	for _, device := range batch.Devices {
		if device.ID == "" {
			return false, 0, 0, errors.New("edge sync device id is required")
		}
	}
	for _, observation := range batch.Observations {
		if strings.TrimSpace(observation.ID) == "" {
			return false, 0, 0, errors.New("edge sync observation id is required")
		}
	}

	for _, device := range batch.Devices {
		if _, err := tx.Exec(`
			INSERT INTO devices (id, ip, mac, hostname, label, owner, group_name, interface_name,
				rx_bytes, tx_bytes, query_count, top_category, last_seen, router_source, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				ip = CASE WHEN excluded.ip <> '' THEN excluded.ip ELSE devices.ip END,
				mac = CASE WHEN excluded.mac <> '' THEN excluded.mac ELSE devices.mac END,
				hostname = CASE WHEN excluded.hostname <> '' THEN excluded.hostname ELSE devices.hostname END,
				label = CASE WHEN devices.label = '' OR devices.label = devices.ip THEN excluded.label ELSE devices.label END,
				last_seen = MAX(devices.last_seen, excluded.last_seen),
				router_source = CASE WHEN excluded.router_source <> '' THEN excluded.router_source ELSE devices.router_source END,
				updated_at = excluded.updated_at
		`, device.ID, device.IP, device.MAC, device.Hostname, device.Label, device.Owner, device.Group, device.Interface,
			device.RxBytes, device.TxBytes, device.QueryCount, device.TopCategory, device.LastSeen, device.RouterSource, time.Now().UTC(), time.Now().UTC()); err != nil {
			return false, 0, 0, fmt.Errorf("sync device %s: %w", device.ID, err)
		}
		devicesIngested++
	}
	for _, observation := range batch.Observations {
		if observation.Timestamp.IsZero() {
			observation.Timestamp = batch.SentAt
		}
		if batch.RouterID != "" {
			observation.Router = batch.RouterID
		}
		result, err := tx.Exec(`
			INSERT INTO observations (id, timestamp, source_ip, device_id, device_label, domain, category,
				matched_rule, protocol, port, rx_bytes, tx_bytes, signal_type, router, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO NOTHING
		`, observation.ID, observation.Timestamp, observation.SourceIP, observation.DeviceID, observation.DeviceLabel,
			observation.Domain, observation.Category, observation.MatchedRule, observation.Protocol, observation.Port,
			observation.RxBytes, observation.TxBytes, observation.SignalType, observation.Router, time.Now().UTC())
		if err != nil {
			return false, 0, 0, fmt.Errorf("sync observation %s: %w", observation.ID, err)
		}
		inserted, err := result.RowsAffected()
		if err != nil {
			return false, 0, 0, fmt.Errorf("check synced observation %s: %w", observation.ID, err)
		}
		if inserted > 0 {
			observationsIngested++
		}
	}
	if err := tx.Commit(); err != nil {
		return false, 0, 0, fmt.Errorf("commit edge sync batch: %w", err)
	}

	// Keep the in-process read model coherent with the committed transaction.
	for _, device := range batch.Devices {
		if existing, ok := s.devices[device.ID]; ok {
			if device.IP != "" {
				existing.IP = device.IP
			}
			if device.MAC != "" {
				existing.MAC = device.MAC
			}
			if device.Hostname != "" {
				existing.Hostname = device.Hostname
			}
			if existing.Label == "" || existing.Label == existing.IP {
				existing.Label = device.Label
			}
			if device.LastSeen.After(existing.LastSeen) {
				existing.LastSeen = device.LastSeen
			}
			if device.RouterSource != "" {
				existing.RouterSource = device.RouterSource
			}
			s.devices[device.ID] = existing
		} else {
			s.devices[device.ID] = device
		}
	}
	if observationsIngested > 0 {
		seen := make(map[string]struct{}, len(s.observations))
		for _, observation := range s.observations {
			seen[observation.ID] = struct{}{}
		}
		for i := len(batch.Observations) - 1; i >= 0; i-- {
			observation := batch.Observations[i]
			if _, exists := seen[observation.ID]; exists {
				continue
			}
			if observation.Timestamp.IsZero() {
				observation.Timestamp = batch.SentAt
			}
			if batch.RouterID != "" {
				observation.Router = batch.RouterID
			}
			s.observations = append([]model.Observation{observation}, s.observations...)
			seen[observation.ID] = struct{}{}
		}
		if len(s.observations) > maxStoredObservations {
			s.observations = s.observations[:maxStoredObservations]
		}
	}
	if len(batch.Devices) > 0 || observationsIngested > 0 {
		s.seededDemo = false
	}
	return false, observationsIngested, devicesIngested, nil
}

func (s *SQLiteStore) UpdateRouterSourceHealth(routerID, health, lastError string, consecutiveFailures int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`
		UPDATE routers SET source_health = ?, last_poll_error = ?, consecutive_failures = ? WHERE id = ?
	`, health, lastError, consecutiveFailures, routerID)
	return err
}

// GetRouterSourceHealth returns the source health for a router.
func (s *SQLiteStore) GetRouterSourceHealth(routerID string) (health string, lastError string, consecutiveFailures int, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	err = s.db.QueryRow(`
		SELECT source_health, last_poll_error, consecutive_failures FROM routers WHERE id = ?
	`, routerID).Scan(&health, &lastError, &consecutiveFailures)
	if err == sql.ErrNoRows {
		return "unknown", "", 0, nil
	}
	return
}

// ============================================================
// Flow Records (AV-023 NetFlow/IPFIX)
// ============================================================

// UpsertFlowRecords inserts or updates flow records in batch.
func (s *SQLiteStore) UpsertFlowRecords(records []model.FlowRecord) int {
	if len(records) == 0 {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return 0
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO flow_records (id, router_id, exporter_id, template_id, flow_start, flow_end,
			src_ip, dst_ip, src_port, dst_port, protocol, tcp_flags,
			bytes_in, bytes_out, packets_in, packets_out,
			input_iface, output_iface, is_sampled, sampling_rate,
			observation_time, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(router_id, exporter_id, template_id, flow_start, src_ip, dst_ip, src_port, dst_port, protocol)
		DO UPDATE SET
			flow_end = excluded.flow_end,
			bytes_in = excluded.bytes_in,
			bytes_out = excluded.bytes_out,
			packets_in = excluded.packets_in,
			packets_out = excluded.packets_out,
			input_iface = excluded.input_iface,
			output_iface = excluded.output_iface,
			is_sampled = excluded.is_sampled,
			sampling_rate = excluded.sampling_rate,
			observation_time = excluded.observation_time
	`)
	if err != nil {
		return 0
	}
	defer stmt.Close()

	inserted := 0
	for _, r := range records {
		_, err := stmt.Exec(r.ID, r.RouterID, r.ExporterID, r.TemplateID,
			r.FlowStart, r.FlowEnd, r.SrcIP, r.DstIP, r.SrcPort, r.DstPort,
			r.Protocol, r.TCPFlags, r.BytesIn, r.BytesOut,
			r.PacketsIn, r.PacketsOut, r.InputIface, r.OutputIface,
			r.IsSampled, r.SamplingRate, r.ObservationTime, r.CreatedAt)
		if err != nil {
			continue
		}
		inserted++
	}
	if err := tx.Commit(); err != nil {
		return 0
	}
	return inserted
}

// GetFlowRecords returns flow records for a router/exporter.
func (s *SQLiteStore) GetFlowRecords(routerID, exporterID string, limit int) ([]*model.FlowRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	query := `
		SELECT id, router_id, exporter_id, template_id, flow_start, flow_end,
			src_ip, dst_ip, src_port, dst_port, protocol, tcp_flags,
			bytes_in, bytes_out, packets_in, packets_out,
			input_iface, output_iface, is_sampled, sampling_rate,
			observation_time, created_at
		FROM flow_records WHERE router_id = ?
	`
	args := []any{routerID}
	if exporterID != "" {
		query += " AND exporter_id = ?"
		args = append(args, exporterID)
	}
	query += " ORDER BY observation_time DESC"
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get flow records: %w", err)
	}
	defer rows.Close()

	var records []*model.FlowRecord
	for rows.Next() {
		var r model.FlowRecord
		if err := rows.Scan(&r.ID, &r.RouterID, &r.ExporterID, &r.TemplateID,
			&r.FlowStart, &r.FlowEnd, &r.SrcIP, &r.DstIP,
			&r.SrcPort, &r.DstPort, &r.Protocol, &r.TCPFlags,
			&r.BytesIn, &r.BytesOut, &r.PacketsIn, &r.PacketsOut,
			&r.InputIface, &r.OutputIface, &r.IsSampled, &r.SamplingRate,
			&r.ObservationTime, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan flow record: %w", err)
		}
		records = append(records, &r)
	}
	return records, nil
}

// GetFlowRecordsByTime returns flow records within a time range.
func (s *SQLiteStore) GetFlowRecordsByTime(routerID string, start, end time.Time, limit int) ([]*model.FlowRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	query := `
		SELECT id, router_id, exporter_id, template_id, flow_start, flow_end,
			src_ip, dst_ip, src_port, dst_port, protocol, tcp_flags,
			bytes_in, bytes_out, packets_in, packets_out,
			input_iface, output_iface, is_sampled, sampling_rate,
			observation_time, created_at
		FROM flow_records WHERE router_id = ? AND observation_time >= ? AND observation_time <= ?
		ORDER BY observation_time DESC
	`
	args := []any{routerID, start, end}
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get flow records by time: %w", err)
	}
	defer rows.Close()

	var records []*model.FlowRecord
	for rows.Next() {
		var r model.FlowRecord
		if err := rows.Scan(&r.ID, &r.RouterID, &r.ExporterID, &r.TemplateID,
			&r.FlowStart, &r.FlowEnd, &r.SrcIP, &r.DstIP,
			&r.SrcPort, &r.DstPort, &r.Protocol, &r.TCPFlags,
			&r.BytesIn, &r.BytesOut, &r.PacketsIn, &r.PacketsOut,
			&r.InputIface, &r.OutputIface, &r.IsSampled, &r.SamplingRate,
			&r.ObservationTime, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan flow record: %w", err)
		}
		records = append(records, &r)
	}
	return records, nil
}

// DeleteFlowRecordsBefore deletes flow records for a router whose observation time is older
// than cutoff. It returns the number of rows removed. A zero retention window is handled
// by the caller; this method always applies the supplied cutoff.
func (s *SQLiteStore) DeleteFlowRecordsBefore(routerID string, cutoff time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	result, err := s.db.Exec(`DELETE FROM flow_records WHERE router_id = ? AND observation_time < ?`, routerID, cutoff)
	if err != nil {
		return 0
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0
	}
	return int(affected)
}

// UpsertSyslogEvents stores minimized syslog metadata in a single transaction.
func (s *SQLiteStore) UpsertSyslogEvents(events []model.SyslogEvent) int {
	if len(events) == 0 {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return 0
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`
		INSERT INTO syslog_events (id, router_id, source_ip, facility, severity, timestamp,
			hostname, app_name, message, received_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			facility = excluded.facility, severity = excluded.severity,
			timestamp = excluded.timestamp, hostname = excluded.hostname,
			app_name = excluded.app_name, message = excluded.message,
			received_at = excluded.received_at
	`)
	if err != nil {
		return 0
	}
	defer stmt.Close()
	stored := 0
	now := time.Now().UTC()
	for _, event := range events {
		if event.ID == "" || event.RouterID == "" {
			continue
		}
		if _, err := stmt.Exec(event.ID, event.RouterID, event.SourceIP, event.Facility, event.Severity,
			event.Timestamp, nullIfEmpty(event.Hostname), nullIfEmpty(event.AppName), event.Message,
			event.ReceivedAt, now); err != nil {
			continue
		}
		stored++
	}
	if err := tx.Commit(); err != nil {
		return 0
	}
	return stored
}

func (s *SQLiteStore) querySyslogEvents(where string, args ...any) ([]*model.SyslogEvent, error) {
	rows, err := s.db.Query(`
		SELECT id, router_id, source_ip, facility, severity, timestamp,
		       hostname, app_name, message, received_at, created_at
		FROM syslog_events `+where, args...)
	if err != nil {
		return nil, fmt.Errorf("query syslog events: %w", err)
	}
	defer rows.Close()
	var out []*model.SyslogEvent
	for rows.Next() {
		var e model.SyslogEvent
		var hostname, appName sql.NullString
		if err := rows.Scan(&e.ID, &e.RouterID, &e.SourceIP, &e.Facility, &e.Severity,
			&e.Timestamp, &hostname, &appName, &e.Message, &e.ReceivedAt, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan syslog event: %w", err)
		}
		if hostname.Valid {
			e.Hostname = hostname.String
		}
		if appName.Valid {
			e.AppName = appName.String
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetSyslogEvents(routerID string, severity *int, limit int) ([]*model.SyslogEvent, error) {
	if limit <= 0 || limit > 1000 {
		limit = 1000
	}
	where := "WHERE router_id = ?"
	args := []any{routerID}
	if severity != nil {
		where += " AND severity = ?"
		args = append(args, *severity)
	}
	where += " ORDER BY timestamp DESC LIMIT ?"
	args = append(args, limit)
	return s.querySyslogEvents(where, args...)
}

func (s *SQLiteStore) GetSyslogEventsByTime(routerID string, start, end time.Time, severity *int, limit int) ([]*model.SyslogEvent, error) {
	if limit <= 0 || limit > 1000 {
		limit = 1000
	}
	where := "WHERE router_id = ? AND timestamp >= ? AND timestamp <= ?"
	args := []any{routerID, start, end}
	if severity != nil {
		where += " AND severity = ?"
		args = append(args, *severity)
	}
	where += " ORDER BY timestamp DESC LIMIT ?"
	args = append(args, limit)
	return s.querySyslogEvents(where, args...)
}

func (s *SQLiteStore) DeleteSyslogEventsBefore(routerID string, cutoff time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	result, err := s.db.Exec(`DELETE FROM syslog_events WHERE router_id = ? AND timestamp < ?`, routerID, cutoff)
	if err != nil {
		return 0
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0
	}
	return int(affected)
}

// --- AV-025: versioned classification sources and rules ---

func (s *SQLiteStore) UpsertClassificationSource(source model.ClassificationSource) error {
	now := time.Now().UTC()
	if source.ID == "" || strings.TrimSpace(source.Name) == "" || strings.TrimSpace(source.Version) == "" {
		return fmt.Errorf("classification source requires id, name and version")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`
		INSERT INTO classification_sources (id, name, version, kind, authority, enabled, expires_at, updated_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name, version = excluded.version, kind = excluded.kind,
			authority = excluded.authority, enabled = excluded.enabled,
			expires_at = excluded.expires_at, updated_at = excluded.updated_at
	`, source.ID, source.Name, source.Version, source.Kind, source.Authority, source.Enabled,
		nullTimePtr(source.ExpiresAt), now, now)
	return err
}

func (s *SQLiteStore) ListClassificationSources(includeDisabled bool) ([]model.ClassificationSource, error) {
	query := `SELECT id, name, version, kind, authority, enabled, expires_at, updated_at, created_at
		FROM classification_sources`
	if !includeDisabled {
		query += ` WHERE enabled = 1`
	}
	query += ` ORDER BY name`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("list classification sources: %w", err)
	}
	defer rows.Close()
	var out []model.ClassificationSource
	for rows.Next() {
		var src model.ClassificationSource
		var expires sql.NullTime
		if err := rows.Scan(&src.ID, &src.Name, &src.Version, &src.Kind, &src.Authority,
			&src.Enabled, &expires, &src.UpdatedAt, &src.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan classification source: %w", err)
		}
		src.ExpiresAt = timePtrIfValid(expires)
		out = append(out, src)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetClassificationSource(id string) (*model.ClassificationSource, error) {
	var src model.ClassificationSource
	var expires sql.NullTime
	err := s.db.QueryRow(`
		SELECT id, name, version, kind, authority, enabled, expires_at, updated_at, created_at
		FROM classification_sources WHERE id = ?`, id).Scan(
		&src.ID, &src.Name, &src.Version, &src.Kind, &src.Authority,
		&src.Enabled, &expires, &src.UpdatedAt, &src.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get classification source: %w", err)
	}
	src.ExpiresAt = timePtrIfValid(expires)

	rows, err := s.db.Query(`
		SELECT id, source_id, suffix, category, confidence, expires_at, updated_at, created_at
		FROM classification_rules WHERE source_id = ? ORDER BY suffix`, id)
	if err != nil {
		return nil, fmt.Errorf("list source rules: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var rule model.ClassificationRule
		var ruleExpires sql.NullTime
		if err := rows.Scan(&rule.ID, &rule.SourceID, &rule.Suffix, &rule.Category,
			&rule.Confidence, &ruleExpires, &rule.UpdatedAt, &rule.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan classification rule: %w", err)
		}
		rule.ExpiresAt = timePtrIfValid(ruleExpires)
		src.Rules = append(src.Rules, rule)
	}
	return &src, rows.Err()
}

func (s *SQLiteStore) DeleteClassificationSource(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM classification_rules WHERE source_id = ?`, id); err != nil {
		return false, err
	}
	result, err := tx.Exec(`DELETE FROM classification_sources WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return affected > 0, nil
}

func (s *SQLiteStore) UpsertClassificationRule(rule model.ClassificationRule) error {
	now := time.Now().UTC()
	if rule.ID == "" || rule.SourceID == "" {
		return fmt.Errorf("classification rule requires id and source")
	}
	suffix := strings.Trim(strings.ToLower(strings.TrimSpace(rule.Suffix)), ".")
	if suffix == "" {
		return fmt.Errorf("classification rule requires a domain suffix")
	}
	if strings.TrimSpace(rule.Category) == "" {
		return fmt.Errorf("classification rule requires a category")
	}
	confidence := strings.ToLower(strings.TrimSpace(rule.Confidence))
	if confidence == "" {
		confidence = "medium"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`
		INSERT INTO classification_rules (id, source_id, suffix, category, confidence, expires_at, updated_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			source_id = excluded.source_id, suffix = excluded.suffix, category = excluded.category,
			confidence = excluded.confidence, expires_at = excluded.expires_at, updated_at = excluded.updated_at
	`, rule.ID, rule.SourceID, suffix, strings.TrimSpace(rule.Category), confidence,
		nullTimePtr(rule.ExpiresAt), now, now)
	return err
}

func (s *SQLiteStore) DeleteClassificationRule(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	result, err := s.db.Exec(`DELETE FROM classification_rules WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// ActiveClassificationRules returns rules from enabled sources that have not expired as of
// now. An expired source or rule is withheld rather than silently trusted, so stale evidence
// degrades to the built-in table instead of pretending to be current.
func (s *SQLiteStore) ActiveClassificationRules(now time.Time) ([]model.ClassificationRule, error) {
	rows, err := s.db.Query(`
		SELECT r.id, r.source_id, r.suffix, r.category, r.confidence, r.expires_at, r.updated_at, r.created_at
		FROM classification_rules r
		JOIN classification_sources s ON s.id = r.source_id
		WHERE s.enabled = 1
		  AND (s.expires_at IS NULL OR s.expires_at > ?)
		  AND (r.expires_at IS NULL OR r.expires_at > ?)
		ORDER BY r.suffix`, now, now)
	if err != nil {
		return nil, fmt.Errorf("active classification rules: %w", err)
	}
	defer rows.Close()
	var out []model.ClassificationRule
	for rows.Next() {
		var rule model.ClassificationRule
		var expires sql.NullTime
		if err := rows.Scan(&rule.ID, &rule.SourceID, &rule.Suffix, &rule.Category,
			&rule.Confidence, &expires, &rule.UpdatedAt, &rule.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan active rule: %w", err)
		}
		rule.ExpiresAt = timePtrIfValid(expires)
		out = append(out, rule)
	}
	return out, rows.Err()
}

func nullTimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC()
}

func timePtrIfValid(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}

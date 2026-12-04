package store

import (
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
	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/router"
)

// MemoryStore holds RADAR devices, observations, onboarding state, superuser hash,
// router profiles, users (RBAC), and environment monitoring configuration with local JSON persistence.
type MemoryStore struct {
	mu              sync.RWMutex
	dataFile        string
	seededDemo      bool
	setup           model.SetupState
	superuser       *model.SuperuserRecord
	users           map[string]*model.User
	routers         map[string]model.RouterProfile
	sites           map[string]model.Site
	envMonitoring   model.EnvMonitorConfig
	devices         map[string]model.Device
	observations    []model.Observation
	edgeSyncHistory map[string]model.EdgeSyncRecord
	edgeSpool       map[string]model.EdgeSpoolEntry // key = entry.ID
	retentionPolicy model.RetentionPolicy
	lastPersistErr  error
}

// New creates a new MemoryStore. If dataFile exists on disk it loads it safely while
// remaining backward-compatible with v0.1.0 snapshots that lack setup/auth metadata.
func New(dataFile string, seedDemo bool) (*MemoryStore, error) {
	now := time.Now().UTC()
	s := &MemoryStore{
		dataFile:        strings.TrimSpace(dataFile),
		routers:         make(map[string]model.RouterProfile),
		sites:           make(map[string]model.Site),
		users:           make(map[string]*model.User),
		envMonitoring:   DefaultEnvMonitorConfig(now),
		devices:         make(map[string]model.Device),
		observations:    make([]model.Observation, 0, 128),
		edgeSyncHistory: make(map[string]model.EdgeSyncRecord),
	}

	if s.dataFile != "" {
		if err := s.loadFromDisk(); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}

	if len(s.devices) == 0 && len(s.observations) == 0 && seedDemo {
		devices, observations := DefaultSeed(now)
		for _, d := range devices {
			s.devices[d.ID] = d
		}
		s.observations = append(s.observations, observations...)
		s.seededDemo = true
	}

	s.edgeSpool = make(map[string]model.EdgeSpoolEntry)

	return s, nil
}

// DataFile returns the configured JSON state file path (empty when in-memory only).
func (s *MemoryStore) DataFile() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.dataFile
}

// Ping reports the in-memory store as available. Persistence failures are surfaced through
// LastPersistError instead of failing readiness, because the daemon can still serve reads.
func (s *MemoryStore) Ping() error {
	return nil
}

// IsSeededDemo reports whether current observations include demo workshop seed data.
func (s *MemoryStore) IsSeededDemo() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.seededDemo
}

// LastPersistError returns the most recent disk write error, if any.
func (s *MemoryStore) LastPersistError() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastPersistErr
}

// SetupStatus returns current onboarding state and whether a superuser is configured.
func (s *MemoryStore) SetupStatus() (state model.SetupState, hasSuperuser bool, superuserName string) {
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

// CompleteSetup atomically registers the initial superuser, optionally saves an initial
// router profile, automatically enables real environment monitoring, and locks setup.
func (s *MemoryStore) CompleteSetup(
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
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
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

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.setup.Completed || (s.superuser != nil && s.superuser.PasswordHash != "") {
		return ErrSetupAlreadyCompleted
	}

	now := time.Now().UTC()
	s.superuser = &model.SuperuserRecord{
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.setup.Completed = true
	s.setup.CompletedAt = now
	s.setup.EnvMonitoringAutoEnabled = true
	s.envMonitoring = DefaultEnvMonitorConfig(now)

	if validatedRouter != nil {
		s.routers[validatedRouter.ID] = *validatedRouter
	}

	return s.persistLocked()
}

// ResetSuperuserPassword is a local CLI operator recovery path that updates the superuser
// password hash without deleting observed devices or router profiles.
func (s *MemoryStore) ResetSuperuserPassword(username, newPassword string) error {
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
	return s.persistLocked()
}

// VerifySuperuser checks credentials against the stored PBKDF2-HMAC-SHA256 hash.
func (s *MemoryStore) VerifySuperuser(username, password string) bool {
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

// ListSites returns sites sorted by name and ID.
func (s *MemoryStore) ListSites() []model.Site {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]model.Site, 0, len(s.sites))
	for _, site := range s.sites {
		list = append(list, site)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Name == list[j].Name {
			return list[i].ID < list[j].ID
		}
		return list[i].Name < list[j].Name
	})
	return list
}

func (s *MemoryStore) GetSite(id string) (*model.Site, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	site, ok := s.sites[id]
	if !ok {
		return nil, nil
	}
	return &site, nil
}

func (s *MemoryStore) UpsertSite(site model.Site) (model.Site, error) {
	site.ID, site.Name = strings.TrimSpace(site.ID), strings.TrimSpace(site.Name)
	site.Description, site.Location = strings.TrimSpace(site.Description), strings.TrimSpace(site.Location)
	if site.ID == "" || site.Name == "" {
		return model.Site{}, errors.New("site id and name are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if old, ok := s.sites[site.ID]; ok {
		site.CreatedAt = old.CreatedAt
	} else if site.CreatedAt.IsZero() {
		site.CreatedAt = now
	}
	for id, existing := range s.sites {
		if id != site.ID && existing.Name == site.Name {
			return model.Site{}, errors.New("site name already exists")
		}
	}
	site.UpdatedAt = now
	s.sites[site.ID] = site
	return site, s.persistLocked()
}

func (s *MemoryStore) DeleteSite(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.routers {
		if r.SiteID == id {
			return false, errors.New("site has assigned routers; move or unassign them before deletion")
		}
	}
	if _, ok := s.sites[id]; !ok {
		return false, nil
	}
	delete(s.sites, id)
	return true, s.persistLocked()
}

// ListRouters returns a sorted copy of all configured router profiles.
func (s *MemoryStore) ListRouters() []model.RouterProfile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]model.RouterProfile, 0, len(s.routers))
	for _, r := range s.routers {
		list = append(list, r)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})
	return list
}

// UpsertRouter validates and persists a router profile.
func (s *MemoryStore) UpsertRouter(profile model.RouterProfile) (model.RouterProfile, error) {
	validated, err := router.ValidateProfile(profile)
	if err != nil {
		return model.RouterProfile{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(validated.SiteID) != "" {
		if _, ok := s.sites[validated.SiteID]; !ok {
			return model.RouterProfile{}, errors.New("router site does not exist")
		}
	}
	validated.Tags = normalizeTags(validated.Tags)
	if existing, ok := s.routers[validated.ID]; ok {
		validated.LastCheckedAt = existing.LastCheckedAt
		validated.LastCheckOK = existing.LastCheckOK
		validated.LastCheckNote = existing.LastCheckNote
	}
	s.routers[validated.ID] = validated
	if err := s.persistLocked(); err != nil {
		return validated, err
	}
	return validated, nil
}

// UpdateRouterHealth records the latest real connectivity check result for a router.
func (s *MemoryStore) UpdateRouterHealth(routerID string, ok bool, note string, checkedAt time.Time) error {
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
	return s.persistLocked()
}

// DeleteRouter removes a configured router profile by ID.
func (s *MemoryStore) DeleteRouter(routerID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.routers[routerID]; !ok {
		return false, nil
	}
	delete(s.routers, routerID)
	return true, s.persistLocked()
}

// EnvMonitorConfig returns the current environment monitoring configuration.
func (s *MemoryStore) EnvMonitorConfig() model.EnvMonitorConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.envMonitoring
}

// SaveEnvMonitorConfig updates environment monitoring toggles and persists them.
func (s *MemoryStore) SaveEnvMonitorConfig(cfg model.EnvMonitorConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.envMonitoring = cfg
	return s.persistLocked()
}

// Snapshot returns copies of all devices and observations.
func (s *MemoryStore) Snapshot() ([]model.Device, []model.Observation) {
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
func (s *MemoryStore) UpsertDevices(incoming []model.Device) int {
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
		s.devices[d.ID] = existing
	}

	if len(incoming) > 0 {
		s.seededDemo = false
	}
	s.lastPersistErr = s.persistLocked()
	return created
}

// AddObservations records parsed network signals and ensures each source IP has a device entry.
func (s *MemoryStore) AddObservations(incoming []model.Observation) int {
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
			newDevices++
		} else if obs.Timestamp.After(dev.LastSeen) {
			dev.LastSeen = obs.Timestamp
			s.devices[dev.ID] = dev
		}
		obs.DeviceLabel = dev.Label
		s.observations = append([]model.Observation{obs}, s.observations...)
	}

	if len(incoming) > 0 {
		s.seededDemo = false
	}
	if len(s.observations) > maxStoredObservations {
		s.observations = s.observations[:maxStoredObservations]
	}

	s.lastPersistErr = s.persistLocked()
	return newDevices
}

// UpdateDeviceMapping updates user-defined identity metadata for an existing device.
func (s *MemoryStore) UpdateDeviceMapping(id, label, owner, group string) (model.Device, bool) {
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

	s.lastPersistErr = s.persistLocked()
	return dev, true
}

func (s *MemoryStore) loadFromDisk() error {
	raw, err := os.ReadFile(s.dataFile)
	if err != nil {
		return err
	}
	var snap model.StateSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return err
	}
	for _, d := range snap.Devices {
		s.devices[d.ID] = d
	}
	s.observations = snap.Observations
	s.seededDemo = snap.SeededDemo

	for _, r := range snap.Routers {
		if r.ID != "" {
			s.routers[r.ID] = r
		}
	}
	for _, site := range snap.Sites {
		if site.ID != "" {
			s.sites[site.ID] = site
		}
	}
	for _, record := range snap.EdgeSyncHistory {
		if record.BatchID != "" {
			s.edgeSyncHistory[record.BatchID] = record
		}
	}
	if snap.Superuser != nil && snap.Superuser.PasswordHash != "" {
		copied := *snap.Superuser
		s.superuser = &copied
	}

	// Backward compatibility: preserve pre-existing v0.1.0 snapshots cleanly without wiping data.
	if snap.Setup != nil {
		s.setup = *snap.Setup
	} else if len(snap.Devices) > 0 || len(snap.Observations) > 0 {
		s.setup = model.SetupState{
			Completed:                false,
			LegacyDetected:           true,
			EnvMonitoringAutoEnabled: true,
		}
	}

	if snap.EnvMonitoring != nil {
		s.envMonitoring = *snap.EnvMonitoring
	} else {
		s.envMonitoring = DefaultEnvMonitorConfig(time.Now().UTC())
	}

	return nil
}

func (s *MemoryStore) persistLocked() error {
	if s.dataFile == "" {
		return nil
	}
	dir := filepath.Dir(s.dataFile)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	devices := make([]model.Device, 0, len(s.devices))
	for _, d := range s.devices {
		devices = append(devices, d)
	}
	routers := make([]model.RouterProfile, 0, len(s.routers))
	for _, r := range s.routers {
		routers = append(routers, r)
	}
	setupCopy := s.setup
	envCopy := s.envMonitoring
	sites := make([]model.Site, 0, len(s.sites))
	for _, site := range s.sites {
		sites = append(sites, site)
	}
	edgeSyncHistory := make([]model.EdgeSyncRecord, 0, len(s.edgeSyncHistory))
	for _, record := range s.edgeSyncHistory {
		edgeSyncHistory = append(edgeSyncHistory, record)
	}
	snap := model.StateSnapshot{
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
	}
	encoded, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.dataFile + ".tmp"
	if err := os.WriteFile(tmp, encoded, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.dataFile)
}

// Close closes the store (no-op for MemoryStore, exists to satisfy Store interface).
func (s *MemoryStore) Close() error {
	return nil
}

// ============================================================
// RBAC User Management Methods (MemoryStore stubs)
// ============================================================

func (s *MemoryStore) CreateUser(username, email, password string, role model.Role) (*model.User, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) GetUserByUsername(username string) (*model.User, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) GetUserByID(id string) (*model.User, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) ListUsers() ([]*model.User, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) UpdateUser(user *model.User) error {
	return errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) DeleteUser(id string) error {
	return errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) VerifyUserPassword(username, password string) bool {
	return false
}

func (s *MemoryStore) LinkUserToNetworkIdentity(userID, networkIdentityID string) error {
	return errors.New("not implemented in MemoryStore")
}

// ============================================================
// Router Credential Encryption (MemoryStore stubs)
// ============================================================

func (s *MemoryStore) GetRouterWithCredentials(routerID string) (*model.RouterProfile, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

// ============================================================
// Audit Log (MemoryStore stubs)
// ============================================================

func (s *MemoryStore) WriteAuditLog(entry *model.AuditLogEntry) error {
	return errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) GetAuditLog(limit, offset int) ([]*model.AuditLogEntry, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

// ============================================================
// Network Identity & Device Sessions (AV-019) - MemoryStore stubs
// ============================================================

func (s *MemoryStore) UpsertNetworkIdentity(ni *model.NetworkIdentity) error {
	return errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) GetNetworkIdentityByMAC(routerID, macAddress string) (*model.NetworkIdentity, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) ListNetworkIdentities(routerID string) ([]*model.NetworkIdentity, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) UpsertDeviceSession(ds *model.DeviceSession) error {
	return errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) GetActiveDeviceSessions(networkIdentityID string) ([]*model.DeviceSession, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) ListDeviceSessions(routerID, sessionType string, activeOnly bool, limit int) ([]*model.DeviceSession, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) EndDeviceSession(sessionID string, endedAt time.Time) error {
	return errors.New("not implemented in MemoryStore")
}

// ============================================================
// Traffic Aggregation (AV-020) - MemoryStore stubs
// ============================================================

func (s *MemoryStore) UpsertTrafficBucket(tb *model.TrafficBucket) error {
	return errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) GetTrafficBuckets(routerID, bucketType string, limit int) ([]*model.TrafficBucket, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) UpdateRouterSourceHealth(routerID, health, lastError string, consecutiveFailures int) error {
	return errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) GetRouterSourceHealth(routerID string) (health string, lastError string, consecutiveFailures int, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.routers[routerID]
	if !ok {
		return "unknown", "", 0, nil
	}
	if r.LastCheckedAt.IsZero() {
		return "unknown", "", 0, nil
	}
	if r.LastCheckOK {
		return "healthy", "", 0, nil
	}
	return "degraded", r.LastCheckNote, 1, nil
}

// ============================================================
// Backup/Restore (AV-022) - MemoryStore stubs
// ============================================================

func (s *MemoryStore) CreateBackupMetadata(bm *model.BackupMetadata) error {
	return errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) ListBackupMetadata(limit int) ([]*model.BackupMetadata, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

// BackupTo performs a consistent online backup of the database to the given file path
// using SQLite's VACUUM INTO (atomic, WAL-safe). Returns error on failure.
func (s *MemoryStore) BackupTo(destPath string) error {
	return errors.New("BackupTo not implemented in MemoryStore")
}

func (s *MemoryStore) ExportFullSnapshot() (model.StateSnapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	devices := make([]model.Device, 0, len(s.devices))
	for _, d := range s.devices {
		devices = append(devices, d)
	}
	routers := make([]model.RouterProfile, 0, len(s.routers))
	for _, r := range s.routers {
		r.EncryptedPassword = ""
		routers = append(routers, r)
	}
	sites := make([]model.Site, 0, len(s.sites))
	for _, site := range s.sites {
		sites = append(sites, site)
	}
	edgeSyncHistory := make([]model.EdgeSyncRecord, 0, len(s.edgeSyncHistory))
	for _, record := range s.edgeSyncHistory {
		edgeSyncHistory = append(edgeSyncHistory, record)
	}
	setup, env := s.setup, s.envMonitoring
	return model.StateSnapshot{Version: model.Version, SavedAt: time.Now().UTC(), SeededDemo: s.seededDemo, Setup: &setup,
		Superuser: s.superuser, Routers: routers, Sites: sites, EdgeSyncHistory: edgeSyncHistory, EnvMonitoring: &env, Devices: devices,
		Observations: append([]model.Observation(nil), s.observations...)}, nil
}

func (s *MemoryStore) ImportFullSnapshot(snap model.StateSnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.devices = make(map[string]model.Device, len(snap.Devices))
	for _, d := range snap.Devices {
		s.devices[d.ID] = d
	}
	s.routers = make(map[string]model.RouterProfile, len(snap.Routers))
	for _, r := range snap.Routers {
		s.routers[r.ID] = r
	}
	s.sites = make(map[string]model.Site, len(snap.Sites))
	for _, site := range snap.Sites {
		s.sites[site.ID] = site
	}
	s.edgeSyncHistory = make(map[string]model.EdgeSyncRecord, len(snap.EdgeSyncHistory))
	for _, record := range snap.EdgeSyncHistory {
		s.edgeSyncHistory[record.BatchID] = record
	}
	s.observations = append([]model.Observation(nil), snap.Observations...)
	s.seededDemo = snap.SeededDemo
	if snap.Setup != nil {
		s.setup = *snap.Setup
	}
	if snap.Superuser != nil {
		copied := *snap.Superuser
		s.superuser = &copied
	}
	if snap.EnvMonitoring != nil {
		s.envMonitoring = *snap.EnvMonitoring
	}
	return s.persistLocked()
}

// ============================================================
// Flow Records (AV-023 NetFlow/IPFIX) - MemoryStore stubs
// ============================================================

func (s *MemoryStore) UpsertFlowRecords(records []model.FlowRecord) int {
	return 0
}

func (s *MemoryStore) GetFlowRecords(routerID, exporterID string, limit int) ([]*model.FlowRecord, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) GetFlowRecordsByTime(routerID string, start, end time.Time, limit int) ([]*model.FlowRecord, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) UpsertSyslogEvents(events []model.SyslogEvent) int { return 0 }

func (s *MemoryStore) GetSyslogEvents(routerID string, severity *int, limit int) ([]*model.SyslogEvent, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) GetSyslogEventsByTime(routerID string, start, end time.Time, severity *int, limit int) ([]*model.SyslogEvent, error) {
	return nil, errors.New("not implemented in MemoryStore")
}

func (s *MemoryStore) DeleteSyslogEventsBefore(routerID string, cutoff time.Time) int { return 0 }

func (s *MemoryStore) IngestEdgeSyncBatch(batch model.EdgeSyncBatch) (bool, int, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.TrimSpace(batch.BatchID) == "" {
		return false, 0, 0, errors.New("edge sync batch id is required")
	}
	if _, ok := s.edgeSyncHistory[batch.BatchID]; ok {
		return true, 0, 0, nil
	}
	for _, device := range batch.Devices {
		if strings.TrimSpace(device.ID) == "" {
			return false, 0, 0, errors.New("edge sync device id is required")
		}
	}
	for _, observation := range batch.Observations {
		if strings.TrimSpace(observation.ID) == "" {
			return false, 0, 0, errors.New("edge sync observation id is required")
		}
	}

	// Keep rollback copies so failed persistence cannot leave a claimed batch or
	// partially ingested telemetry in the in-memory store.
	previousDevices := make(map[string]model.Device, len(s.devices))
	for id, device := range s.devices {
		previousDevices[id] = device
	}
	previousObservations := append([]model.Observation(nil), s.observations...)
	previousHistory := make(map[string]model.EdgeSyncRecord, len(s.edgeSyncHistory))
	for id, record := range s.edgeSyncHistory {
		previousHistory[id] = record
	}

	for _, device := range batch.Devices {
		s.devices[device.ID] = device
	}
	newObservations := make([]model.Observation, 0, len(batch.Observations))
	seen := make(map[string]struct{}, len(s.observations)+len(batch.Observations))
	for _, observation := range s.observations {
		seen[observation.ID] = struct{}{}
	}
	for _, observation := range batch.Observations {
		if _, exists := seen[observation.ID]; exists {
			continue
		}
		seen[observation.ID] = struct{}{}
		if observation.Timestamp.IsZero() {
			observation.Timestamp = batch.SentAt
		}
		if batch.RouterID != "" {
			observation.Router = batch.RouterID
		}
		newObservations = append(newObservations, observation)
	}
	s.observations = append(newObservations, s.observations...)
	if len(s.observations) > maxStoredObservations {
		s.observations = s.observations[:maxStoredObservations]
	}
	s.edgeSyncHistory[batch.BatchID] = model.EdgeSyncRecord{
		BatchID: batch.BatchID, SiteID: batch.SiteID, RouterID: batch.RouterID,
		ReceivedAt: time.Now().UTC(), ObservationCount: len(batch.Observations), DeviceCount: len(batch.Devices),
	}
	if err := s.persistLocked(); err != nil {
		s.devices = previousDevices
		s.observations = previousObservations
		s.edgeSyncHistory = previousHistory
		return false, 0, 0, err
	}
	return false, len(newObservations), len(batch.Devices), nil
}

// GetPendingEdgeSpool returns up to `limit` pending batches whose next_attempt <= now.
func (s *MemoryStore) GetPendingEdgeSpool(limit int) ([]model.EdgeSpoolEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 10
	}
	now := time.Now().UTC()
	var entries []model.EdgeSpoolEntry
	for _, e := range s.edgeSpool {
		if e.Status == "pending" && !e.NextAttempt.After(now) {
			entries = append(entries, e)
			if len(entries) >= limit {
				break
			}
		}
	}
	return entries, nil
}

// InsertEdgeSpool adds a new batch to the durable edge spool.
func (s *MemoryStore) InsertEdgeSpool(entry model.EdgeSpoolEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entry.ID == "" {
		entry.ID = fmt.Sprintf("spool-%d", time.Now().UTC().UnixNano())
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	if entry.NextAttempt.IsZero() {
		entry.NextAttempt = time.Now().UTC()
	}
	if entry.Status == "" {
		entry.Status = "pending"
	}

	s.edgeSpool[entry.ID] = entry
	return s.persistLocked()
}

// MarkEdgeSpoolSent marks a spooled batch as delivered.
func (s *MemoryStore) MarkEdgeSpoolSent(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if e, ok := s.edgeSpool[id]; ok {
		e.Status = "sent"
		e.LastError = ""
		s.edgeSpool[id] = e
	}
	return s.persistLocked()
}

// UpdateEdgeSpoolAttempt records a failed attempt and schedules the next retry.
func (s *MemoryStore) UpdateEdgeSpoolAttempt(id string, attempt int, nextAttempt time.Time, lastError string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if e, ok := s.edgeSpool[id]; ok {
		e.AttemptCount = attempt
		e.NextAttempt = nextAttempt
		e.LastError = lastError
		s.edgeSpool[id] = e
	}
	return s.persistLocked()
}

// PoisonEdgeSpool marks a batch as permanently failed (non-retriable).
func (s *MemoryStore) PoisonEdgeSpool(id string, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if e, ok := s.edgeSpool[id]; ok {
		e.Status = "poisoned"
		e.LastError = reason
		s.edgeSpool[id] = e
	}
	return s.persistLocked()
}

// GetRetentionPolicy returns the configured retention policy.
func (s *MemoryStore) GetRetentionPolicy() (model.RetentionPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.retentionPolicy, nil
}

// SaveRetentionPolicy saves the retention policy.
func (s *MemoryStore) SaveRetentionPolicy(policy model.RetentionPolicy) error {
	if policy.ObservationDays < 0 || policy.TrafficBucketDays < 0 ||
		policy.DeviceSessionDays < 0 || policy.AuditLogDays < 0 ||
		policy.EdgeSyncHistoryDays < 0 || policy.EdgeSpoolSentDays < 0 {
		return fmt.Errorf("retention days must be >= 0")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if policy.UpdatedAt == nil {
		policy.UpdatedAt = &now
	}
	s.retentionPolicy = policy
	return s.persistLocked()
}

// EnforceRetention deletes expired records from the in-memory store.
func (s *MemoryStore) EnforceRetention(now time.Time) (model.RetentionPurgeResult, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	res := model.RetentionPurgeResult{ExecutedAt: now}
	p := s.retentionPolicy

	if p.ObservationDays > 0 {
		cutoff := now.AddDate(0, 0, -p.ObservationDays)
		kept := s.observations[:0]
		for _, o := range s.observations {
			if o.Timestamp.Before(cutoff) {
				res.ObservationsDeleted++
			} else {
				kept = append(kept, o)
			}
		}
		s.observations = kept
	}

	if p.EdgeSyncHistoryDays > 0 {
		cutoff := now.AddDate(0, 0, -p.EdgeSyncHistoryDays)
		for k, v := range s.edgeSyncHistory {
			if v.ReceivedAt.Before(cutoff) {
				delete(s.edgeSyncHistory, k)
				res.EdgeSyncDeleted++
			}
		}
	}

	if p.EdgeSpoolSentDays > 0 {
		cutoff := now.AddDate(0, 0, -p.EdgeSpoolSentDays)
		for k, v := range s.edgeSpool {
			if (v.Status == "sent" || v.Status == "poisoned") && v.CreatedAt.Before(cutoff) {
				delete(s.edgeSpool, k)
				res.EdgeSpoolDeleted++
			}
		}
	}

	if err := s.persistLocked(); err != nil {
		return res, err
	}
	return res, nil
}

// AV-025 classification sources are not persisted by the in-memory store; the classifier
// falls back to its compiled default table.
func (s *MemoryStore) UpsertClassificationSource(source model.ClassificationSource) error {
	return errors.New("classification sources are not implemented in MemoryStore")
}
func (s *MemoryStore) ListClassificationSources(includeDisabled bool) ([]model.ClassificationSource, error) {
	return nil, nil
}
func (s *MemoryStore) GetClassificationSource(id string) (*model.ClassificationSource, error) {
	return nil, nil
}
func (s *MemoryStore) DeleteClassificationSource(id string) (bool, error) { return false, nil }
func (s *MemoryStore) UpsertClassificationRule(rule model.ClassificationRule) error {
	return errors.New("classification rules are not implemented in MemoryStore")
}
func (s *MemoryStore) DeleteClassificationRule(id string) (bool, error) { return false, nil }
func (s *MemoryStore) ActiveClassificationRules(now time.Time) ([]model.ClassificationRule, error) {
	return nil, nil
}

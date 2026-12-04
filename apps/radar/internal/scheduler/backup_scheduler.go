package scheduler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
	"github.com/robfig/cron/v3"
)

// BackupScheduler runs periodic database backups using a cron schedule.
type BackupScheduler struct {
	cron      *cron.Cron
	store     *store.SQLiteStore
	backupDir string
	retention int
	schedule  string
	enabled   bool
}

// BackupSchedulerConfig holds configuration for the backup scheduler.
type BackupSchedulerConfig struct {
	Store     *store.SQLiteStore
	BackupDir string
	Retention int
	Schedule  string
	Enabled   bool
}

// NewBackupScheduler creates a new backup scheduler.
// If schedule is empty or enabled is false, the scheduler is created but not started.
// Default schedule: "0 0 2 * * *" (daily at 02:00 UTC, seconds-enabled cron).
// Default retention: 7 backups.
// Default backup dir: "./backups" relative to data file.
func NewBackupScheduler(cfg BackupSchedulerConfig) *BackupScheduler {
	if cfg.Store == nil {
		return nil
	}

	schedule := strings.TrimSpace(cfg.Schedule)
	if schedule == "" {
		schedule = "0 0 2 * * *" // daily at 02:00 UTC (seconds field first)
	}

	backupDir := strings.TrimSpace(cfg.BackupDir)
	if backupDir == "" {
		dataFile := cfg.Store.DataFile()
		if dataFile != "" {
			backupDir = filepath.Join(filepath.Dir(dataFile), "backups")
		} else {
			backupDir = "./backups"
		}
	}

	retention := cfg.Retention
	if retention <= 0 {
		retention = 7
	}

	s := &BackupScheduler{
		store:     cfg.Store,
		backupDir: backupDir,
		retention: retention,
		schedule:  schedule,
		enabled:   cfg.Enabled,
	}

	if s.enabled {
		s.cron = cron.New(cron.WithSeconds())
		_, err := s.cron.AddFunc(s.schedule, s.runBackup)
		if err != nil {
			slog.Error("failed to add backup cron job", "schedule", s.schedule, "error", err)
			s.enabled = false
			return s
		}
		s.cron.Start()
		slog.Info("backup scheduler started", "schedule", s.schedule, "dir", s.backupDir, "retention", s.retention)
	}

	return s
}

// Stop stops the backup scheduler.
func (s *BackupScheduler) Stop() {
	if s.cron != nil {
		s.cron.Stop()
		slog.Info("backup scheduler stopped")
	}
}

// runBackup executes a single backup operation using SQLite VACUUM INTO
// for atomic, WAL-safe online backup.
func (s *BackupScheduler) runBackup() {
	slog.Info("starting scheduled backup")

	// Ensure backup directory exists
	if err := os.MkdirAll(s.backupDir, 0o750); err != nil {
		slog.Error("scheduled backup: mkdir failed", "dir", s.backupDir, "error", err)
		return
	}

	// Generate filename with timestamp
	ts := time.Now().UTC().Format("20060102-150405")
	filename := fmt.Sprintf("radar-backup-%s.db", ts)
	outPath := filepath.Join(s.backupDir, filename)

	// Use VACUUM INTO for atomic, WAL-safe online backup
	if err := s.store.BackupTo(outPath); err != nil {
		slog.Error("scheduled backup: VACUUM INTO failed", "error", err)
		return
	}

	// Calculate SHA256 of the backup file
	fileData, err := os.ReadFile(outPath)
	if err != nil {
		slog.Error("scheduled backup: read backup file failed", "path", outPath, "error", err)
		return
	}
	hash := sha256.Sum256(fileData)
	sha256Str := hex.EncodeToString(hash[:])

	// Create backup metadata (using the file stats)
	fi, err := os.Stat(outPath)
	if err != nil {
		slog.Error("scheduled backup: stat backup file failed", "path", outPath, "error", err)
		return
	}

	// We need some counts for metadata - use a quick snapshot for counts only
	// This is lightweight compared to full JSON export
	snap, err := s.store.ExportFullSnapshot()
	if err != nil {
		slog.Error("scheduled backup: export snapshot for counts failed", "error", err)
		// Continue with zeros for counts
	}

	bm := &model.BackupMetadata{
		ID:               "bk-" + ts + "-" + randomString(8),
		Filename:         filename,
		SizeBytes:        fi.Size(),
		SHA256:           sha256Str,
		DeviceCount:      len(snap.Devices),
		ObservationCount: len(snap.Observations),
		RouterCount:      len(snap.Routers),
		UserCount:        len(snap.Users),
		CreatedAt:        time.Now().UTC(),
		Description:      "scheduled backup (VACUUM INTO)",
	}

	if err := s.store.CreateBackupMetadata(bm); err != nil {
		slog.Error("scheduled backup: metadata create failed", "error", err)
		// Don't delete the backup file - it's still valid
	}

	slog.Info("scheduled backup completed", "path", outPath, "bytes", fi.Size(), "sha256", sha256Str, "devices", len(snap.Devices))

	// Optional offsite transfer happens only after the local backup is complete.
	// A remote failure must never remove or invalidate the local copy.
	if err := TransferOffsite(outPath); err != nil {
		slog.Error("scheduled backup: offsite transfer failed", "error", err)
	}

	// Cleanup old backups
	s.cleanupOldBackups()
}

// cleanupOldBackups removes backup files beyond the retention limit.
func (s *BackupScheduler) cleanupOldBackups() {
	backups, err := s.store.ListBackupMetadata(s.retention * 2) // fetch extra to be safe
	if err != nil {
		slog.Error("backup cleanup: list metadata failed", "error", err)
		return
	}

	if len(backups) <= s.retention {
		return
	}

	// Sort by CreatedAt descending (newest first) - ListBackupMetadata already returns DESC
	// Remove metadata and files for backups beyond retention
	for i := s.retention; i < len(backups); i++ {
		bm := backups[i]
		// Delete file
		filePath := filepath.Join(s.backupDir, bm.Filename)
		if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
			slog.Warn("backup cleanup: failed to remove file", "path", filePath, "error", err)
		}
		// Note: We don't have DeleteBackupMetadata in the interface yet.
		// The metadata stays in DB for audit trail, only files are cleaned.
		// This is intentional - metadata is small, files are large.
		slog.Info("backup cleanup: removed old backup file", "file", bm.Filename, "id", bm.ID)
	}
}

// randomString generates a short random suffix for backup metadata IDs.
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err == nil {
		for i := range b {
			b[i] = letters[int(b[i])%len(letters)]
		}
		return string(b)
	}
	// crypto/rand failure is exceptional; keep the backup proceeding with a
	// time-derived fallback rather than failing the whole snapshot.
	seed := strconv.FormatInt(time.Now().UnixNano(), 36)
	for i := range b {
		b[i] = seed[i%len(seed)]
	}
	return string(b)
}

// LoadBackupSchedulerConfigFromEnv reads backup scheduler config from environment variables.
// RADAR_BACKUP_SCHEDULE - cron expression with seconds (e.g., "0 0 2 * * *" for 2 AM daily)
// RADAR_BACKUP_DIR - directory to store backup files
// RADAR_BACKUP_RETENTION - number of backup files to keep (default 7)
// RADAR_BACKUP_ENABLED - "true" to enable (default false)
func LoadBackupSchedulerConfigFromEnv(st *store.SQLiteStore) BackupSchedulerConfig {
	schedule := strings.TrimSpace(os.Getenv("RADAR_BACKUP_SCHEDULE"))
	backupDir := strings.TrimSpace(os.Getenv("RADAR_BACKUP_DIR"))
	retentionStr := strings.TrimSpace(os.Getenv("RADAR_BACKUP_RETENTION"))
	enabledStr := strings.ToLower(strings.TrimSpace(os.Getenv("RADAR_BACKUP_ENABLED")))

	retention := 7
	if retentionStr != "" {
		fmt.Sscanf(retentionStr, "%d", &retention)
	}

	enabled := enabledStr == "true" || enabledStr == "1" || enabledStr == "yes"

	return BackupSchedulerConfig{
		Store:     st,
		Schedule:  schedule,
		BackupDir: backupDir,
		Retention: retention,
		Enabled:   enabled,
	}
}

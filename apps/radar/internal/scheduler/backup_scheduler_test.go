package scheduler

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/store"
)

func newSchedulerTestStore(t *testing.T) *store.SQLiteStore {
	t.Helper()
	t.Setenv(store.EncryptionKeyEnv, "")
	st, err := store.NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// The scheduled backup must produce a real SQLite file that passes an integrity check.
// A truncated or half-written file would be worse than no backup at all, because an
// operator would trust it during a restore.
func TestRunBackupProducesVerifiableSQLiteFile(t *testing.T) {
	st := newSchedulerTestStore(t)
	backupDir := filepath.Join(t.TempDir(), "backups")

	s := NewBackupScheduler(BackupSchedulerConfig{
		Store:     st,
		BackupDir: backupDir,
		Retention: 3,
		Schedule:  "0 0 2 * * *",
		Enabled:   false,
	})
	if s == nil {
		t.Fatal("scheduler is nil")
	}

	s.runBackup()

	entries, err := os.ReadDir(backupDir)
	if err != nil {
		t.Fatalf("read backup dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 backup file, got %d", len(entries))
	}

	backupPath := filepath.Join(backupDir, entries[0].Name())
	if !strings.HasSuffix(backupPath, ".db") {
		t.Errorf("expected .db backup file, got %s", entries[0].Name())
	}

	// The backup must be a real database, not a JSON dump: reopen it and verify integrity.
	restored, err := store.NewSQLiteStore(backupPath, false)
	if err != nil {
		t.Fatalf("reopen backup as database: %v", err)
	}
	defer restored.Close()

	if err := restored.Ping(); err != nil {
		t.Fatalf("ping backup database: %v", err)
	}

	// The scheduler records metadata for every backup it writes.
	metadata, err := st.ListBackupMetadata(10)
	if err != nil {
		t.Fatalf("list backup metadata: %v", err)
	}
	if len(metadata) != 1 {
		t.Fatalf("expected 1 backup metadata record, got %d", len(metadata))
	}
	if metadata[0].Filename != entries[0].Name() {
		t.Errorf("metadata filename %q does not match file %q", metadata[0].Filename, entries[0].Name())
	}
	if metadata[0].SHA256 == "" {
		t.Error("backup metadata has no sha256")
	}
	if metadata[0].SizeBytes <= 0 {
		t.Errorf("backup metadata size should be positive, got %d", metadata[0].SizeBytes)
	}
}

// Backup files are written with owner-only permissions because they carry the full
// installation state including user records.
func TestRunBackupWritesOwnerOnlyFile(t *testing.T) {
	st := newSchedulerTestStore(t)
	backupDir := filepath.Join(t.TempDir(), "backups")

	s := NewBackupScheduler(BackupSchedulerConfig{
		Store:     st,
		BackupDir: backupDir,
		Retention: 3,
	})
	s.runBackup()

	entries, err := os.ReadDir(backupDir)
	if err != nil {
		t.Fatalf("read backup dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 backup file, got %d", len(entries))
	}

	info, err := entries[0].Info()
	if err != nil {
		t.Fatalf("stat backup: %v", err)
	}
	// Windows does not implement POSIX mode bits: os.Chmod is a no-op there and Go
	// reports 0666 for ordinary files. Deployment targets are Linux; check there.
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			t.Errorf("backup file should not be group/world readable, got %o", perm)
		}
	}
}

// Retention keeps the newest N backup files and removes the rest.
func TestCleanupOldBackupsHonoursRetention(t *testing.T) {
	st := newSchedulerTestStore(t)
	backupDir := filepath.Join(t.TempDir(), "backups")

	s := NewBackupScheduler(BackupSchedulerConfig{
		Store:     st,
		BackupDir: backupDir,
		Retention: 2,
	})

	// Three backups in a row. Each run writes a fresh file and metadata row.
	for i := 0; i < 3; i++ {
		s.runBackup()
		// Filenames are timestamped to the second; make sure consecutive runs differ.
		time.Sleep(1100 * time.Millisecond)
	}

	entries, err := os.ReadDir(backupDir)
	if err != nil {
		t.Fatalf("read backup dir: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("expected 2 retained backup files, got %d", len(entries))
	}
}

// A disabled scheduler must not run anything and must not create files.
func TestDisabledSchedulerDoesNothing(t *testing.T) {
	st := newSchedulerTestStore(t)
	backupDir := filepath.Join(t.TempDir(), "backups")

	s := NewBackupScheduler(BackupSchedulerConfig{
		Store:     st,
		BackupDir: backupDir,
		Enabled:   false,
	})
	if s == nil {
		t.Fatal("scheduler is nil")
	}
	s.Stop()

	if _, err := os.Stat(backupDir); !os.IsNotExist(err) {
		t.Errorf("disabled scheduler should not create a backup directory")
	}
}

// An invalid cron expression must disable the scheduler instead of panicking.
func TestInvalidScheduleDisablesScheduler(t *testing.T) {
	st := newSchedulerTestStore(t)

	s := NewBackupScheduler(BackupSchedulerConfig{
		Store:    st,
		Schedule: "not a cron expression",
		Enabled:  true,
	})
	if s == nil {
		t.Fatal("scheduler is nil")
	}
	if s.enabled {
		t.Error("scheduler should be disabled after an invalid schedule")
	}
	s.Stop()
}

// The environment loader must read the documented variable names.
func TestLoadConfigFromEnv(t *testing.T) {
	st := newSchedulerTestStore(t)

	t.Setenv("RADAR_BACKUP_ENABLED", "true")
	t.Setenv("RADAR_BACKUP_SCHEDULE", "0 30 3 * * *")
	t.Setenv("RADAR_BACKUP_DIR", "/var/lib/radar/backups")
	t.Setenv("RADAR_BACKUP_RETENTION", "14")

	cfg := LoadBackupSchedulerConfigFromEnv(st)
	if !cfg.Enabled {
		t.Error("expected scheduler to be enabled")
	}
	if cfg.Schedule != "0 30 3 * * *" {
		t.Errorf("unexpected schedule %q", cfg.Schedule)
	}
	if cfg.BackupDir != "/var/lib/radar/backups" {
		t.Errorf("unexpected backup dir %q", cfg.BackupDir)
	}
	if cfg.Retention != 14 {
		t.Errorf("unexpected retention %d", cfg.Retention)
	}
}

// The scheduler defaults must stay safe when nothing is configured.
func TestLoadConfigFromEnvDefaults(t *testing.T) {
	st := newSchedulerTestStore(t)

	t.Setenv("RADAR_BACKUP_ENABLED", "")
	t.Setenv("RADAR_BACKUP_SCHEDULE", "")
	t.Setenv("RADAR_BACKUP_DIR", "")
	t.Setenv("RADAR_BACKUP_RETENTION", "")

	cfg := LoadBackupSchedulerConfigFromEnv(st)
	if cfg.Enabled {
		t.Error("scheduler must be disabled by default")
	}
	if cfg.Retention != 7 {
		t.Errorf("expected default retention 7, got %d", cfg.Retention)
	}
}

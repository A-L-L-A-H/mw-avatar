package sqlite

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"
)

func TestMigrationV1ChecksumMatchesUpSQL(t *testing.T) {
	migrations := AllMigrations()
	if len(migrations) == 0 || migrations[0].Version != 1 {
		t.Fatalf("expected migration v1 first, got %+v", migrations)
	}
	sum := sha256.Sum256([]byte(migrations[0].Up))
	got := hex.EncodeToString(sum[:])
	if got != migrations[0].Checksum {
		t.Fatalf("migration v1 checksum = %s, want %s", migrations[0].Checksum, got)
	}
}

func TestLegacyMigrationV1ChecksumStillOpens(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "radar.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := ApplyMigrations(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if _, err := db.Exec("UPDATE migration_history SET checksum = ? WHERE version = 1", "d41d8cd98f00b204e9800998ecf8427e"); err != nil {
		t.Fatalf("set legacy checksum: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	db, err = Open(dbPath)
	if err != nil {
		t.Fatalf("reopen with legacy checksum: %v", err)
	}
	defer db.Close()
	if err := ApplyMigrations(db); err != nil {
		t.Fatalf("apply migrations after legacy checksum: %v", err)
	}
}

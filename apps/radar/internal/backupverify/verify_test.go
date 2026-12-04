package backupverify

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/avatar-workshop/radar/internal/store"
)

func TestVerifySQLiteBackup(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "radar.db")
	st, err := store.NewSQLiteStore(source, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}

	result, err := Verify(source)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if result.Integrity != "ok" {
		t.Fatalf("integrity = %q", result.Integrity)
	}
	for _, table := range RequiredTables {
		if _, ok := result.RowCounts[table]; !ok {
			t.Errorf("missing row count for %s", table)
		}
	}

	after, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("verify modified the source backup")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), "-wal") || strings.HasSuffix(entry.Name(), "-shm") || strings.HasSuffix(entry.Name(), "-journal") {
			t.Errorf("verify created SQLite sidecar %s", entry.Name())
		}
	}
}

func TestVerifyRejectsNonDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.db")
	if err := os.WriteFile(path, []byte("not a sqlite database"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(path); err == nil {
		t.Fatal("expected invalid database error")
	}
}

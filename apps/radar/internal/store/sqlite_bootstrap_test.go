package store

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"
)

// AV-013 — concurrent bootstrap must not create multiple first admins.
//
// The in-process mutex would serialize goroutines sharing one *SQLiteStore, so a test that
// only spawns goroutines proves nothing about the database. This test opens two independent
// stores over the same file, which is what two processes (or a future second writer) look
// like to SQLite, and races them.
func TestConcurrentBootstrapSingleSuperAdmin(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "radar.db")

	first, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("open first store: %v", err)
	}
	defer first.Close()

	second, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("open second store: %v", err)
	}
	defer second.Close()

	stores := []*SQLiteStore{first, second}
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make([]error, len(stores))

	for i, st := range stores {
		wg.Add(1)
		go func(i int, st *SQLiteStore) {
			defer wg.Done()
			<-start
			_, results[i] = st.CreateUser(
				"admin"+string(rune('a'+i)),
				"admin"+string(rune('a'+i))+"@example.test",
				"correct-horse-battery-staple",
				"superadmin",
			)
		}(i, st)
	}
	close(start)
	wg.Wait()

	var created, conflicts int
	for i, err := range results {
		switch {
		case err == nil:
			created++
		case errors.Is(err, ErrSetupAlreadyCompleted):
			conflicts++
		default:
			t.Fatalf("store %d returned an unexpected error: %v", i, err)
		}
	}

	if created != 1 {
		t.Fatalf("expected exactly 1 superadmin to be created, got %d (results: %v)", created, results)
	}
	if conflicts != len(results)-1 {
		t.Fatalf("expected %d conflicts, got %d (results: %v)", len(results)-1, conflicts, results)
	}

	// The database itself must agree: one row, not two.
	var count int
	if err := first.db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'superadmin'").Scan(&count); err != nil {
		t.Fatalf("count superadmins: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 superadmin row in the database, got %d", count)
	}
}

// The index is the backstop even when the application-level check is bypassed entirely.
func TestSingleSuperAdminIndexRejectsSecondRow(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "radar.db")
	st, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	if _, err := st.CreateUser("root", "root@example.test", "correct-horse-battery-staple", "superadmin"); err != nil {
		t.Fatalf("create first superadmin: %v", err)
	}

	// Insert a second superadmin directly, bypassing CreateUser's bootstrap check.
	_, err = st.db.Exec(`
		INSERT INTO users (id, username, email, password_hash, role, created_at, updated_at)
		VALUES ('raw-2', 'raw-second', 'raw@example.test', 'x', 'superadmin', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`)
	if err == nil {
		t.Fatal("expected the single-superadmin index to reject a second superadmin row, but the insert succeeded")
	}
}

// A legacy database that already holds duplicates must still open, and must report why the
// index was not installed rather than failing startup.
func TestLegacyDuplicateSuperAdminsStillOpen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "radar.db")
	st, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if _, err := st.CreateUser("root", "root@example.test", "correct-horse-battery-staple", "superadmin"); err != nil {
		t.Fatalf("create superadmin: %v", err)
	}
	// Simulate a legacy DB: import a duplicate and drop the index that would have blocked it.
	if _, err := st.db.Exec("DROP INDEX IF EXISTS idx_users_single_superadmin"); err != nil {
		t.Fatalf("drop index: %v", err)
	}
	if _, err := st.db.Exec(`
		INSERT INTO users (id, username, email, password_hash, role, created_at, updated_at)
		VALUES ('legacy-2', 'legacy-second', 'legacy@example.test', 'x', 'superadmin', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`); err != nil {
		t.Fatalf("insert legacy duplicate: %v", err)
	}
	st.Close()

	reopened, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("legacy database with duplicate superadmins must still open, got: %v", err)
	}
	defer reopened.Close()
	if reopened.bootstrapMode == "installed" {
		t.Fatal("expected the single-superadmin index to be skipped on a database with duplicates")
	}
}

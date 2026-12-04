package store

import (
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// ExportFullSnapshot used to call s.ListUsers() while already holding s.mu.RLock.
// Go's RWMutex documents recursive read locking as unsafe: when a writer is queued
// between the two acquisitions, the second RLock blocks behind the writer while the
// writer waits for the first reader to release, which deadlocks the whole store.
// The daemon hits this path on every scheduled backup and on POST /api/v1/backup.
//
// This test drives a concurrent writer during an export. Before the fix it deadlocked
// and the test timed out.
func TestExportFullSnapshotDoesNotDeadlockWithConcurrentWriter(t *testing.T) {
	t.Setenv(EncryptionKeyEnv, "")
	st, err := NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	done := make(chan struct{})
	var wg sync.WaitGroup

	// Writer: repeatedly take the write lock so an export is very likely to collide
	// with a queued writer between its lock acquisitions.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
			}
			st.mu.Lock()
			st.mu.Unlock()
			time.Sleep(time.Millisecond)
		}
	}()

	exportDone := make(chan struct{})
	go func() {
		defer close(exportDone)
		for i := 0; i < 20; i++ {
			if _, err := st.ExportFullSnapshot(); err != nil {
				t.Errorf("export failed: %v", err)
				return
			}
		}
	}()

	select {
	case <-exportDone:
		close(done)
		wg.Wait()
	case <-time.After(20 * time.Second):
		close(done)
		t.Fatal("ExportFullSnapshot deadlocked against a concurrent writer")
	}
}

// The export must still include the user records. Reading the cached map directly
// instead of re-entering the lock must not drop anything.
func TestExportFullSnapshotIncludesUsers(t *testing.T) {
	t.Setenv(EncryptionKeyEnv, "")
	st, err := NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	if _, err := st.CreateUser("backup-admin", "admin@example.test", "correct-horse-battery-staple", "superadmin"); err != nil {
		t.Fatalf("create user: %v", err)
	}

	snap, err := st.ExportFullSnapshot()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(snap.Users) != 1 {
		t.Fatalf("expected 1 user in snapshot, got %d", len(snap.Users))
	}
	if snap.Users[0].Username != "backup-admin" {
		t.Errorf("unexpected username %q", snap.Users[0].Username)
	}
}

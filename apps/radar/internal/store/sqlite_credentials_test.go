package store

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/avatar-workshop/radar/internal/crypto"
	"github.com/avatar-workshop/radar/internal/model"
)

// AV-015 — router credentials must be encrypted with a per-installation key that is not
// stored inside the database (and therefore not inside database backups).

func testRouter(name string) model.RouterProfile {
	return model.RouterProfile{
		Name:            name,
		Vendor:          "mikrotik",
		Host:            "192.0.2.10",
		Protocol:        "http",
		Username:        "admin",
		PollIntervalSec: 60,
		Enabled:         true,
	}
}

func TestEncryptionKeyFileGeneratedBesideDatabase(t *testing.T) {
	t.Setenv(EncryptionKeyEnv, "")
	dbPath := filepath.Join(t.TempDir(), "radar.db")

	st, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	keyPath := dbPath + ".key"
	raw, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key file: %v", err)
	}
	key := strings.TrimSpace(string(raw))
	if key != st.encryptionKey {
		t.Fatalf("store did not use the generated key file")
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(keyPath)
		if err != nil {
			t.Fatalf("stat key file: %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("key file permissions = %o, want 600", perm)
		}
	}
}

func TestEncryptionKeyReusedAcrossReopen(t *testing.T) {
	t.Setenv(EncryptionKeyEnv, "")
	dbPath := filepath.Join(t.TempDir(), "radar.db")

	first, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("open first store: %v", err)
	}
	key := first.encryptionKey
	if _, err := first.UpsertRouter(withPassword(testRouter("core"), "hunter2-router")); err != nil {
		t.Fatalf("save router: %v", err)
	}
	first.Close()

	second, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer second.Close()

	if second.encryptionKey != key {
		t.Fatalf("reopen generated a different key")
	}
	stored, err := second.GetRouterWithCredentials("rtr-core")
	if err != nil || stored == nil {
		t.Fatalf("get router: %v (nil=%v)", err, stored == nil)
	}
	if stored.RuntimePassword != "hunter2-router" {
		t.Fatalf("decrypted password = %q", stored.RuntimePassword)
	}
}

func TestUpsertRouterEncryptsPasswordAtRest(t *testing.T) {
	t.Setenv(EncryptionKeyEnv, "")
	dbPath := filepath.Join(t.TempDir(), "radar.db")
	st, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	saved, err := st.UpsertRouter(withPassword(testRouter("core"), "hunter2-router"))
	if err != nil {
		t.Fatalf("save router: %v", err)
	}
	if saved.RuntimePassword != "" || saved.EncryptedPassword != "" {
		t.Fatalf("upsert response leaked credentials: %+v", saved)
	}

	var stored string
	if err := st.db.QueryRow(`SELECT encrypted_password FROM routers WHERE id = ?`, "rtr-core").Scan(&stored); err != nil {
		t.Fatalf("read ciphertext: %v", err)
	}
	if stored == "" {
		t.Fatal("password was not persisted")
	}
	if strings.Contains(stored, "hunter2-router") {
		t.Fatal("password persisted in plaintext")
	}

	got, err := st.GetRouterWithCredentials("rtr-core")
	if err != nil || got == nil {
		t.Fatalf("get router: %v", err)
	}
	if got.RuntimePassword != "hunter2-router" {
		t.Fatalf("round-trip password = %q", got.RuntimePassword)
	}

	for _, r := range st.ListRouters() {
		if r.EncryptedPassword != "" || r.RuntimePassword != "" {
			t.Fatalf("ListRouters exposed credentials for %s", r.ID)
		}
	}
}

func TestUpsertRouterWithoutPasswordPreservesCredential(t *testing.T) {
	t.Setenv(EncryptionKeyEnv, "")
	st, err := NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	saved, err := st.UpsertRouter(withPassword(testRouter("core"), "hunter2-router"))
	if err != nil {
		t.Fatalf("save router: %v", err)
	}

	update := saved
	update.Name = "core renamed"
	if _, err := st.UpsertRouter(update); err != nil {
		t.Fatalf("update router: %v", err)
	}

	got, err := st.GetRouterWithCredentials("rtr-core")
	if err != nil || got == nil {
		t.Fatalf("get router: %v", err)
	}
	if got.RuntimePassword != "hunter2-router" {
		t.Fatalf("editing metadata erased the stored credential")
	}
}

func TestLegacyCredentialReencryptedOnOpen(t *testing.T) {
	t.Setenv(EncryptionKeyEnv, "")
	dbPath := filepath.Join(t.TempDir(), "radar.db")

	st, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	legacy, err := crypto.Encrypt(legacyEncryptionKey, []byte("legacy-secret"))
	if err != nil {
		t.Fatalf("legacy encrypt: %v", err)
	}
	router := withPassword(testRouter("core"), "")
	router.ID = "rtr-core"
	router.EncryptedPassword = legacy
	if err := st.upsertRouterLocked(&router); err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}
	st.Close()

	reopened, err := NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()

	got, err := reopened.GetRouterWithCredentials("rtr-core")
	if err != nil || got == nil {
		t.Fatalf("get router: %v", err)
	}
	if got.RuntimePassword != "legacy-secret" {
		t.Fatalf("legacy credential not migrated: %q", got.RuntimePassword)
	}
	var stored string
	if err := reopened.db.QueryRow(`SELECT encrypted_password FROM routers WHERE id = ?`, "rtr-core").Scan(&stored); err != nil {
		t.Fatalf("read ciphertext: %v", err)
	}
	if _, err := crypto.Decrypt(legacyEncryptionKey, stored); err == nil {
		t.Fatal("stored credential still decrypts with the retired legacy key")
	}
}

func withPassword(profile model.RouterProfile, password string) model.RouterProfile {
	profile.RuntimePassword = password
	return profile
}

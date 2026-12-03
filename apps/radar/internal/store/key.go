package store

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// legacyEncryptionKey is the value earlier builds hard-coded. It is retained only to migrate
// already-encrypted router passwords to a per-installation key; it must never be used to
// encrypt new data.
const legacyEncryptionKey = "radar-default-encryption-key-change-in-production"

// EncryptionKeyEnv names the environment variable that overrides the key file.
const EncryptionKeyEnv = "RADAR_ENCRYPTION_KEY"

// resolveEncryptionKey returns the key used for router credential encryption.
//
// Order: RADAR_ENCRYPTION_KEY, then <database>.key beside the database, then a newly
// generated 256-bit key written to that file with owner-only permissions. The key file is
// deliberately separate from the database so a database backup never carries the key.
func resolveEncryptionKey(dbPath string) (key string, source string, err error) {
	if env := strings.TrimSpace(os.Getenv(EncryptionKeyEnv)); env != "" {
		return env, "environment (" + EncryptionKeyEnv + ")", nil
	}

	keyPath := dbPath + ".key"
	if dir := filepath.Dir(keyPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", "", fmt.Errorf("create key directory: %w", err)
		}
	}

	for attempt := 0; attempt < 3; attempt++ {
		existing, readErr := os.ReadFile(keyPath)
		if readErr == nil {
			if k := strings.TrimSpace(string(existing)); k != "" {
				return k, keyPath, nil
			}
			return "", "", fmt.Errorf("encryption key file %s is empty", keyPath)
		}
		if !errors.Is(readErr, os.ErrNotExist) {
			return "", "", fmt.Errorf("read encryption key: %w", readErr)
		}

		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			return "", "", fmt.Errorf("generate encryption key: %w", err)
		}
		k := base64.RawURLEncoding.EncodeToString(raw)

		f, openErr := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(openErr, fs.ErrExist) {
			// Another process won the race; read its key on the next pass.
			continue
		}
		if openErr != nil {
			return "", "", fmt.Errorf("create encryption key file: %w", openErr)
		}
		_, writeErr := f.WriteString(k + "\n")
		closeErr := f.Close()
		if writeErr != nil {
			return "", "", fmt.Errorf("write encryption key file: %w", writeErr)
		}
		if closeErr != nil {
			return "", "", fmt.Errorf("close encryption key file: %w", closeErr)
		}
		return k, keyPath, nil
	}

	return "", "", fmt.Errorf("could not create encryption key file %s after retries", keyPath)
}

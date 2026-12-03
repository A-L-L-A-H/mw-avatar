package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureDoctorOutput(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	fn()
	if err := w.Close(); err != nil {
		t.Fatalf("close stdout: %v", err)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("close pipe: %v", err)
	}
	return buf.String()
}

func TestDoctorReportsEncryptionKeySource(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "radar.db")
	t.Setenv("RADAR_ENCRYPTION_KEY", "test-env-key")

	out := captureDoctorOutput(t, func() {
		if err := runDoctor([]string{"--data", dbPath}); err != nil {
			t.Fatalf("runDoctor: %v", err)
		}
	})
	if !strings.Contains(out, "Credential encryption key:     environment (RADAR_ENCRYPTION_KEY)") {
		t.Fatalf("expected env key source in output, got:\n%s", out)
	}
	if strings.Contains(out, "RADAR_CREDENTIAL_KEY") || strings.Contains(out, "RADAR_SECRET_KEY") {
		t.Fatalf("doctor still reports legacy key env names:\n%s", out)
	}
}

func TestDoctorReportsKeyFileMode(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "radar.db")
	t.Setenv("RADAR_ENCRYPTION_KEY", "")

	out := captureDoctorOutput(t, func() {
		if err := runDoctor([]string{"--data", dbPath}); err != nil {
			t.Fatalf("runDoctor: %v", err)
		}
	})
	if !strings.Contains(out, "Credential encryption key:     key file: "+dbPath+".key") {
		t.Fatalf("expected key file source in output, got:\n%s", out)
	}
	if !strings.Contains(out, "Key file mode:") {
		t.Fatalf("expected key file mode in output, got:\n%s", out)
	}
}

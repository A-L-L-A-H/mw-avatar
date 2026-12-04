package scheduler

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRcloneTarget(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "s3", input: "s3://bucket/path/file.db", want: "s3:bucket/path/file.db"},
		{name: "gcs", input: "gs://bucket/path/file.db", want: "gcs:bucket/path/file.db"},
		{name: "rclone", input: "rclone:remote:path/file.db", want: "remote:path/file.db"},
		{name: "unsupported", input: "/tmp/file.db", wantErr: true},
		{name: "empty s3", input: "s3://", wantErr: true},
		{name: "empty rclone remote", input: "rclone:only", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := rcloneTarget(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("rcloneTarget(%q): %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("rcloneTarget(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestTransferOffsiteDisabledIsNoOp(t *testing.T) {
	if err := transferOffsite("backup.db", OffsiteConfig{}); err != nil {
		t.Fatalf("disabled transfer: %v", err)
	}
}

func TestTransferOffsiteUsesRcloneWithoutShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake executable test uses POSIX shell script")
	}
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	fake := filepath.Join(dir, "rclone")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$RADAR_TEST_RCLONE_ARGS\"\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("RADAR_TEST_RCLONE_ARGS", argsFile)

	source := filepath.Join(dir, "backup.db")
	if err := os.WriteFile(source, []byte("backup"), 0o600); err != nil {
		t.Fatal(err)
	}
	creds := filepath.Join(dir, "rclone.conf")
	if err := os.WriteFile(creds, []byte("[remote]\ntype = s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := transferOffsite(source, OffsiteConfig{
		Enabled:     true,
		Destination: "s3://bucket/path",
		CredsFile:   creds,
	})
	if err != nil {
		t.Fatalf("transferOffsite: %v", err)
	}
	data, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Split(strings.TrimSpace(string(data)), "\n")
	want := []string{"--config", creds, "copyto", source, "s3:bucket/path"}
	if len(args) != len(want) {
		t.Fatalf("rclone args = %#v, want %#v", args, want)
	}
	for i := range want {
		if args[i] != want[i] {
			t.Fatalf("rclone args = %#v, want %#v", args, want)
		}
	}
}

func TestTransferOffsiteRejectsMissingCredentials(t *testing.T) {
	err := transferOffsite("backup.db", OffsiteConfig{
		Enabled:     true,
		Destination: "rclone:remote:path",
		CredsFile:   filepath.Join(t.TempDir(), "missing.conf"),
	})
	if err == nil {
		t.Fatal("expected missing credentials error")
	}
	if !strings.Contains(err.Error(), "credentials file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTransferOffsiteDoesNotLeakRcloneOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake executable test uses POSIX shell script")
	}
	dir := t.TempDir()
	fake := filepath.Join(dir, "rclone")
	script := "#!/bin/sh\necho 'https://secret.example/signed-token'\nexit 1\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	err := transferOffsite("backup.db", OffsiteConfig{Enabled: true, Destination: "rclone:remote:path"})
	if err == nil {
		t.Fatal("expected transfer error")
	}
	if strings.Contains(err.Error(), "secret.example") || strings.Contains(err.Error(), "signed-token") {
		t.Fatalf("error leaked rclone output: %v", err)
	}
	if !errors.Is(err, err) {
		t.Fatal("unreachable")
	}
}

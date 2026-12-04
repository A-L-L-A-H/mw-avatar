package scheduler

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// OffsiteConfig controls optional offsite backup transfer through rclone.
type OffsiteConfig struct {
	Enabled     bool
	Destination string
	CredsFile   string
}

// LoadOffsiteConfigFromEnv loads the optional offsite backup configuration.
func LoadOffsiteConfigFromEnv() OffsiteConfig {
	enabled := strings.ToLower(strings.TrimSpace(os.Getenv("RADAR_BACKUP_OFFSITE_ENABLED")))
	return OffsiteConfig{
		Enabled:     enabled == "true" || enabled == "1" || enabled == "yes",
		Destination: strings.TrimSpace(os.Getenv("RADAR_BACKUP_OFFSITE_DEST")),
		CredsFile:   strings.TrimSpace(os.Getenv("RADAR_BACKUP_OFFSITE_CREDS_FILE")),
	}
}

// rcloneTarget converts the supported destination forms into an rclone remote target.
// rclone:remote:path is passed through; s3:// and gs:// are mapped to their
// corresponding rclone backends without invoking a shell.
func rcloneTarget(destination string) (string, error) {
	destination = strings.TrimSpace(destination)
	switch {
	case strings.HasPrefix(destination, "s3://"):
		remote := strings.TrimPrefix(destination, "s3://")
		if remote == "" {
			return "", errors.New("offsite backup destination has no S3 bucket")
		}
		return "s3:" + remote, nil
	case strings.HasPrefix(destination, "gs://"):
		remote := strings.TrimPrefix(destination, "gs://")
		if remote == "" {
			return "", errors.New("offsite backup destination has no GCS bucket")
		}
		return "gcs:" + remote, nil
	case strings.HasPrefix(destination, "rclone:"):
		remote := strings.TrimPrefix(destination, "rclone:")
		if remote == "" || !strings.Contains(remote, ":") {
			return "", errors.New("offsite backup destination must be rclone:remote:path")
		}
		return remote, nil
	default:
		return "", errors.New("offsite backup destination must use s3://, gs://, or rclone:remote:path")
	}
}

// TransferOffsite copies path to the configured offsite destination using rclone.
// It is intentionally a no-op unless offsite transfer is explicitly enabled.
func TransferOffsite(path string) error {
	return transferOffsite(path, LoadOffsiteConfigFromEnv())
}

func transferOffsite(path string, cfg OffsiteConfig) error {
	if !cfg.Enabled {
		return nil
	}
	if strings.TrimSpace(path) == "" {
		return errors.New("offsite backup source path is empty")
	}
	target, err := rcloneTarget(cfg.Destination)
	if err != nil {
		return err
	}

	args := []string{"copyto", path, target}
	if cfg.CredsFile != "" {
		info, statErr := os.Stat(cfg.CredsFile)
		if statErr != nil {
			return fmt.Errorf("read rclone credentials file: %w", statErr)
		}
		if !info.Mode().IsRegular() {
			return errors.New("rclone credentials path is not a regular file")
		}
		args = append([]string{"--config", cfg.CredsFile}, args...)
	}

	cmd := exec.Command("rclone", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Do not echo command output: rclone may include signed URLs or remote paths.
		return fmt.Errorf("rclone offsite backup failed: %w", err)
	}
	_ = output
	return nil
}

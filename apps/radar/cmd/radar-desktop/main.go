//go:build windows

package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"io"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	winoptions "github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/avatar-workshop/radar/internal/model"
)

const (
	defaultListenAddr = "127.0.0.1:8787"
)

//go:embed all:frontend/dist
var frontendAssets embed.FS

func main() {
	app := NewApp()
	err := wails.Run(&options.App{
		Title:             "RADAR Desktop",
		Width:             1120,
		Height:            760,
		MinWidth:          900,
		MinHeight:         600,
		BackgroundColour:  &options.RGBA{R: 17, G: 18, B: 20, A: 1},
		AssetServer: &assetserver.Options{
			Assets: frontendAssets,
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &winoptions.Options{
			WebviewIsTransparent:              false,
			BackdropType:                      winoptions.Mica,
			DisableFramelessWindowDecorations: false,
		},
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "radar-desktop error: %v\n", err)
		os.Exit(1)
	}
}

type App struct {
	ctx           context.Context
	daemonCmd     *exec.Cmd
	daemonDataDir string
	daemonDataFile string
	listenAddr    string
	sessionSecret string
}

func NewApp() *App {
	return &App{
		listenAddr: defaultListenAddr,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize data directory
	dataDir, err := a.getDataDir()
	if err != nil {
		runtime.LogErrorf(a.ctx, "Failed to get data directory: %v", err)
		return
	}
	a.daemonDataDir = dataDir
	a.daemonDataFile = filepath.Join(dataDir, "radar.db")

	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		runtime.LogErrorf(a.ctx, "Failed to create data directory: %v", err)
		return
	}

	// Load or create session secret
	secretPath := filepath.Join(dataDir, "session-secret.txt")
	a.sessionSecret, err = a.loadOrCreateSessionSecret(secretPath)
	if err != nil {
		runtime.LogErrorf(a.ctx, "Failed to load session secret: %v", err)
		return
	}

	// Start embedded RADAR daemon
	if err := a.startDaemon(); err != nil {
		runtime.LogErrorf(a.ctx, "Failed to start RADAR daemon: %v", err)
	}
}

func (a *App) shutdown(ctx context.Context) {
	if a.daemonCmd != nil && a.daemonCmd.Process != nil {
		runtime.LogInfo(a.ctx, "Stopping RADAR daemon...")
		_ = a.daemonCmd.Process.Kill()
	}
}

func (a *App) getDataDir() (string, error) {
	if p := strings.TrimSpace(os.Getenv("RADAR_STATE_DIR")); p != "" {
		return filepath.Abs(p)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "RADAR"), nil
}

func (a *App) loadOrCreateSessionSecret(path string) (string, error) {
	if raw, err := os.ReadFile(path); err == nil {
		if v := strings.TrimSpace(string(raw)); v != "" {
			return v, nil
		}
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	v := base64.RawStdEncoding.EncodeToString(buf)
	if err := os.WriteFile(path, []byte(v), 0o600); err != nil {
		return "", err
	}
	return v, nil
}

func (a *App) startDaemon() error {
	radarBin, err := a.findRadarBinary()
	if err != nil {
		return fmt.Errorf("radar binary not found: %w", err)
	}

	// Check if daemon is already healthy
	if a.daemonHealthy() {
		runtime.LogInfo(a.ctx, "RADAR daemon already running")
		return nil
	}

	a.daemonCmd = exec.Command(radarBin, "serve",
		"--addr", a.listenAddr,
		"--data", a.daemonDataFile,
		"--seed",
	)
	a.daemonCmd.Env = append(os.Environ(),
		"RADAR_SESSION_SECRET="+a.sessionSecret,
	)

	stdout, err := a.daemonCmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := a.daemonCmd.StderrPipe()
	if err != nil {
		return err
	}

	if err := a.daemonCmd.Start(); err != nil {
		return fmt.Errorf("start radar daemon: %w", err)
	}

	// Monitor daemon output
	go a.monitorDaemonOutput(stdout, "stdout")
	go a.monitorDaemonOutput(stderr, "stderr")

	// Wait for daemon to be healthy
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if a.daemonHealthy() {
			runtime.LogInfo(a.ctx, "RADAR daemon started successfully")
			// Emit event to frontend
			runtime.EventsEmit(a.ctx, "daemon:ready", map[string]string{
				"url": "http://" + a.listenAddr,
			})
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}

	_ = a.daemonCmd.Process.Kill()
	return errors.New("RADAR daemon failed to start within 15 seconds")
}

func (a *App) monitorDaemonOutput(pipe io.Reader, label string) {
	buf := make([]byte, 1024)
	for {
		n, err := pipe.Read(buf)
		if n > 0 {
			output := strings.TrimSpace(string(buf[:n]))
			if output != "" {
				runtime.LogInfof(a.ctx, "daemon[%s]: %s", label, output)
			}
		}
		if err != nil {
			break
		}
	}
}

func (a *App) daemonHealthy() bool {
	client := &http.Client{Timeout: 1 * time.Second}
	res, err := client.Get("http://" + a.listenAddr + "/api/v1/health")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusOK
}

// GetAppInfo returns application metadata for the frontend
func (a *App) GetAppInfo() map[string]string {
	return map[string]string{
		"version":   model.Version,
		"engine":    "RADAR",
		"dataDir":   a.daemonDataDir,
		"dataFile":  a.daemonDataFile,
		"listenAddr": a.listenAddr,
	}
}

// OpenDataDir opens the data directory in file explorer
func (a *App) OpenDataDir() error {
	if a.daemonDataDir == "" {
		dir, err := a.getDataDir()
		if err != nil {
			return err
		}
		a.daemonDataDir = dir
	}
	return exec.Command("explorer", a.daemonDataDir).Start()
}

// BackupDatabase creates a backup of the SQLite database
func (a *App) BackupDatabase(outputPath string) error {
	if a.daemonDataFile == "" {
		return errors.New("database not initialized")
	}

	radarBin, err := a.findRadarBinary()
	if err != nil {
		return err
	}

	cmd := exec.Command(radarBin, "backup",
		"--data", a.daemonDataFile,
		"--output", outputPath,
	)
	cmd.Env = append(os.Environ(),
		"RADAR_SESSION_SECRET="+a.sessionSecret,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("backup failed: %w\n%s", err, output)
	}
	return nil
}

// RestoreDatabase restores the SQLite database from a backup
func (a *App) RestoreDatabase(inputPath string) error {
	if a.daemonDataFile == "" {
		return errors.New("database not initialized")
	}

	radarBin, err := a.findRadarBinary()
	if err != nil {
		return err
	}

	cmd := exec.Command(radarBin, "restore",
		"--data", a.daemonDataFile,
		"--input", inputPath,
	)
	cmd.Env = append(os.Environ(),
		"RADAR_SESSION_SECRET="+a.sessionSecret,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("restore failed: %w\n%s", err, output)
	}

	// Restart daemon to pick up restored data
	_ = a.daemonCmd.Process.Kill()
	time.Sleep(500 * time.Millisecond)
	return a.startDaemon()
}

func (a *App) findRadarBinary() (string, error) {
	// Check explicit env var first
	if p := strings.TrimSpace(os.Getenv("RADAR_BIN")); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}

	// Check relative to current executable
	exe, err := os.Executable()
	if err == nil {
		candidates := []string{
			filepath.Join(filepath.Dir(exe), "radar.exe"),
			filepath.Join(filepath.Dir(exe), "radar"),
		}
		for _, p := range candidates {
			if abs, err := filepath.Abs(p); err == nil {
				if _, err := os.Stat(abs); err == nil {
					return abs, nil
				}
			}
		}
	}

	// Check common locations
	cwd, _ := os.Getwd()
	candidates := []string{
		filepath.Join(cwd, "bin", "radar.exe"),
		filepath.Join(cwd, "bin", "radar"),
		filepath.Join(cwd, "radar.exe"),
		filepath.Join(cwd, "radar"),
		filepath.Join(cwd, "..", "radar", "bin", "radar.exe"),
		filepath.Join(cwd, "..", "radar", "bin", "radar"),
		filepath.Join(cwd, "..", "apps", "radar", "bin", "radar.exe"),
		filepath.Join(cwd, "..", "apps", "radar", "bin", "radar"),
	}

	for _, p := range candidates {
		if abs, err := filepath.Abs(p); err == nil {
			if _, err := os.Stat(abs); err == nil {
				return abs, nil
			}
		}
	}

	// Last resort: check if radar is in PATH
	if path, err := exec.LookPath("radar"); err == nil {
		return path, nil
	}
	if path, err := exec.LookPath("radar.exe"); err == nil {
		return path, nil
	}

	return "", errors.New("radar binary not found. Build the radar CLI first or set RADAR_BIN environment variable")
}
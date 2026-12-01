//go:build windows

package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	webview2 "github.com/jchv/go-webview2"
)

const (
	listenAddr = "127.0.0.1:8787"
	appURL     = "http://" + listenAddr + "/"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "radar-desktop: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	radarBin, err := findRadarBinary()
	if err != nil {
		return err
	}

	stateDir, err := radarStateDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}

	secret, err := loadOrCreateSessionSecret(filepath.Join(stateDir, "session-secret.txt"))
	if err != nil {
		return err
	}
	dataFile := filepath.Join(stateDir, "radar-state.json")

	stop, err := ensureDaemon(radarBin, dataFile, secret)
	if err != nil {
		return err
	}
	defer stop()

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  filepath.Join(stateDir, "webview-data"),
		WindowOptions: webview2.WindowOptions{
			Title:  "RADAR Desktop",
			Width:  1120,
			Height: 760,
			Center: true,
		},
	})
	if w == nil {
		return errors.New("WebView2 gagal dimuat. Pastikan Windows 10/11 dengan WebView2 Runtime terpasang")
	}
	defer w.Destroy()
	w.SetSize(1120, 760, webview2.HintNone)
	w.Navigate(appURL)
	w.Run()
	return nil
}

func findRadarBinary() (string, error) {
	if p := strings.TrimSpace(os.Getenv("RADAR_BIN")); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	candidates := []string{
		filepath.Join(filepath.Dir(exe), "radar.exe"),
		filepath.Join(filepath.Dir(exe), "..", "radar", "bin", "radar.exe"),
		filepath.Join(filepath.Dir(exe), "..", "apps", "radar", "bin", "radar.exe"),
	}
	for _, p := range candidates {
		if abs, err := filepath.Abs(p); err == nil {
			if _, err := os.Stat(abs); err == nil {
				return abs, nil
			}
		}
	}
	if p, ok := findRadarFromWorkdir(); ok {
		return p, nil
	}
	return "", errors.New("radar.exe tidak ditemukan di sekitar radar-desktop.exe")
}

func findRadarFromWorkdir() (string, bool) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for i := 0; i < 8; i++ {
		candidates := []string{
			filepath.Join(cwd, "bin", "radar.exe"),
			filepath.Join(cwd, "radar", "bin", "radar.exe"),
			filepath.Join(cwd, "apps", "radar", "bin", "radar.exe"),
		}
		for _, p := range candidates {
			if abs, err := filepath.Abs(p); err == nil {
				if _, err := os.Stat(abs); err == nil {
					return abs, true
				}
			}
		}
		parent := filepath.Dir(cwd)
		if parent == cwd {
			break
		}
		cwd = parent
	}
	return "", false
}

func radarStateDir() (string, error) {
	if p := strings.TrimSpace(os.Getenv("RADAR_STATE_DIR")); p != "" {
		return filepath.Abs(p)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "RADAR"), nil
}

func loadOrCreateSessionSecret(path string) (string, error) {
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

func ensureDaemon(radarBin, dataFile, secret string) (func(), error) {
	if daemonHealthy() {
		return func() {}, nil
	}

	cmd := exec.Command(radarBin, "serve",
		"--addr", listenAddr,
		"--data", dataFile,
		"--seed",
	)
	cmd.Env = append(os.Environ(),
		"RADAR_SESSION_SECRET="+secret,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start radar daemon: %w", err)
	}

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if daemonHealthy() {
			return func() { _ = cmd.Process.Kill() }, nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	return nil, errors.New("radar daemon tidak merespons setelah 10 detik")
}

func daemonHealthy() bool {
	client := &http.Client{Timeout: 1 * time.Second}
	res, err := client.Get(appURL + "api/v1/health")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusOK
}

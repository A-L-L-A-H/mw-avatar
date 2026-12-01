package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/avatar-workshop/radar/internal/classifier"
	"github.com/avatar-workshop/radar/internal/engine"
	"github.com/avatar-workshop/radar/internal/mikrotik"
	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/router"
	"github.com/avatar-workshop/radar/internal/server"
	"github.com/avatar-workshop/radar/internal/store"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "serve":
		err = runServe(os.Args[2:])
	case "setup":
		err = runSetup(os.Args[2:])
	case "reset-password":
		err = runResetPassword(os.Args[2:])
	case "analyze":
		err = runAnalyze(os.Args[2:])
	case "classify":
		err = runClassify(os.Args[2:])
	case "report":
		err = runReport(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("radar %s (AVATAR Independent Systems Workshop)\n", model.Version)
		return
	case "help", "-h", "--help":
		printUsage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "radar error: %v\n", err)
		os.Exit(1)
	}
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	defaultAddr := os.Getenv("RADAR_LISTEN_ADDR")
	if defaultAddr == "" {
		defaultAddr = "127.0.0.1:8787"
	}
	defaultData := os.Getenv("RADAR_DATA_FILE")

	addr := fs.String("addr", defaultAddr, "HTTP listen address (defaults to loopback 127.0.0.1:8787)")
	dataFile := fs.String("data", defaultData, "optional local JSON persistence file path")
	seed := fs.Bool("seed", true, "seed deterministic MikroTik workshop data when store is empty")
	if err := fs.Parse(args); err != nil {
		return err
	}

	st, err := store.New(*dataFile, *seed)
	if err != nil {
		return err
	}

	// Optional one-shot MikroTik RouterOS pull when configured via environment variables.
	if routerURL := strings.TrimSpace(os.Getenv("RADAR_MIKROTIK_URL")); routerURL != "" {
		client, err := mikrotik.NewClient(mikrotik.ClientConfig{
			BaseURL:  routerURL,
			Username: os.Getenv("RADAR_MIKROTIK_USER"),
			Password: os.Getenv("RADAR_MIKROTIK_PASSWORD"),
			Timeout:  8 * time.Second,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "mikrotik collector skipped: %v\n", err)
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			if leases, err := client.FetchDHCPLeases(ctx); err == nil {
				st.UpsertDevices(leases)
			}
			if dnsObs, err := client.FetchDNSCache(ctx, "mikrotik-rest"); err == nil {
				st.AddObservations(dnsObs)
			}
			cancel()
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start periodic collector loop for persisted enabled routers (cleanly stops on ctx cancel).
	pollSeconds := 60
	if rawPoll := strings.TrimSpace(os.Getenv("RADAR_POLL_INTERVAL_SECONDS")); rawPoll != "" {
		if parsed, err := strconv.Atoi(rawPoll); err == nil && parsed >= 10 && parsed <= 3600 {
			pollSeconds = parsed
		}
	}
	go startRouterPoller(ctx, st, time.Duration(pollSeconds)*time.Second)

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           server.NewHandler(st),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	setupState, hasSuperuser, _ := st.SetupStatus()
	errCh := make(chan error, 1)
	go func() {
		mode := "onboarding-pending"
		if hasSuperuser {
			mode = "auth-protected"
		} else if setupState.LegacyDetected {
			mode = "legacy-state-preserved"
		}
		fmt.Printf("RADAR v%s listening on http://%s (offline-first, %s)\n", model.Version, *addr, mode)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	}
}

func startRouterPoller(ctx context.Context, st *store.MemoryStore, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for _, profile := range st.ListRouters() {
				if !profile.Enabled {
					continue
				}
				col, err := router.NewCollector(profile, "")
				if err != nil {
					_ = st.UpdateRouterHealth(profile.ID, false, err.Error(), time.Now().UTC())
					continue
				}
				pollCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
				devices, obs, err := col.Collect(pollCtx)
				cancel()
				if err != nil {
					_ = st.UpdateRouterHealth(profile.ID, false, err.Error(), time.Now().UTC())
					continue
				}
				if len(devices) > 0 {
					st.UpsertDevices(devices)
				}
				if len(obs) > 0 {
					st.AddObservations(obs)
				}
				_ = st.UpdateRouterHealth(
					profile.ID,
					true,
					fmt.Sprintf("collected %d devices, %d observations", len(devices), len(obs)),
					time.Now().UTC(),
				)
			}
		}
	}
}

func runSetup(args []string) error {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("RADAR_DATA_FILE"), "local RADAR JSON state file (required)")
	username := fs.String("username", "", "initial superuser username (3-64 chars)")
	email := fs.String("email", "", "optional superuser email")
	password := fs.String("password", "", "initial superuser password (min 10 chars; or set RADAR_SETUP_PASSWORD)")
	routerName := fs.String("router-name", "", "optional initial MikroTik router name")
	routerHost := fs.String("router-host", "", "optional initial MikroTik router IP or hostname")
	routerPort := fs.Int("router-port", 80, "optional router REST port")
	routerProtocol := fs.String("router-protocol", "http", "optional router protocol (http or https)")
	routerUser := fs.String("router-user", "", "optional router username")
	routerPassEnv := fs.String("router-pass-env", "RADAR_MIKROTIK_PASSWORD", "env var holding router password")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*dataFile) == "" {
		return errors.New("--data is required to persist initial superuser setup")
	}
	pwd := *password
	if pwd == "" {
		pwd = os.Getenv("RADAR_SETUP_PASSWORD")
	}

	st, err := store.New(*dataFile, false)
	if err != nil {
		return err
	}
	var initialRouter *model.RouterProfile
	if strings.TrimSpace(*routerHost) != "" {
		name := strings.TrimSpace(*routerName)
		if name == "" {
			name = "mikrotik-primary"
		}
		initialRouter = &model.RouterProfile{
			Name:            name,
			Vendor:          "mikrotik",
			Host:            strings.TrimSpace(*routerHost),
			Protocol:        strings.TrimSpace(*routerProtocol),
			Port:            *routerPort,
			Username:        strings.TrimSpace(*routerUser),
			PasswordEnvVar:  strings.TrimSpace(*routerPassEnv),
			PollIntervalSec: 60,
			Enabled:         true,
		}
	}
	if err := st.CompleteSetup(*username, *email, pwd, initialRouter); err != nil {
		return err
	}
	fmt.Printf("RADAR setup completed for superuser %q (environment monitoring enabled, persisted to %s)\n", strings.TrimSpace(*username), *dataFile)
	return nil
}

func runResetPassword(args []string) error {
	fs := flag.NewFlagSet("reset-password", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("RADAR_DATA_FILE"), "local RADAR JSON state file (required)")
	username := fs.String("username", "", "superuser username (optional when updating existing)")
	password := fs.String("password", "", "new superuser password (min 10 chars; or set RADAR_RESET_PASSWORD)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*dataFile) == "" {
		return errors.New("--data is required for password recovery")
	}
	pwd := *password
	if pwd == "" {
		pwd = os.Getenv("RADAR_RESET_PASSWORD")
	}
	st, err := store.New(*dataFile, false)
	if err != nil {
		return err
	}
	if err := st.ResetSuperuserPassword(*username, pwd); err != nil {
		return err
	}
	fmt.Printf("RADAR superuser password updated safely in %s\n", *dataFile)
	return nil
}

func runAnalyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	filePath := fs.String("file", "", "path to MikroTik syslog/DNS/CSV file (or '-' for stdin)")
	routerLabel := fs.String("router", "mikrotik-cli", "router label for parsed signals")
	format := fs.String("format", "markdown", "output format: markdown, json, or csv")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*filePath) == "" {
		return errors.New("--file is required (pass '-' to read from stdin)")
	}

	var raw []byte
	var err error
	if *filePath == "-" {
		raw, err = io.ReadAll(io.LimitReader(os.Stdin, 4<<20))
	} else {
		raw, err = os.ReadFile(*filePath)
	}
	if err != nil {
		return err
	}

	batch := mikrotik.ParseLines(string(raw), *routerLabel, time.Now().UTC())
	st, err := store.New("", false)
	if err != nil {
		return err
	}
	st.UpsertDevices(batch.Devices)
	st.AddObservations(batch.Observations)

	devices, obs := st.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())
	out, _, err := engine.FormatReport(overview, *format)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

func runClassify(args []string) error {
	if len(args) == 0 {
		return errors.New("provide one or more domains to classify")
	}
	results := make([]model.ClassificationResult, 0, len(args))
	for _, domain := range args {
		results = append(results, classifier.Classify(domain))
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(results)
}

func runReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("RADAR_DATA_FILE"), "local RADAR JSON state file")
	format := fs.String("format", "markdown", "output format: markdown, json, or csv")
	seed := fs.Bool("seed", true, "fall back to demo seed data if no state file exists")
	if err := fs.Parse(args); err != nil {
		return err
	}

	st, err := store.New(*dataFile, *seed)
	if err != nil {
		return err
	}
	devices, obs := st.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())
	out, _, err := engine.FormatReport(overview, *format)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

func printUsage() {
	fmt.Println(`RADAR — MikroTik-First Network Analytics Engine (Go)

Usage:
  radar serve          [--addr 127.0.0.1:8787] [--data ./data/radar-state.json] [--seed=true]
  radar setup          --data ./data/radar-state.json --username <name> [--router-host 192.168.88.1]
  radar reset-password --data ./data/radar-state.json [--username <name>]
  radar analyze        --file <path|-> [--router mikrotik-cli] [--format markdown|json|csv]
  radar classify       <domain> [domain...]
  radar report         [--data ./data/radar-state.json] [--format markdown|json|csv]
  radar version`)
}

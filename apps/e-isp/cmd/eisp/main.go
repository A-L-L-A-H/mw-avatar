package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/avatar-workshop/e-isp/internal/eisp"
	"github.com/avatar-workshop/e-isp/internal/radarclient"
	"github.com/avatar-workshop/e-isp/internal/server"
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
	case "sync":
		err = runSync(os.Args[2:])
	case "bill":
		err = runBill(os.Args[2:])
	case "scheduler":
		err = runScheduler(os.Args[2:])
	case "isolate-overdue":
		err = runIsolateOverdue(os.Args[2:])
	case "script":
		err = runScript(os.Args[2:])
	case "status":
		err = runStatus(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("e-isp %s (AVATAR Portable ISP Billing · Powered by RADAR)\n", eisp.Version)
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
		fmt.Fprintf(os.Stderr, "e-isp error: %v\n", err)
		os.Exit(1)
	}
}

func defaultEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", defaultEnv("EISP_LISTEN_ADDR", "127.0.0.1:8788"), "HTTP listen address (defaults to 127.0.0.1:8788)")
	dataFile := fs.String("data", os.Getenv("EISP_DATA_FILE"), "portable E-ISP JSON ledger file")
	radarURL := fs.String("radar", defaultEnv("EISP_RADAR_URL", defaultEnv("RADAR_API_URL", "http://127.0.0.1:8787")), "upstream RADAR HTTP API URL")
	radarFile := fs.String("radar-data", os.Getenv("RADAR_DATA_FILE"), "optional offline RADAR JSON state file")
	seed := fs.Bool("seed", true, "seed portable workshop sample data when ledger is empty")
	if err := fs.Parse(args); err != nil {
		return err
	}

	ledger, err := eisp.NewLedger(*dataFile, *seed)
	if err != nil {
		return err
	}
	rc := radarclient.New(*radarURL, os.Getenv("EISP_RADAR_TOKEN"), *radarFile)
	handler := server.NewHandler(ledger, rc, os.Getenv("EISP_API_TOKEN"), []byte(os.Getenv(eisp.NotificationTokenKeyEnv)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("E-ISP v%s listening on http://%s (portable, requires RADAR at %s)\n", eisp.Version, *addr, *radarURL)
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

func runSync(args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("EISP_DATA_FILE"), "portable E-ISP JSON ledger file")
	radarURL := fs.String("radar", defaultEnv("EISP_RADAR_URL", "http://127.0.0.1:8787"), "upstream RADAR HTTP API URL")
	radarFile := fs.String("radar-data", os.Getenv("RADAR_DATA_FILE"), "optional offline RADAR JSON state file")
	if err := fs.Parse(args); err != nil {
		return err
	}

	ledger, err := eisp.NewLedger(*dataFile, true)
	if err != nil {
		return err
	}
	rc := radarclient.New(*radarURL, os.Getenv("EISP_RADAR_TOKEN"), *radarFile)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var routers []radarclient.RouterProfile
	var devices []radarclient.Device
	if disc, err := rc.FetchDiscovery(ctx); err == nil {
		routers = disc.Routers
		devices = disc.Devices
	}
	added, snap := ledger.SyncFromRadar(routers, devices, time.Now().UTC())
	fmt.Printf("E-ISP synced %d new subscriber(s) from RADAR (%d routers, %d total subscribers)\n",
		added, snap.Summary.RouterCount, snap.Summary.SubscriberCount)
	return nil
}

func runScheduler(args []string) error {
	fs := flag.NewFlagSet("scheduler", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("EISP_DATA_FILE"), "portable E-ISP JSON ledger file")
	period := fs.String("period", "", "billing period YYYY-MM (defaults to current month)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	key := []byte(os.Getenv(eisp.NotificationTokenKeyEnv))
	if len(key) < 32 {
		return eisp.ErrNotificationTokenKeyRequired
	}
	ledger, err := eisp.NewLedger(*dataFile, true)
	if err != nil {
		return err
	}
	run, err := ledger.RunScheduler(*period, time.Now().UTC(), key)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(run)
}

func runBill(args []string) error {
	fs := flag.NewFlagSet("bill", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("EISP_DATA_FILE"), "portable E-ISP JSON ledger file")
	period := fs.String("period", "", "billing period YYYY-MM (defaults to current month)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ledger, err := eisp.NewLedger(*dataFile, true)
	if err != nil {
		return err
	}
	created, snap := ledger.GenerateCycleInvoices(*period, time.Now().UTC())
	fmt.Printf("E-ISP issued %d invoice(s) for period %s (outstanding: Rp %d)\n",
		created, snap.Period, snap.Summary.OutstandingIDR)
	return nil
}

func runIsolateOverdue(args []string) error {
	fs := flag.NewFlagSet("isolate-overdue", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("EISP_DATA_FILE"), "portable E-ISP JSON ledger file")
	executeNow := fs.Bool("execute", false, "mark RouterOS jobs as executed immediately")
	dryRun := fs.Bool("dry-run", false, "preview affected subscribers, snapshot token, and rollback script without mutating state")
	confirmToken := fs.String("confirm-token", "", "optional batchSnapshotToken from --dry-run to guard against stale state")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ledger, err := eisp.NewLedger(*dataFile, true)
	if err != nil {
		return err
	}
	if *dryRun {
		preview, _ := ledger.PreviewIsolateOverdue(time.Now().UTC())
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(preview)
	}
	res, err := ledger.IsolateOverdueBatchSafe(*executeNow, *confirmToken, time.Now().UTC())
	if err != nil {
		return err
	}
	fmt.Printf("E-ISP queued %d overdue isolation job(s) (executed=%v, token=%s)\n", res.Count, *executeNow, res.BatchSnapshotToken)
	return nil
}

func runScript(args []string) error {
	fs := flag.NewFlagSet("script", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("EISP_DATA_FILE"), "portable E-ISP JSON ledger file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ledger, err := eisp.NewLedger(*dataFile, true)
	if err != nil {
		return err
	}
	fmt.Println(ledger.ExportRouterOSScript(time.Now().UTC()))
	return nil
}

func runStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("EISP_DATA_FILE"), "portable E-ISP JSON ledger file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ledger, err := eisp.NewLedger(*dataFile, true)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(ledger.Snapshot(time.Now().UTC()))
}

func printUsage() {
	fmt.Println(`E-ISP — Portable ISP & RT/RW Net Billing Engine (Go · Powered by RADAR)

Usage:
  eisp serve           [--addr 127.0.0.1:8788] [--radar http://127.0.0.1:8787] [--data ./data/eisp-ledger.json]
  eisp sync            [--radar http://127.0.0.1:8787] [--radar-data ./data/radar-state.json] [--data ./data/eisp-ledger.json]
  eisp bill            [--period YYYY-MM] [--data ./data/eisp-ledger.json]
  eisp scheduler       [--period YYYY-MM] [--data ./data/eisp-ledger.json]
  eisp isolate-overdue [--dry-run] [--confirm-token TOKEN] [--execute] [--data ./data/eisp-ledger.json]
  eisp script          [--data ./data/eisp-ledger.json]
  eisp status          [--data ./data/eisp-ledger.json]
  eisp version`)
}

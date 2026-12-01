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
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/avatar-workshop/calo/internal/ratelimit"
	"github.com/avatar-workshop/calo/internal/registry"
	"github.com/avatar-workshop/calo/internal/router"
	"github.com/avatar-workshop/calo/internal/server"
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
	case "models":
		err = runModels()
	case "keys":
		err = runKeys()
	case "version", "-v", "--version":
		fmt.Printf("calo %s (AVATAR Public AI Gateway & Absurd Model Router · 06°S)\n", registry.Version)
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
		fmt.Fprintf(os.Stderr, "calo error: %v\n", err)
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", envOr("CALO_LISTEN_ADDR", "127.0.0.1:8789"), "HTTP listen address (defaults to 127.0.0.1:8789)")
	rpm := fs.Int("rpm", envIntOr("CALO_RPM_LIMIT", 6), "fair public requests per minute per guest key")
	daily := fs.Int("daily", envIntOr("CALO_DAILY_LIMIT", 30), "fair public requests per day per guest key")
	if err := fs.Parse(args); err != nil {
		return err
	}

	limiter := ratelimit.New(*rpm, *daily)
	engine := router.New(limiter, os.Getenv("GEMINI_API_KEY"))
	handler := server.NewHandler(engine)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		mode := "routing-simulator"
		if engine.HasLiveUpstream() {
			mode = "live-gemini"
		}
		fmt.Printf("CALO v%s listening on http://%s (mode=%s, rpm=%d, daily=%d)\n", registry.Version, *addr, mode, *rpm, *daily)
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

func runModels() error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(registry.DefaultAliases())
}

func runKeys() error {
	limiter := ratelimit.New(6, 30)
	snap := limiter.MintGuestKey(time.Now().UTC())
	fmt.Printf("Guest Key: %s (limit: %d RPM / %d per day)\n", snap.Key, snap.RpmLimit, snap.DailyLimit)
	return nil
}

func printUsage() {
	fmt.Println(`CALO — AVATAR Public AI Gateway & Absurd Model Router (Go)

Usage:
  calo serve   [--addr 127.0.0.1:8789] [--rpm 6] [--daily 30]
  calo models  List the 5 absurd tongkrongan model aliases
  calo keys    Mint a sample guest key
  calo version`)
}

// Package main - diagnostic command for RADAR daemon
package main

import (
	"errors"
	"flag"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
)

// runDoctor prints diagnostic information about the running instance.
func runDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	dataFile := fs.String("data", "", "SQLite database file path (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*dataFile) == "" {
		return errors.New("--data is required")
	}

	st, err := store.NewSQLiteStore(*dataFile, false)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer st.Close()

	// 1. App version
	fmt.Println("=== RADAR Doctor ===")
	fmt.Printf("App version: %s\n", model.Version)
	fmt.Printf("Go version:  %s\n", runtime.Version())
	fmt.Printf("OS/Arch:     %s/%s\n", runtime.GOOS, runtime.GOARCH)

	// 2. Database file
	fmt.Println("\n--- Database ---")
	fmt.Printf("DB file:       %s\n", st.DataFile())

	// 3. Setup / superuser
	setupState, hasSuperuser, _ := st.SetupStatus()
	fmt.Println("\n--- Setup ---")
	fmt.Printf("Bootstrap:     %s\n", map[bool]string{true: "completed", false: "pending"}[setupState.Completed])
	fmt.Printf("Super admin:   %s\n", map[bool]string{true: "exists", false: "not configured"}[hasSuperuser])
	if hasSuperuser {
		if su, _ := st.GetUserByUsername("superadmin"); su != nil {
			fmt.Printf("  username:    %s\n", su.Username)
			fmt.Printf("  role:        %s\n", su.Role)
		}
	}

	// 4. Routers
	routers := st.ListRouters()
	fmt.Println("\n--- Routers ---")
	if len(routers) == 0 {
		fmt.Println("  (none configured)")
	} else {
		for _, r := range routers {
			status := "disabled"
			if r.Enabled {
				status = "enabled"
			}
			fmt.Printf("  %s (%s): %s, poll=%ds, netflow=%d, syslog=%d\n",
				r.ID, r.Name, status, r.PollIntervalSec, r.NetFlowPort, r.SyslogPort)
		}
	}

	// 5. Collector status (via source health)
	if len(routers) > 0 {
		fmt.Println("\n--- Source Health ---")
		for _, r := range routers {
			if r.Enabled {
				health, lastErr, consecFail, _ := st.GetRouterSourceHealth(r.ID)
				fmt.Printf("  %s: health=%s, error=%q, consecutive_failures=%d\n", r.ID, health, lastErr, consecFail)
			}
		}
	}

	// 6. Clock / timezone
	now := time.Now()
	fmt.Println("\n--- Clock ---")
	fmt.Printf("Local:         %s\n", now.Format(time.RFC3339))
	fmt.Printf("UTC:           %s\n", now.UTC().Format(time.RFC3339))
	fmt.Printf("Location:      %s\n", now.Location().String())

	// 7. Backups
	backups, _ := st.ListBackupMetadata(5)
	fmt.Println("\n--- Backups ---")
	if len(backups) == 0 {
		fmt.Println("  (no backups recorded)")
	} else {
		b := backups[0]
		fmt.Printf("  Latest: %s (%d bytes) — %s\n", b.CreatedAt.Format(time.RFC3339), b.SizeBytes, b.Description)
	}

	return nil
}

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/avatar-workshop/radar/internal/storage/legacy"
	"github.com/avatar-workshop/radar/internal/storage/sqlite"
)

func main() {
	fs := flag.NewFlagSet("radar-migrate", flag.ContinueOnError)
	fromJSON := fs.Bool("from-json", false, "migrate from legacy JSON file")
	legacyPath := fs.String("legacy-path", "", "path to legacy radar-state.json")
	dbPath := fs.String("db-path", "", "path to SQLite database file")
	version := fs.Bool("version", false, "print migration version")
	rollback := fs.Int("rollback", 0, "rollback to version (0 = all)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `radar-migrate - RADAR database migration tool

Usage:
  radar-migrate --from-json --legacy-path <path> --db-path <path>
  radar-migrate --version --db-path <path>
  radar-migrate --rollback <version> --db-path <path>

Flags:`)
		fs.PrintDefaults()
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "radar-migrate: %v\n", err)
		os.Exit(1)
	}

	if *version {
		if *dbPath == "" {
			fmt.Fprintln(os.Stderr, "--db-path is required")
			os.Exit(1)
		}
		db, err := sqlite.Open(*dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open db: %v\n", err)
			os.Exit(1)
		}
		defer db.Close()
		v, err := sqlite.GetAppliedVersion(db)
		if err != nil {
			fmt.Fprintf(os.Stderr, "get version: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Applied migration version: %d\n", v)
		return
	}

	if *rollback > 0 {
		if *dbPath == "" {
			fmt.Fprintln(os.Stderr, "--db-path is required")
			os.Exit(1)
		}
		db, err := sqlite.Open(*dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open db: %v\n", err)
			os.Exit(1)
		}
		defer db.Close()
		if err := sqlite.RollbackMigration(db, *rollback); err != nil {
			fmt.Fprintf(os.Stderr, "rollback: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Rolled back migration version %d\n", *rollback)
		return
	}

	if *fromJSON {
		if *legacyPath == "" || *dbPath == "" {
			fmt.Fprintln(os.Stderr, "--legacy-path and --db-path are required")
			fs.Usage()
			os.Exit(1)
		}
		receipt, err := legacy.MigrateToSQLite(*legacyPath, *dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "migration failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Migration successful!\n")
		fmt.Printf("  From version: %d\n", receipt.FromVersion)
		fmt.Printf("  To version: %d\n", receipt.ToVersion)
		fmt.Printf("  Timestamp: %s\n", receipt.Timestamp.Format("2006-01-02 15:04:05 UTC"))
		fmt.Printf("  Receipt: %s\n", receipt.DBPath)
		return
	}

	fs.Usage()
	os.Exit(1)
}
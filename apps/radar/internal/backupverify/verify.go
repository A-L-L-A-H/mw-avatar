package backupverify

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	_ "modernc.org/sqlite"
)

// RequiredTables are the minimum schema objects a usable RADAR database must
// contain. Keeping this list narrow avoids rejecting databases from older but
// still restorable releases.
var RequiredTables = []string{
	"routers",
	"devices",
	"observations",
	"users",
}

// Result is the operator-facing outcome of a non-mutating .db backup drill.
type Result struct {
	Integrity string
	RowCounts map[string]int
	Missing   []string
}

// Verify opens a SQLite backup read-only and checks integrity plus the expected
// schema and row counts. It never runs migrations, creates sidecar files, or
// writes to the source database.
func Verify(path string) (Result, error) {
	result := Result{RowCounts: make(map[string]int)}
	info, err := os.Lstat(path)
	if err != nil {
		return result, fmt.Errorf("stat backup: %w", err)
	}
	if !info.Mode().IsRegular() {
		return result, errors.New("backup path is not a regular file")
	}

	dsn, err := readOnlyDSN(path)
	if err != nil {
		return result, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return result, fmt.Errorf("open backup read-only: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return result, fmt.Errorf("ping backup read-only: %w", err)
	}

	// query_only prevents any DDL/DML even if a driver or future caller attempts
	// a write through this connection.
	if _, err := db.Exec("PRAGMA query_only = ON"); err != nil {
		return result, fmt.Errorf("enable query_only: %w", err)
	}

	if err := db.QueryRow("PRAGMA integrity_check").Scan(&result.Integrity); err != nil {
		return result, fmt.Errorf("integrity_check: %w", err)
	}
	if !strings.EqualFold(result.Integrity, "ok") {
		return result, fmt.Errorf("integrity_check failed: %s", result.Integrity)
	}

	for _, table := range RequiredTables {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM " + quoteIdentifier(table)).Scan(&count)
		if err != nil {
			result.Missing = append(result.Missing, table)
			continue
		}
		result.RowCounts[table] = count
	}
	if len(result.Missing) > 0 {
		return result, fmt.Errorf("backup schema is missing required tables: %s", strings.Join(result.Missing, ", "))
	}
	return result, nil
}

func readOnlyDSN(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve backup path: %w", err)
	}
	absolute = filepath.Clean(absolute)
	if runtime.GOOS == "windows" {
		// modernc.org/sqlite accepts a URI with an escaped Windows path. The
		// leading slash keeps the URI path absolute across drive letters.
		escaped := strings.ReplaceAll(absolute, `\`, `/`)
		return "file:" + url.PathEscape(escaped) + "?mode=ro&immutable=1", nil
	}
	return "file:" + absolute + "?mode=ro&immutable=1", nil
}

// quoteIdentifier is intentionally strict: only the fixed names in RequiredTables
// are ever passed to it, but rejecting anything unexpected keeps the query free
// of caller-controlled SQL fragments.
func quoteIdentifier(name string) string {
	for _, allowed := range RequiredTables {
		if name == allowed {
			return `"` + name + `"`
		}
	}
	return ""
}

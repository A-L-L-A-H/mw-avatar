#!/bin/sh
# RADAR VPS upgrade (AV-026)
#
# Upgrades the RADAR binary and runs migrations against a backed-up database.
# Designed to be re-runnable: if the new binary crashes on start, rollback is one command.
#
# Usage:
#   sudo ./upgrade.sh --binary ./radar --sha256 <hex>
#                     [--data-dir /var/lib/radar] [--no-backup] [--dry-run]
set -eu

BINARY=""
SHA256=""
DATA_DIR="/var/lib/radar"
BACKUP=1
DRY_RUN=0

die() { printf 'radar-upgrade: error: %s\n' "$*" >&2; exit 1; }
say() { printf 'radar-upgrade: %s\n' "$*"; }
run() {
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '  [dry-run] %s\n' "$*"
    else
        "$@"
    fi
}

while [ $# -gt 0 ]; do
    case "$1" in
        --binary)   BINARY="$2"; shift 2 ;;
        --sha256)   SHA256="$2"; shift 2 ;;
        --data-dir) DATA_DIR="$2"; shift 2 ;;
        --no-backup) BACKUP=0; shift ;;
        --dry-run)  DRY_RUN=1; shift ;;
        -h|--help)  sed -n '2,25p' "$0"; exit 0 ;;
        *)          die "unknown argument: $1" ;;
    esac
done

[ "$(id -u)" -eq 0 ] || die "must run as root"
[ -n "$BINARY" ] || die "pass --binary <path>"
[ -n "$SHA256" ] || die "pass --sha256 <hex>"
[ -f "$BINARY" ] || die "binary not found: $BINARY"

# Verify checksum
ACTUAL="$(sha256sum "$BINARY" | awk '{print $1}')"
[ "$ACTUAL" = "$SHA256" ] || die "checksum mismatch: got $ACTUAL, expected $SHA256"
say "checksum verified"

# Version self-check
"$BINARY" version >/dev/null 2>&1 || die "binary failed version self-check"

# --- Stop service, then back up the database ---
# RADAR runs SQLite in WAL mode. Copying only radar.db while the daemon is live can drop
# committed transactions that still live in the -wal file, so stop first and use SQLite's
# online backup API, which writes one consistent database file.
say "stopping radar service"
run systemctl stop radar.service

TS="$(date -u +%Y%m%d-%H%M%S)"
DB_FILE="$DATA_DIR/radar.db"
BACKUP_FILE="$DATA_DIR/backups/radar-$TS.db"

if [ "$BACKUP" -eq 1 ]; then
    say "backing up $DB_FILE -> $BACKUP_FILE"
    if [ "$DRY_RUN" -eq 0 ]; then
        run install -d -m 0750 -o radar -g radar "$DATA_DIR/backups"
        run sqlite3 "$DB_FILE" ".backup '$BACKUP_FILE'" \
            || { run systemctl start radar.service; die "database backup failed"; }
        run chown radar:radar "$BACKUP_FILE"
        run sqlite3 "$BACKUP_FILE" "PRAGMA integrity_check;" | grep -q '^ok$' \
            || { run systemctl start radar.service; die "backup integrity check failed"; }
    fi
else
    say "skipping backup (--no-backup)"
fi

# --- Install new binary ---
say "installing new binary"
run install -m 0755 -o root -g root "$BINARY" /usr/local/bin/radar

# --- Start service (runs migrations) ---
say "starting radar service (migrations run automatically)"
run systemctl start radar.service

# --- Wait for healthy ---
say "waiting for service to become healthy"
for i in $(seq 1 30); do
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '  [dry-run] curl -fs http://127.0.0.1:8787/api/v1/health\n'
        break
    fi
    if curl -fs -o /dev/null -w '%{http_code}' http://127.0.0.1:8787/api/v1/health 2>/dev/null | grep -q '^200$'; then
        say "service healthy"
        break
    fi
    sleep 1
    if [ "$i" -eq 30 ]; then
        say "service did not become healthy; rolling back"
        run systemctl stop radar.service
        if [ "$BACKUP" -eq 1 ]; then
            # A failed start may have left WAL/SHM files from the new schema. Remove them so
            # the restored database is not overlaid with stale journal state.
            run rm -f "$DB_FILE-wal" "$DB_FILE-shm"
            run cp "$BACKUP_FILE" "$DB_FILE"
            run chown radar:radar "$DB_FILE"
        fi
        run systemctl start radar.service
        die "upgrade failed; database restored from $BACKUP_FILE"
    fi
done

say "upgrade complete"
say "  backup: $BACKUP_FILE"
say "  rollback: systemctl stop radar; rm -f $DB_FILE-wal $DB_FILE-shm; cp $BACKUP_FILE $DB_FILE; systemctl start radar"
say "  status: systemctl status radar"

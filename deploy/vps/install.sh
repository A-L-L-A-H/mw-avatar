#!/bin/sh
# RADAR VPS installer (AV-026)
#
# Installs the RADAR daemon as an unprivileged systemd service with a persistent data
# directory, a separate encryption key file, and an HTTPS reverse proxy.
#
# This script is deliberately small and auditable. It does NOT pipe anything to a root
# shell, it does NOT download and execute an unverified binary, and it refuses to run a
# release whose SHA-256 does not match the published checksum.
#
# Usage:
#   sudo ./install.sh --binary ./radar --sha256 <hex> [--version v0.1.0]
#                     [--addr 127.0.0.1:8787] [--data-dir /var/lib/radar]
#                     [--user radar] [--domain radar.example.com] [--no-proxy]
#                     [--dry-run]
#
# With --binary you supply an already-built binary (built from a tag you trust); with
# --url the script downloads it and still requires --sha256 to match.
set -eu

BINARY=""
URL=""
SHA256=""
VERSION="v0.1.0"
ADDR="127.0.0.1:8787"
DATA_DIR="/var/lib/radar"
SERVICE_USER="radar"
DOMAIN=""
INSTALL_PROXY=1
DRY_RUN=0

die() { printf 'radar-install: error: %s\n' "$*" >&2; exit 1; }
say() { printf 'radar-install: %s\n' "$*"; }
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
        --url)      URL="$2"; shift 2 ;;
        --sha256)   SHA256="$2"; shift 2 ;;
        --version)  VERSION="$2"; shift 2 ;;
        --addr)     ADDR="$2"; shift 2 ;;
        --data-dir) DATA_DIR="$2"; shift 2 ;;
        --user)     SERVICE_USER="$2"; shift 2 ;;
        --domain)   DOMAIN="$2"; shift 2 ;;
        --no-proxy) INSTALL_PROXY=0; shift ;;
        --dry-run)  DRY_RUN=1; shift ;;
        -h|--help)  sed -n '2,26p' "$0"; exit 0 ;;
        *)          die "unknown argument: $1" ;;
    esac
done

# --- 1. Preconditions -------------------------------------------------------
[ "$(id -u)" -eq 0 ] || die "must run as root (use sudo)"
[ -n "$BINARY" ] || [ -n "$URL" ] || die "pass --binary <path> or --url <url>"
[ -n "$SHA256" ] || die "pass --sha256 <hex>; an unverified binary is never installed"

case "$(uname -m)" in
    x86_64|aarch64) ;;
    *) die "unsupported architecture: $(uname -m)" ;;
esac
[ -r /etc/os-release ] || die "cannot read /etc/os-release"
. /etc/os-release
case "${ID:-}" in
    debian|ubuntu|alpine|fedora|rocky|almalinux) ;;
    *) say "warning: untested distribution '${ID:-unknown}'; continuing" ;;
esac

say "architecture $(uname -m), distribution ${PRETTY_NAME:-unknown}"
say "version $VERSION, listen $ADDR, data $DATA_DIR"

# --- 2. Binary with checksum verification -----------------------------------
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT INT TERM

if [ -n "$URL" ]; then
    say "downloading $URL"
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '  [dry-run] curl -fsSL -o %s %s\n' "$WORK/radar" "$URL"
    else
        command -v curl >/dev/null 2>&1 || die "curl is required to download the release"
        curl -fsSL --proto '=https' --tlsv1.2 -o "$WORK/radar" "$URL" \
            || die "download failed"
    fi
    BINARY="$WORK/radar"
fi

[ "$DRY_RUN" -eq 1 ] || [ -f "$BINARY" ] || die "binary not found: $BINARY"

if [ "$DRY_RUN" -eq 1 ]; then
    printf '  [dry-run] sha256sum %s | compare to %s\n' "$BINARY" "$SHA256"
else
    ACTUAL="$(sha256sum "$BINARY" | awk '{print $1}')"
    [ "$ACTUAL" = "$SHA256" ] || die "checksum mismatch: got $ACTUAL, expected $SHA256"
    say "checksum verified"
    # A binary that cannot print its own version is not the artifact we expect.
    "$BINARY" version >/dev/null 2>&1 || die "binary failed its version self-check"
fi

# --- 3. Unprivileged service account and directories ------------------------
if ! id "$SERVICE_USER" >/dev/null 2>&1; then
    say "creating system user $SERVICE_USER"
    run useradd --system --home-dir "$DATA_DIR" --shell /usr/sbin/nologin "$SERVICE_USER" \
        || run adduser -S -H -h "$DATA_DIR" -s /sbin/nologin "$SERVICE_USER"
fi

run install -d -m 0750 -o "$SERVICE_USER" -g "$SERVICE_USER" "$DATA_DIR"
run install -d -m 0750 -o "$SERVICE_USER" -g "$SERVICE_USER" "$DATA_DIR/backups"
run install -d -m 0750 -o root -g "$SERVICE_USER" /etc/radar

# --- 4. Environment file (no secrets in the unit, no secrets in argv) -------
ENV_FILE=/etc/radar/radar.env
SETUP_TOKEN_FILE="$DATA_DIR/setup-token"
if [ -f "$ENV_FILE" ]; then
    say "keeping existing $ENV_FILE"
    if ! grep -q '^RADAR_SETUP_TOKEN_FILE=' "$ENV_FILE"; then
        say "adding RADAR_SETUP_TOKEN_FILE to $ENV_FILE"
        if [ "$DRY_RUN" -eq 0 ]; then
            printf 'RADAR_SETUP_TOKEN_FILE=%s\n' "$SETUP_TOKEN_FILE" >> "$ENV_FILE"
        fi
    fi
    if ! grep -q '^RADAR_BACKUP_ENABLED=' "$ENV_FILE"; then
        say "adding scheduled backup settings to $ENV_FILE"
        if [ "$DRY_RUN" -eq 0 ]; then
            printf '# Scheduled SQLite backups (daily at 02:00 UTC, keep 7).\n' >> "$ENV_FILE"
            printf 'RADAR_BACKUP_ENABLED=true\n' >> "$ENV_FILE"
            printf 'RADAR_BACKUP_SCHEDULE="0 0 2 * * *"\n' >> "$ENV_FILE"
            printf 'RADAR_BACKUP_DIR=%s/backups\n' "$DATA_DIR" >> "$ENV_FILE"
            printf 'RADAR_BACKUP_RETENTION=7\n' >> "$ENV_FILE"
        fi
    fi
else
    SESSION_SECRET=""
    if [ "$DRY_RUN" -eq 0 ]; then
        SESSION_SECRET="$(head -c 32 /dev/urandom | base64 | tr -d '\n=')"
    fi
    say "writing $ENV_FILE"
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '  [dry-run] write %s (mode 0640 root:%s)\n' "$ENV_FILE" "$SERVICE_USER"
    else
        umask 027
        cat > "$ENV_FILE" <<ENVEOF
# RADAR service environment. Read by systemd; never commit this file.
RADAR_LISTEN_ADDR=$ADDR
RADAR_DATA_FILE=$DATA_DIR/radar.db
RADAR_DATA_DIR=$DATA_DIR
RADAR_SESSION_SECRET=$SESSION_SECRET
RADAR_SETUP_TOKEN_FILE=$SETUP_TOKEN_FILE
# Scheduled SQLite backups: daily at 02:00 UTC, keep 7 files in $DATA_DIR/backups.
# Cron expression has seconds: "0 0 2 * * *" = 02:00:00 every day.
RADAR_BACKUP_ENABLED=true
RADAR_BACKUP_SCHEDULE="0 0 2 * * *"
RADAR_BACKUP_DIR=$DATA_DIR/backups
RADAR_BACKUP_RETENTION=7
ENVEOF
        chown root:"$SERVICE_USER" "$ENV_FILE"
        chmod 0640 "$ENV_FILE"
    fi
fi

# A fresh install is unclaimed. The setup token lets the operator create the first Super
# Admin over HTTPS without letting any remote visitor claim the instance. The daemon removes
# the file after setup, and the token is ignored once a superuser exists.
if [ ! -f "$SETUP_TOKEN_FILE" ] && [ "$DRY_RUN" -eq 0 ]; then
    say "generating one-time setup token"
    head -c 32 /dev/urandom | base64 | tr -d '\n=/+' > "$SETUP_TOKEN_FILE"
    chown "$SERVICE_USER":"$SERVICE_USER" "$SETUP_TOKEN_FILE"
    chmod 0600 "$SETUP_TOKEN_FILE"
fi

# The router credential key lives beside the database with owner-only permissions and is
# generated on first start. It is intentionally NOT part of a database backup.
say "encryption key will be generated at $DATA_DIR/radar.db.key on first start"

# --- 5. Binary and unit -----------------------------------------------------
run install -m 0755 -o root -g root "$BINARY" /usr/local/bin/radar
run install -m 0644 -o root -g root "$(dirname "$0")/radar.service" /etc/systemd/system/radar.service
run systemctl daemon-reload
run systemctl enable radar.service

# --- 6. Reverse proxy / HTTPS ----------------------------------------------
if [ "$INSTALL_PROXY" -eq 1 ] && [ -n "$DOMAIN" ]; then
    say "configuring Caddy reverse proxy for $DOMAIN"
    if ! command -v caddy >/dev/null 2>&1; then
        say "caddy is not installed; installing it from the distribution repository"
        case "${ID:-}" in
            debian|ubuntu)
                run apt-get update
                run apt-get install -y --no-install-recommends debian-keyring debian-archive-keyring apt-transport-https curl gnupg
                say "Caddy must be installed from its official repository; see https://caddyserver.com/docs/install"
                say "skipping automatic Caddy install to avoid an unverified third-party script"
                INSTALL_PROXY=0
                ;;
            *)
                say "skipping automatic Caddy install for ${ID:-unknown}; install Caddy manually"
                INSTALL_PROXY=0
                ;;
        esac
    fi
fi

if [ "$INSTALL_PROXY" -eq 1 ] && [ -n "$DOMAIN" ] && command -v caddy >/dev/null 2>&1; then
    CADDY_FILE=/etc/caddy/conf.d/radar.caddy
    run install -d -m 0755 /etc/caddy/conf.d
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '  [dry-run] write %s\n' "$CADDY_FILE"
    else
        cat > "$CADDY_FILE" <<CADDYEOF
# RADAR — HTTPS termination. Caddy obtains and renews the certificate automatically.
$DOMAIN {
	encode zstd gzip
	reverse_proxy $ADDR
	header {
		Strict-Transport-Security "max-age=31536000; includeSubDomains"
		X-Content-Type-Options "nosniff"
		X-Frame-Options "DENY"
		Referrer-Policy "no-referrer"
	}
}
CADDYEOF
    fi
    run systemctl reload caddy || run systemctl restart caddy
    say "HTTPS entry point: https://$DOMAIN"
elif [ -n "$DOMAIN" ]; then
    say "reverse proxy skipped; terminate HTTPS in front of $ADDR yourself"
fi

# --- 7. Start ---------------------------------------------------------------
run systemctl restart radar.service

say ""
say "RADAR installed."
say "  status:   systemctl status radar"
say "  logs:     journalctl -u radar -f"
say "  data:     $DATA_DIR (database, key, backups)"
say "  env:      $ENV_FILE"
say ""
if [ -f "$SETUP_TOKEN_FILE" ]; then
    say "  setup token: $(cat "$SETUP_TOKEN_FILE")"
    say "  send it as the X-Setup-Token header when completing setup."
fi
if [ -n "$DOMAIN" ]; then
    say "Open https://$DOMAIN and create the first Super Admin. No default credentials exist."
else
    say "The listener is bound to $ADDR. Reach it over an SSH tunnel or a reverse proxy,"
    say "then create the first Super Admin. No default credentials exist."
fi
say "Routers behind NAT are not reachable from a public VPS; use a WireGuard tunnel"
say "or an edge collector (AV-028). Do not publish router management ports."

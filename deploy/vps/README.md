# RADAR VPS Deployment (AV-026)

This directory contains the verified artifacts for running RADAR on a self-hosted VPS.

## Contents

| File | Purpose |
|---|---|
| `radar.service` | Hardened systemd unit (non-root user, read-only binary, write-only data dir) |
| `install.sh` | Auditable installer: checksum verification, unprivileged user, dirs, env file, Caddy HTTPS |
| `upgrade.sh` | Safe upgrade with pre-flight backup, health wait, and one-command rollback |
| `wireguard.md` | Approved WireGuard tunnel so a public VPS reaches a router behind NAT |
| `README.md` | This file |

## Quick start

```bash
# 1. Build the binary from a tagged release (on a trusted machine)
git clone https://github.com/A-L-L-A-H/mw-avatar
cd mw-avatar/apps/radar
go build -trimpath -ldflags="-s -w" -o radar ./cmd/radar
SHA256=$(sha256sum radar | awk '{print $1}')
# 2. Copy the binary and this deploy/vps folder to the VPS
scp radar deploy/vps/* user@vps:/tmp/radar-install/
# 3. On the VPS, run the installer
sudo /tmp/radar-install/install.sh \
  --binary /tmp/radar-install/radar \
  --sha256 "$SHA256" \
  --domain radar.example.com
# 4. Open https://radar.example.com and create the Super Admin.
# 5. Add router profiles that point through the WireGuard tunnel (see wireguard.md).
```

## Security posture

- **No remote script pipes to root.** The installer is an auditable shell script you run with `sudo`.
- **Checksum is mandatory.** An unverified binary is refused.
- **Unprivileged service user** owns only `/var/lib/radar`. The binary is `root:root 0755`.
- **Encryption key is separate from the database.** It lives at `/var/lib/radar/radar.db.key` (mode 0600) and is **not** included in database backups.
- **Session secret is generated once** and stored in `/etc/radar/radar.env` (mode 0640, root:radar).
- **Hardened systemd unit** drops all capabilities, restricts syscalls, and allows writes only to the data directory.
- **HTTPS via Caddy** with automatic TLS, HSTS, and safe headers.
- **WireGuard is the only approved path** to routers behind NAT. Router management ports are never published.

## Upgrade

```bash
# Build new binary, get its SHA256, then:
sudo /tmp/radar-install/upgrade.sh \
  --binary /tmp/radar-install/radar \
  --sha256 "$NEW_SHA256"
# If it fails, rollback is:
sudo systemctl stop radar
sudo cp /var/lib/radar/backups/radar-<timestamp>.db /var/lib/radar/radar.db
sudo systemctl start radar
```

## Uninstall

```bash
sudo systemctl stop radar
sudo systemctl disable radar
sudo rm /etc/systemd/system/radar.service /usr/local/bin/radar
sudo systemctl daemon-reload
# Data is preserved at /var/lib/radar unless you explicitly remove it.
```

## Files created at runtime

```
/var/lib/radar/
  radar.db              # SQLite database
  radar.db.key          # Per-installation encryption key (0600, NOT in backups)
  backups/              # Pre-upgrade snapshots
/etc/radar/
  radar.env             # RADAR_LISTEN_ADDR, RADAR_DATA_FILE, RADAR_DATA_DIR, RADAR_SESSION_SECRET
```

## Version compatibility

- The database schema is migrated automatically on start (see `internal/storage/sqlite/db.go`).
- Migrations are additive and idempotent; downgrading the binary without restoring the DB is not supported.
- Always run `upgrade.sh` which performs a backup before the new binary runs migrations.

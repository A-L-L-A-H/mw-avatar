# RADAR — MikroTik-First Network Activity & Usage Analytics (`apps/radar`)

Zero-dependency Go 1.23+ offline-first network analytics engine built by **AVATAR**.

## Core Principles
- **MikroTik-First, Offline-First**: Parses RouterOS v7 DNS, DHCP, syslog KV, and CSV metadata locally with atomic JSON persistence.
- **No Deep Packet Inspection**: Observes only router-exposed metadata; never decrypts HTTPS payloads.
- **Zero External Go Dependencies**: Pure Go standard library (`net/http`, `crypto/hmac`, `crypto/sha256`, `net`, `runtime`).
- **Backward Compatible**: Legacy `v0.1.0` `radar-state.json` files load intact without wiping devices or observations.

## Commands
```bash
# First-run superuser & optional initial MikroTik router setup
go run ./cmd/radar setup --data ./data/radar-state.json --username operator --router-host 192.168.88.1

# Local operator password recovery (preserves devices & router configs)
go run ./cmd/radar reset-password --data ./data/radar-state.json --username operator

# Start local HTTP daemon (defaults to loopback 127.0.0.1:8787)
go run ./cmd/radar serve --addr 127.0.0.1:8787 --data ./data/radar-state.json

# Offline CLI analysis & classification
go run ./cmd/radar analyze --file ./configs/sample-mikrotik.log --format markdown
go run ./cmd/radar classify api.github.com rr1.googlevideo.com
go run ./cmd/radar report --data ./data/radar-state.json --format csv
```

The daemon now also serves a built-in first-run onboarding and dashboard UI at `http://127.0.0.1:8787/`.

## HTTP API (`127.0.0.1:8787`)
### Analytics & Telemetry
- `GET /api/v1/health` — Engine version, onboarding state, live/demo mode.
- `GET /api/v1/overview` — Aggregated metrics, traffic buckets, categories, devices, observations.
- `GET /api/v1/devices` / `POST /api/v1/devices/map` (Auth required once superuser is set).
- `GET /api/v1/events` / `POST /api/v1/ingest` (Auth required once superuser is set).
- `POST /api/v1/classify` — Rule-based domain classification.
- `GET /api/v1/report?format=json|markdown|csv` — Exportable usage report.

### Onboarding, Auth, Routers & Environment Monitoring (`v0.2.0`)
- `GET /api/v1/setup/status` — First-run & legacy detection status.
- `POST /api/v1/setup/complete` — One-time initial superuser creation (Argon2id) + optional initial router + automatic real environment monitoring. Locks permanently with `409 Conflict` once completed.
- `POST /api/v1/auth/login` / `POST /api/v1/auth/logout` / `GET /api/v1/auth/me` — HMAC-SHA256 signed revocable Bearer sessions.
- `GET|POST|DELETE /api/v1/routers` — Persisted router profiles. A submitted `runtimePassword` is encrypted with a per-installation key (`radar.db.key` beside the database, chmod 600, or `RADAR_ENCRYPTION_KEY`); ciphertext is never accepted from clients or returned by the API, and backups omit it. Router creates/deletes and user creates are written to the audit log.
- `POST /api/v1/routers/test` — Real TCP dial + MikroTik RouterOS REST DHCP reachability verification. Failures report a stage (`tcp`, `tls`, `auth`, `rest`, `routeros`, `ok`) and read-only guidance (for example HTTP 401 → re-enter credentials; HTTP 404 → REST requires RouterOS v7 with the HTTP/HTTPS service enabled).
- `GET|POST /api/v1/environment` — Automatic real host/network observability (`net.Interfaces()`, Go runtime/uptime, JSON storage health, collector status). Explicitly sets `capabilities.physicalHardwareSensors: false` and distinguishes `live` vs `demo-seeded` mode.

## Desktop packaging (Windows)

The Wails desktop shell (`cmd/radar-desktop`) starts the `radar` daemon as a child process, so a runnable package needs both executables. Use the packaging script rather than a bare `wails build`:

```bash
# From the repository root
bun run radar-desktop:package
```

It builds `@avatar/ui`, `apps/radar/bin/radar.exe`, runs `wails build`, and copies `radar.exe` beside `radar-desktop.exe` in `apps/radar/cmd/radar-desktop/build/bin/`. Application data lives in `%APPDATA%/RADAR` (`radar.db`, `radar.db.key`, `session-secret.txt`). Backups omit router credential ciphertext; after a restore, re-enter router passwords.

## Tests
```bash
cd apps/radar && go test -v ./...
```

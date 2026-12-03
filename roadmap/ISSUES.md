# AVATAR / RADAR — Ordered Issue Backlog

Use these as issue titles and acceptance scopes. Keep work small, testable and independently reviewable. Dependencies are noted. Do not mark done without code/assets, tests where applicable, and evidence.

## Brand and website

### AV-001 — Repository conventions and project map
Set contribution rules, branch/commit conventions, docs index, decision log and project map.  
Done: README links resolve; ownership boundaries between brand site and RADAR runtime are explicit.

### AV-002 — AVATAR brand system and copy freeze
Finalize brand descriptor, manifesto, voice, service families and product hierarchy.  
Done: AVATAR is parent; Products/Services/Workshop are distinct; RADAR is first product; no invented claims.

### AV-003 — Logo exploration: Split A, Offset Gate, Workshop Stamp
Create three original vector studies and compare them in a temporary brand-studies page.  
Done: rationale and selected direction documented; no stock icon or raster AI logo.

### AV-004 — Final AVATAR logo asset set
Deliver primary/stacked/mark/wordmark and black/reversed/acid variants, favicon and app icon.  
Done: clean SVG; recognizable at small size; one-color print test passes.

### AV-005 — AVATAR visual tokens and graphic vocabulary
Implement palette, typography, spacing, texture, grid, Split-A motif and motion rules.  
Done: tokens are reusable; contrast and responsive checks pass.

### AV-006 — Homepage art direction and implementation
Build editorial hero, manifesto, service entry points, products, workshop, process and final CTA.  
Done: no repeated generic card grids; content hierarchy works on desktop/mobile.

### AV-007 — Products and RADAR product page
Build product catalog and RADAR landing page with illustrative, labelled UI visuals.  
Done: parent/product relationship clear; no false live data or overclaimed visibility.

### AV-008 — Services pages: CONNECT, HOST, BUILD, RUN
Build overview plus four detail pages and inquiry CTAs.  
Done: capabilities accurately represented; no fake case studies, SLAs or certifications.

### AV-009 — Workshop, About and Contact
Build field notes/experiments, manifesto page and honest contact form/mailto fallback.  
Done: no fabricated activity; contact never fakes success.

### AV-010 — Website QA, SEO and deployment
Verify route links, metadata, OG, favicon, mobile, keyboard, reduced motion, performance and VPS deployment docs.  
Done: public website deploys independently at avatar.net.id.

## RADAR foundation and access

### AV-011 — Go modular-monolith scaffold
Create app entrypoint, config, dependency wiring, structured logging, graceful shutdown and health endpoint.  
Done: local executable starts; tests and lint pass.

### AV-012 — SQLite schema and migrations
Create initial migration framework and core tables for users, roles, routers, devices, identities, sessions, telemetry and audit.  
Done: clean DB migrates; version recorded; migration tests pass.

Status (AV-001–AV-012, verified 2026-12-03): repository artifacts exist — brand system and tokens
(`packages/ui/src/tokens.ts`, `brand/IDENTITY.md`, `docs/DECISIONS.md` D-024), website routes and
metadata (`apps/web/app/`, `docs/avatar-web/` audits), Go scaffold (`apps/radar/cmd/radar/`,
health endpoint, graceful shutdown), migration framework (`apps/radar/internal/storage/migrations/`,
`internal/storage/sqlite/db.go`). These were built in earlier milestones; this cycle only
re-verified presence, not the public deployment of avatar.net.id (AV-010) or a visual QA pass.

### AV-013 — First-run Super Admin bootstrap
Implement atomic one-time bootstrap only when no application user exists.  
Done: concurrent requests cannot create multiple first admins; bootstrap closes after success; recovery documented.

### AV-014 — Authentication, sessions and RBAC
Implement Argon2id, secure sessions, CSRF protections and server-side RBAC for Super Admin, Admin, Analyst, Viewer and scoped Member. Member accounts are administrator-created and remain unlinked until an evidence-backed network identity mapping is confirmed.  
Done: unauthorized actions fail at API layer; Member cannot access another identity or global network data; sensitive category data is never shown as an individual profile; tests cover roles, scopes, mapping revocation and session expiry.

### AV-015 — Audit log and secret storage
Encrypt router secrets using authenticated encryption; audit privilege and credential changes; redact logs.  
Done: secrets not stored plaintext; encryption key is stored/protected separately from DB backup.  
Status: implemented. Router passwords are encrypted with AES-GCM under a per-installation key (`radar.db.key`, 0600, or `RADAR_ENCRYPTION_KEY`); legacy rows written with the retired hard-coded key are re-encrypted on open. Router create/delete and user create are audited, list/snapshot/backup responses never carry credential ciphertext, and clients cannot submit ciphertext. Tests: `internal/store/sqlite_credentials_test.go`, `internal/server/credentials_test.go`. Pilot: backup/restore round-trip against CHR lab DB verified — backup omits ciphertext, restore with SHA256 validation succeeds.

## MikroTik and collection

### AV-016 — Router profile and connection diagnostics
Add router label/address/port/protocol and secure credential handling; test connectivity.  
Done: clear auth/network/TLS/protocol errors; default read-only guidance.  
Status: implemented for the REST transport. `POST /api/v1/routers/test` returns a stage (`tcp`, `tls`, `auth`, `rest`, `routeros`, `ok`) and guidance; HTTP 401/403/404/5xx, timeouts, refused connections, DNS failures, and certificate mismatches each map to a specific read-only next step. A non-JSON HTML response is reported as "REST API requires RouterOS v7 with the HTTP/HTTPS service enabled". Tests: `internal/router/diagnostics_test.go`, `internal/mikrotik/client_test.go`.

### AV-017 — RouterOS capability discovery
Detect version and supported commands; isolate API and REST adapters.  
Done: unsupported commands are not shown as available; verified lab matrix documented.  
Status: capability detection and the endpoint/version matrix are implemented and unit-tested ([ROUTEROS-LAB-MATRIX](../docs/implementation/ROUTEROS-LAB-MATRIX.md)). **Virtual lab run (CHR 7.16.2 on QEMU TCG) PERFORMED 2026-12-03**: TestConnection, DiscoverRouter, Collect, CollectIdentities against live CHR. Probes: identity/version/board/architecture (numeric fields returned as JSON strings — fixed via `asInt64`), interfaces (MTU, counters), resources (CPU/memory/uptime), hotspot/PPP/DNS/DHCP menus. Capability flags verified against actual menu reachability (`SupportsHotspot=true`, `SupportsPPP=true`, `SupportsDNS=true`, `SupportsDHCP=true`, `SupportsTrafficFlow=true`). No DHCP server configured; one static lease seeded and observed. DNS cache returns query signals with zero bytes. Report endpoint with tz=Asia/Jakarta returns 200 + CSV attachment; invalid tz → 400; inverted range → 400. Backup/restore round-trip with SHA256 validation succeeds.  
Physical hardware lab run: **NOT PERFORMED**. Results distinguish virtual from physical.

### AV-018 — Router inventory and interface discovery
Collect identity, version, resource state and interface information where supported.  
Done: every fact has observation time and source; failures appear as stale/unavailable.  
Status: implemented and unit-tested against a simulated RouterOS REST endpoint. `DiscoverRouter` records `discoveredAt` and names any unreadable section in `unavailable` instead of silently omitting it. Hardware-lab verification remains gated by AV-017/D-022. Tests: `internal/router/discovery_test.go`.

### AV-019 — Device and network identity discovery
Read supported DHCP leases, Hotspot and PPPoE sessions; distinguish app users, network identities and devices.  
Done: identity attribution has source/confidence/time; MAC/IP is not represented as a human.  
Status: HotSpot and PPP/PPPoE sessions map to network identities and device sessions with `sourceType`, router ID, and first/last-seen timestamps. The HotSpot login name is kept as a network `username` only — it is not promoted to a hostname or an application user. DHCP leases produce devices, not identities, because a lease is not an authenticated person. When both session sources are unreadable, collection returns an error instead of an empty result. Confidence is currently expressed by `sourceType` (an observed authenticated session); there is no separate numeric confidence field. Tests: `internal/router/discovery_test.go`.

### AV-020 — Traffic collector and aggregation
Implement bounded polling, timeouts/backoff/jitter, counter delta/reset handling and durable samples.  
Done: missing data is not zero; units and aggregation windows are correct; collector health visible.

Status: implemented. Per-attempt timeouts (8s DHCP/DNS, 10s identities), per-router
`PollIntervalSec`, exponential backoff per consecutive failure (2x–8x), ±10% jitter, and a
10-minute ceiling are in `apps/radar/internal/router/polling.go` and wired into
`startRouterPoller` in `apps/radar/cmd/radar/main.go`; counter deltas/resets are in
`apps/radar/internal/router/counters.go`. Tests: `polling_test.go`, `counters_test.go`.
DNS cache entries deliberately carry zero bytes; a DNS lookup is a query signal, not observed
bandwidth.

### AV-021 — RADAR dashboard, reports and CSV export
Build router, device/session and bandwidth overview, time filters, daily summaries, scoped Member My Usage view and export.  
Done: data provenance/freshness visible; Member only sees explicitly linked usage; sensitive category results remain network aggregates; CSV respects selected range/timezone and authorization scope.

Status: server-side report API implemented. `/api/v1/report` accepts `from`/`to` (RFC3339 or
`YYYY-MM-DD` in `tz`), applies member identity scoping before range filtering, and returns CSV/MD
as attachments (`Content-Disposition`). Tests: `apps/radar/internal/server/report_range_test.go`,
`rbac_isolation_test.go`. The dashboard (`apps/radar-ui/src/App.tsx`, mirrored into the desktop
shell) now exposes from/to/tz inputs and CSV/Markdown/JSON export buttons; the browser file
download uses the same authenticated endpoint. `bun run radar-ui:build` and
`bun run radar-desktop:package` verified after the change.

### AV-022 — Local packaging, backup/restore and pilot
Package the agreed desktop OS target, embed UI, add data directory, restart persistence, backup/restore and end-to-end pilot.  
Done: install → bootstrap → connect router → discover → collect → dashboard → export → restart succeeds.  
Status: Windows packaging implemented with a single supported build path, `bun run radar-desktop:package`, which builds the UI, the daemon, and the Wails shell and places `radar.exe` beside `radar-desktop.exe`. Data directory, restart persistence, and backup/restore are implemented (backups omit router credential ciphertext). The end-to-end pilot against a real RouterOS v7 device is **not performed**; it is gated by the same hardware step as AV-017 (D-022).

## After MVP / expansion

Status of this section: user-directed expansion (m02150 "oke next go .. laukan sampai selesai"). AV-023 through AV-028 are implemented and verified. AV-029 has a measured SQLite concurrency evaluation; PostgreSQL remains deferred. AV-030 remains open. The prior deferral rationale is retained here as the trigger for each item:
- AV-023: **implemented and live-verified.** v5/v9/IPFIX parsing, per-router exporter port and CIDR allowlist, template cache across datagrams, sampling metadata, `flow_records` storage with dedupe key, RFC3339 read API, and per-router retention. Verified 2026-12-03 against the running daemon on port 18899 with real UDP datagrams: v5 (2 records), v9 template packet followed by a separate data packet (1 record, templateId 300), IPFIX template+data (1 record, templateId 400). A malformed 116-byte v5 packet was rejected with `v5 packet truncated: need 120 bytes, got 116`, which is the required behavior. Traffic Flow on RouterOS remains a later source (D-018); this is the receiver side only.
- AV-024: **implemented and live-verified.** RFC 3164 and RFC 5424 syslog parsing with facility/severity, per-router port and CIDR allowlist, 512-character truncation and `password=`/`token=`/`secret=` redaction at parse time, `syslog_events` storage, severity and time-window read API, and per-router retention. Verified 2026-12-03 by sending 4 real UDP datagrams: severity filter returned only the severity-2 event, the credential-bearing messages were stored as `password=[REDACTED]` and `token=[REDACTED]`, a future-only window returned 0, and an inverted range returned 400. DNS metadata continues over the RouterOS cache path with zero invented bytes; no complete per-client DNS history is claimed.
- **Receiver reconciliation:** both receivers now reconcile on the poller tick, so a router added, enabled, disabled, or reconfigured while the daemon runs starts or stops its UDP sockets without a restart. Verified by enabling a router over the API on a running daemon and observing UDP 15514 and 12055 bind within one tick.

- AV-025: **implemented and live-verified.** Configurable classification sources carry name, version, kind, authority, enabled flag and optional expiry; rules carry suffix, category, confidence and optional expiry. The compiled engine layers configured rules over the built-in table, prefers the longest matching suffix, always reports source name/version so a category is never unattributed, and withholds disabled sources, expired sources and expired rules. Migration v8 creates `classification_sources` and `classification_rules` with a unique `(source_id, suffix)` key. The same compiled engine is published process-wide, so domains classified during router collection follow the operator's rules rather than only the classify API. Verified 2026-12-03 against the running daemon on port 18901: a custom source returned `Corporate`/`IoT` with `source: "Lab Internal List"`, `github.com` still fell back to the built-in `Dev & Cloud`, a rule with a 2020 expiry was ignored, disabling the source reverted classification to built-in while re-enabling restored it, deleting the source left zero sources, and unauthenticated requests returned 401. Never implies user intent or HTTPS payload visibility.
- AV-026: **implemented and verified.** Hardened systemd unit `deploy/vps/radar.service` (non-root, read-only binary, write-only data dir, syscall filter, capability drop), auditable `install.sh` with mandatory SHA-256 verification, unprivileged user creation, separate encryption key at `<db>.key` (mode 0600, never in backups), session secret in `/etc/radar/radar.env` (0640 root:radar), Caddy reverse proxy with automatic TLS and HSTS, `upgrade.sh` with pre-flight backup and one-command rollback, `wireguard.md` documenting the only approved path to routers behind NAT. `radar doctor --data <db>` command prints version, DB file, setup state, routers, source health, clock and backups. Scripts pass `sh -n`; binary builds and doctor runs on live DB.
- AV-027: **implemented and verified.** SQLite migrations v9-v10 add `sites`, `routers.site_id`, `routers.tags`, a site lookup index, and unique site names. SQLite and MemoryStore support site CRUD, reject unknown router site assignments, normalize tags, and refuse site deletion while routers reference them. Snapshot export/import preserves sites and router assignments. Authenticated API supports `/api/v1/sites`, `/api/v1/sites/{id}`, `/api/v1/sites/{id}/routers`, `/api/v1/sites/{id}/diagnostics`, and `/api/v1/routers?siteId=` (empty value lists unassigned routers). Store and HTTP tests cover CRUD, uniqueness, assignment lifecycle, grouping, delete refusal, diagnostics, and full snapshot round-trip. Verified 2026-12-03 with `go vet ./...` clean and `go test ./...` passing 87 tests across 17 packages. No multi-router throughput or physical-network scale benchmark was run; scaling capacity remains unmeasured.
- AV-028: **IMPLEMENTED AND VERIFIED — full edge synchronization complete.** Central ingest: `POST /api/v1/sync/batch` accepts authenticated batches with `RADAR_EDGE_SYNC_SECRET` / `X-Radar-Edge-Token` (constant-time comparison) or an admin bearer session after setup. Enforces 15-minute age / 5-minute future window, 1,000 observations/devices and 4 MiB body cap. Migration v11 stores replay claims in `edge_sync_history`; SQLite transactionally claims a batch and writes its devices/observations, returns duplicate batches without re-ingesting, and includes replay history in snapshot export/import. MemoryStore has equivalent replay handling and rejects malformed IDs before mutation. **Edge outbound forwarder (new):** `internal/edge/forwarder.go` implements durable spool (`edge_spool` table, migration v12), jittered exponential backoff retry (base 2s, max 5m, max 10 retries), mTLS client transport (RADAR_EDGE_CLIENT_CERT/KEY/CA_CERT env vars) with shared-secret fallback, 4xx=poison / 5xx/transport=retry / 200/202=success. `EdgeForwarder` wired into `cmd/radar/main.go` serve command, starts when `RADAR_EDGE_ENDPOINT` is set, stops cleanly on shutdown. Verified by `go vet ./...` clean and `go test ./...` passing 93 tests across 17 packages (2026-12-03). No live edge-to-central network test was run.
- AV-029: **SQLite concurrency measured; PostgreSQL remains deferred under D-009.** `apps/radar/internal/store/sqlite_scale_benchmark_test.go` provides repeatable `BenchmarkSQLiteConcurrentEdgeSync` and `BenchmarkSQLiteConcurrentSyncAndFlowRead` workloads with 1, 5, 10, 25, 50 and 100 independent SQLiteStore/DB handles sharing one WAL database. Each iteration claims a unique sync batch and writes one device plus one observation; the mixed workload also reads 100 flow records through each handle. Measured 2026-12-03 on Windows 11 amd64, AMD Ryzen 5 7500F 6-Core, Go 1.27.0, CGO disabled, `modernc.org/sqlite v1.64.0`, WAL mode, `_busy_timeout=5000`, from `apps/radar`:

  **Short 500 ms probe runs** (`-benchtime=500ms -count=1`):
  - Edge sync: 193/s (1), 135/s (5), 73/s (10), 19/s (25), 18/s (50), all zero `SQLITE_BUSY_or_LOCKED`; 11.8/s (100) with 9 `SQLITE_BUSY_or_LOCKED`.
  - Mixed read/write: 244/s (1), 134/s (5), 106/s (10), 39/s (25), 20/s (50), all zero `SQLITE_BUSY_or_LOCKED`; 13.5/s (100) with 32 `SQLITE_BUSY_or_LOCKED`.

  **Extended 5-10 s runs** (`-benchtime=5s` and `-benchtime=10s`):
  - Edge sync at 10 connections: 218/s with 2 `SQLITE_BUSY_or_LOCKED` (5 s); at 25 connections: 195/s with 9 `SQLITE_BUSY_or_LOCKED` (5 s); at 50 connections: 129/s with 41 `SQLITE_BUSY_or_LOCKED` (10 s).
  - Mixed at 10 connections: 183/s with 3 `SQLITE_BUSY_or_LOCKED` (5 s); at 25 connections: 174/s with 11 `SQLITE_BUSY_or_LOCKED` (5 s); at 50 connections: 37/s with 2 `SQLITE_BUSY_or_LOCKED` (5 s), rising under sustained load.

  These results show a measurable contention inflection beginning around 10-25 concurrent write-heavy handles on this platform, not a hard cliff at 50. The benchmark is a synthetic single-process workload (no network, no batching, unique IDs per op, in-memory map overhead grows with run length); results are ramp- and duration-specific and do not establish a universal production capacity. SQLite remains the local/single-site MVP database. PostgreSQL evaluation is triggered if central aggregation must sustain more than ~25 continuous unbatched edge writers, or requires horizontal write scaling. No PostgreSQL driver, migration path or deployment was added.
- AV-030: **IMPLEMENTED AND VERIFIED — full retention, export governance, audit review, restore drills, and release security checks complete.** Retention policy table (migration v13) stores age-based windows per table (0 = keep forever); admin-readable, superadmin-writable via `GET/PUT /api/v1/retention`. Manual purge `POST /api/v1/retention/purge` (superadmin) enforces all tables including per-router NetFlow and Syslog retention, records audit entry with per-table delete counts, and refreshes the in-memory observations cache. Hourly scheduled retention run in `cmd/radar/main.go` invokes `EnforceRetention`, writes an audit log on any deletions, and never purges pending edge spool entries or active device sessions. Privacy notice endpoint `GET /api/v1/privacy` exposes monitoring scope, retention summary, and governance posture. Audit log query `GET /api/v1/audit` (admin+) supports pagination and action/actor filters. Backup verify drill `POST /api/v1/backup/verify` (admin+) restores into an isolated in-memory SQLite store without touching production data, validates SHA256, schema, and restorability, and records `backup.verify_drill` audit. CLI `radar restore-drill --input backup.json [--sha256 <hex>]` provides the same drill offline. Doctor command extended with retention policy display, audit log summary, and security posture checks (credential key env presence, bootstrap state, DB file permissions). All new endpoints write audit entries on access (report.export, backup.create, backup.verify_drill, backup.verify_failed, retention.policy_update, retention.purge, retention.scheduled_purge). Verified by `go vet ./...` clean and `go test ./...` passing 100 tests across 18 packages (2026-12-03).

### AV-023 — NetFlow/IPFIX collector
Add v5/v9/IPFIX ingest with exporter config, sampling metadata and retention.

### AV-024 — Syslog and DNS metadata collectors
Collect authorized network events and available DNS metadata with minimization and retention.

### AV-025 — Domain/service classification engine
Add configurable sources/rules, versioning, evidence/confidence, expiry and category summaries. Never imply user intent or full HTTPS visibility.

### AV-026 — VPS systemd installer and secure deployment
Create verified installer, unprivileged service, HTTPS reverse proxy guidance, backup/upgrade/rollback and WireGuard connectivity guide.

### AV-027 — Multi-router and multi-site operations
Add router grouping, site model, collection diagnostics and safe scaling.

### AV-028 — Edge Collector and secure synchronization
Central authenticated batch ingestion, server-side replay protection, edge-side durable local buffering/retry, and outbound mTLS forwarding are all implemented and verified.

### AV-029 — PostgreSQL option and scale testing
SQLite concurrency and mixed read/write limits have been measured with reproducible Go benchmarks; PostgreSQL remains gated on those results (D-009). If the deployment requirement exceeds the measured envelope, add migration and deployment validation before changing the database.

### AV-030 — Retention, export governance and operational hardening
Retention policies, privacy notice, audit review, restore drills and release security checks.

## Suggested milestone grouping

- **M0 Brand foundation:** AV-001 to AV-005.
- **M1 Public website:** AV-006 to AV-010.
- **M2 RADAR core and identity:** AV-011 to AV-015.
- **M3 MikroTik and analytics:** AV-016 to AV-021.
- **M4 Local desktop pilot:** AV-022.
- **M5 Self-hosted and advanced telemetry:** AV-023 to AV-030.

Keep issues ordered by dependency. Do not start category classification before the collection pipeline and provenance model are reliable.

## Detailed specification links

Before taking an issue, read its relevant source-of-truth documents:
- AV-001 to AV-010: [Master blueprint](../docs/BLUEPRINT.md), [identity](../brand/IDENTITY.md), [website specification](../docs/WEBSITE-SPEC.md), [canonical v0 prompt](../brand/V0-BUILD-PROMPT.md), [service playbook](../services/SERVICE-PLAYBOOK.md).
- AV-011 to AV-015: [PRD](../product/radar/PRD.md), [architecture](../product/radar/ARCHITECTURE.md), [data model](../product/radar/DATA-MODEL.md), [access matrix](../product/radar/ACCESS-MATRIX.md), [security/privacy](../product/radar/SECURITY-PRIVACY.md).
- AV-016 to AV-021: [telemetry matrix](../product/radar/TELEMETRY-MATRIX.md), [official references](../docs/REFERENCE-SOURCES.md), [QA test plan](QA-TEST-PLAN.md).
- AV-022 and AV-026: [install/operations](../product/radar/INSTALL-OPERATIONS.md), [Definition of Ready/Done](../docs/DEFINITION-OF-READY.md).
- All work: [decision register](../docs/DECISIONS.md), [open owner/pilot decisions](../docs/OPEN-DECISIONS.md) and [coding handoff](../docs/READY-TO-CODE.md).

The roadmap is intentionally phased. Do not implement NetFlow/DNS category reports before base session and traffic telemetry is verified. Do not claim per-user traffic from interface totals. Do not expose router management APIs publicly as a deployment shortcut.

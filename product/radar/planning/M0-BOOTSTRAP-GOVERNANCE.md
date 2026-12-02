# RADAR M0 — Bootstrap & Governance

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed milestone specification. No work authorized.

---

## 1. Milestone Scope

| Item | Value |
|---|---|
| **Milestone ID** | `radar-m0` |
| **Name** | Foundation Freeze |
| **Target** | P0 tasks T001–T014 complete |
| **Exit Gate** | Migration working, auth/RBAC complete, telemetry honest, security baseline, exact-SHA CI, OS artifacts |
| **Duration** | 4–6 focused engineering weeks |
| **Team** | Build (Go core), Quality (tests), Ops (CI/artifacts), Research (lab matrix start) |

---

## 2. Required Owner Decisions (Must Resolve Before Work Starts)

| Decision | ID | Required By | Default if Silent |
|---|---|---|---|
| Canonical live engine | OD-01 / D-R01 | M0 start | Go daemon only |
| Workbench scope for pilot | OD-02 / D-R03 | M0 T011 | Read-only mirror + sandbox |
| API versioning policy | OD-04 / D-R11 | M0 T009 | `/api/v1/` stable |
| Session model | OD-05 / D-R04 | M0 T007 | Secure cookies + CSRF |
| Router credential encryption | OD-06 / D-R05 | M0 T006 | Age/AEAD versioned keys |
| Password migration strategy | OD-07 | M0 T004 | Lazy rehash on login |
| Read-only enforcement tests | OD-08 / D-R06 | M0 T010 | Denylist + allowlist |
| Provenance envelope schema | OD-09 / D-R02 | M0 T009 | Required on every response |
| Freshness vocabulary | OD-10 | M0 T009 | LIVE/STALE/UNAVAILABLE/DEMO |
| Migration path | D-R08 | M0 T001–T003 | Legacy JSON preserved, SQLite migration at startup |
| CI/Artifact gates | D-R12 | M0 T013 | Exact-SHA CI, pinned toolchains, race detector |

---

## 3. Task Specifications (DAG Order)

### T001 — SQLite Migration Framework
- **Owner:** Build
- **Files:** `apps/radar/internal/storage/sqlite/*`, `apps/radar/internal/storage/migrations/*`
- **Acceptance:**
  - Schema creation with version table (`schema_version`, `applied_at`, `checksum`)
  - Up/down migration functions for each version
  - Idempotent apply; rollback tested
  - WAL mode enabled; busy timeout configured
  - Migration receipt written to DB and file (`migration-<timestamp>-v<N>.json`)

### T002 — Legacy JSON Loader Tool
- **Owner:** Build
- **Files:** `apps/radar/internal/storage/legacy/*`, `apps/radar/cmd/radar-migrate/*`
- **Acceptance:**
  - Reads legacy `data/radar-state.json` (v0.1.0 format)
  - Validates schema; rejects corrupted files with clear error
  - Transforms to SQLite schema (observations, devices, routers, sessions, audit)
  - Golden test fixtures: empty, minimal, full legacy state
  - CLI command: `radar migrate --from-json --legacy-path <path> --db-path <path>`
  - Legacy file **preserved** (never deleted)

### T003 — SQLite Integration & Migration Receipt
- **Owner:** Build
- **Depends On:** T001, T002
- **Files:** `apps/radar/internal/storage/*`, `apps/radar/internal/observation/*`, `apps/radar/internal/device/*`
- **Acceptance:**
  - Daemon starts from SQLite; no JSON writes in normal operation
  - Startup migration: if legacy file exists and DB empty, auto-run loader (T002)
  - Migration receipt recorded in `migration_history` table
  - All observation/device/router queries served from SQLite
  - Backup/restore CLI commands work against SQLite

### T004 — Argon2id + PBKDF2 Migration
- **Owner:** Build
- **Files:** `apps/radar/internal/auth/password.go`, `apps/radar/internal/auth/migration.go`
- **Acceptance:**
  - Argon2id parameters: memory=64MB, iterations=3, parallelism=4 (or documented rationale)
  - PBKDF2 verification still works for existing hashes
  - On successful login with PBKDF2 hash: rehash to Argon2id, update DB
  - Timing-safe comparison for both algorithms
  - No forced reset; lazy migration only (OD-07 default)

### T005 — Atomic Bootstrap + RBAC
- **Owner:** Build
- **Depends On:** T003, T004
- **Files:** `apps/radar/internal/auth/bootstrap.go`, `apps/radar/internal/auth/rbac.go`, `apps/radar/internal/api/routes_admin.go`
- **Acceptance:**
  - `POST /api/v1/bootstrap` creates Super Admin exactly once
  - Idempotent: second call returns 409 with audit reference
  - Bootstrap locked after success; `bootstrap_completed_at` timestamp
  - 5 roles: Super Admin, Admin, Analyst, Viewer, Member (scoped)
  - Server-side enforcement: every mutating route checks role/scope
  - No synthetic `local-unclaimed` identity; all requests require valid session

### T006 — AEAD Secret Lifecycle
- **Owner:** Build
- **Depends On:** T003
- **Files:** `apps/radar/internal/secrets/*`, `apps/radar/internal/router/credentials.go`
- **Acceptance:**
  - Age/AEAD encryption (or libsodium per OD-06) with versioned keys
  - Key stored outside DB (file: `secrets/keys/active.key`, backup: `secrets/keys/backup/`)
  - Router credentials encrypted at rest; decryption only in memory for API call
  - Key rotation CLI: `radar secrets rotate --new-key-path <path>`
  - Read-only least-privilege router account documented and tested

### T007 — Secure Cookies + CSRF + Session Model
- **Owner:** Build
- **Depends On:** T003, T005
- **Files:** `apps/radar/internal/auth/session.go`, `apps/radar/internal/auth/csrf.go`, `apps/radar/internal/api/middleware.go`
- **Acceptance:**
  - HttpOnly, Secure, SameSite=Lax cookies for session
  - CSRF token in double-submit cookie + header pattern
  - Session rotation on privilege change; 12h idle TTL, 30d absolute max
  - Rate limiting on auth endpoints (login, bootstrap)
  - `localStorage` bearer token **removed**; synthetic `local-unclaimed` **removed**
  - Wails desktop shell receives cookies via `webview` cookie manager

### T008 — Remove Fabricated DNS Bytes
- **Owner:** Build
- **Depends On:** T003
- **Files:** `apps/radar/internal/router/dns.go`, `apps/radar/internal/observation/aggregation.go`
- **Acceptance:**
  - DNS cache observations (`/ip dns cache print`) return domain, TTL, **no RxBytes/TxBytes**
  - Aggregation never produces traffic totals from DNS cache
  - Nullable fields for unknown byte counts; zero means measured zero
  - Provenance envelope on DNS responses: `source: "dns-cache"`, `confidence: 0.3–0.5`

### T009 — Provenance Envelope on Every Response
- **Owner:** Build
- **Depends On:** T003, T005
- **Files:** `apps/radar/internal/api/envelope.go`, all route handlers
- **Acceptance:**
  - Every JSON response wraps data in `{ data, provenance: { source, freshness, confidence, limitations, timestamp } }`
  - `source`: one of taxonomy in FEATURE-CAPABILITY-MATRIX.md
  - `freshness`: LIVE/STALE/UNAVAILABLE/DEMO (OD-10)
  - `confidence`: 0.0–1.0 per source-kind caps
  - `limitations`: array of strings (e.g., "DNS cache does not contain byte counts")
  - Required on **every** response (OD-09/D-R02 default)

### T010 — Read-Only Router Adapter Verified
- **Owner:** Build
- **Depends On:** T003, T006
- **Files:** `apps/radar/internal/router/client.go`, `apps/radar/internal/router/parser.go`, `apps/radar/internal/router/scripts.go`
- **Acceptance:**
  - Denylist of forbidden verbs: `set`, `add`, `remove`, `enable`, `disable`, `put`, `post`, `patch`
  - Allowlist of permitted read verbs: `print`, `get`, `export`
  - Parser rejects any response containing forbidden verbs
  - `generateMikrotikScript()` **removed** or returns read-only diagnostics only
  - Integration test against live RouterOS (lab) confirms no writes executed

### T011 — Workbench Boundary Enforcement
- **Owner:** Build
- **Depends On:** T005, T007
- **Files:** `apps/web/app/api/radar/route.ts`, `apps/radar/internal/api/routes_workbench.go`
- **Acceptance:**
  - Next.js bridge (`/api/radar`) returns `X-Data-Source: live|fallback` header
  - Fallback path returns seeded TS state with `provenance.source: "demo-seeded"`
  - **No** privileged operations forwarded without authenticated user session
  - `RADAR_API_TOKEN` env var **removed** or scoped to read-only endpoints only
  - Workbench UI displays "Demo Data" badge when `X-Data-Source: fallback`

### T012 — Adversarial Acceptance Tests
- **Owner:** Quality
- **Depends On:** T007, T008, T009, T010, T011
- **Files:** `apps/radar/internal/*/test/*`, `apps/radar/test/adversarial/*`
- **Acceptance:**
  - Telemetry correctness: interface counters delta math, no fabrication
  - Identity boundaries: Member cannot see other Member/Super Admin scopes
  - Fabricated traffic detection: DNS bytes, synthetic totals fail
  - Provenance presence: every response has envelope with valid fields
  - RBAC: 403 on every mutating route without valid role/scope
  - Run in CI; must pass for T013 gate

### T013 — Exact-SHA CI + Pinned Toolchains
- **Owner:** Ops
- **Depends On:** T012
- **Files:** `.github/workflows/*.yml`, `tools/versions.txt`, `go.work`, `package.json`
- **Acceptance:**
  - CI triggers on exact commit SHA (no branch glob)
  - Go toolchain pinned in `go.work` and CI (e.g., `go:1.23.2`)
  - Node/Bun toolchain pinned in `package.json` and CI
  - `go test -race ./...` passes
  - Artifact metadata: SHA256 checksums, SBOM (CycloneDX), build info
  - Green on exact commit SHA required for T014

### T014 — Signed OS Binaries + Wails Smoke Test
- **Owner:** Ops
- **Depends On:** T013
- **Files:** `apps/radar/wails.json`, `.github/workflows/release.yml`, `apps/radar/scripts/sign-*`
- **Acceptance:**
  - `wails build` produces signed binaries for Windows/macOS/Linux
  - Checksums (SHA256) published with release artifacts
  - Desktop smoke test: install → launch → daemon starts → UI loads → health endpoint responds
  - Auto-update awareness (not full auto-update): version check endpoint documented

---

## 4. M0 Exit Gate (All Required)

- [ ] Daemon starts from SQLite; no JSON writes in normal operation
- [ ] Super Admin creation is one-time and audited
- [ ] Every mutating route returns 403 without valid role/scope
- [ ] Router credentials are encrypted at rest with versioned keys
- [ ] DNS cache observations never produce traffic totals
- [ ] Workbench cannot invoke daemon admin actions without authenticated user session
- [ ] CI green on exact commit SHA; artifact metadata published
- [ ] Desktop package installs and launches the local daemon

---

## 5. Parallelization Notes

| Parallel Group | Tasks | Can Start After |
|---|---|---|
| A | T001, T002 | M0 start (OD-01, D-R01, D-R08 resolved) |
| B | T003 | A complete |
| C | T004, T006 | B complete (T004 also needs OD-07; T006 needs OD-06) |
| D | T005, T007 | B + C (T005 needs T004; T007 needs T005) |
| E | T008, T009 | B + D (T009 needs T005) |
| F | T010, T011 | B + C + D (T010 needs T006; T011 needs T005, T007) |
| G | T012 | E + F complete |
| H | T013 | G complete |
| I | T014 | H complete |

---

*This milestone spec is derived from read-only audit of IMPLEMENTATION-ROADMAP.md, OPEN-OWNER-DECISIONS.md, and FEATURE-CAPABILITY-MATRIX.md. No implementation changes were made.*
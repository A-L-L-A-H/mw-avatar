# RADAR — Current State Audit

**Product:** RADAR — Network Activity & Usage Analytics  
**Audited branch:** `planning/radar-audit-2026-12-02`  
**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062` (merge of PR #40 into `main`)  
**Remote:** `origin https://github.com/A-L-L-A-H/mw-avatar.git`  
**Workspace state:** clean tracked tree; untracked concurrent content `.plan/` and `docs/avatar-web/` belongs to other sessions and was left untouched  
**Product boundaries:** MikroTik-first, offline-first, laptop/local-install first; router integration read-only in MVP; not CALO, not E-ISP, not cloud-only SaaS  
**Evidence labels:** MEASURED (read from code/docs in this session) · SOURCE-REPORTED (stated by cited product doc) · ESTIMATED · UNKNOWN

---

## 1. VERDICT

RADAR's accepted intended architecture (Go modular monolith, embedded UI, SQLite/WAL/versioned migrations, Argon2id, secure sessions, read-only RouterOS integration, loopback default) is **documented but not yet implemented**. The audited tree runs a Go daemon (`apps/radar`) with atomic JSON snapshot persistence, PBKDF2-HMAC-SHA256 auth, bearer-token sessions in `localStorage`, incomplete RBAC, a plaintext router-credential env-var pattern, and a duplicating TypeScript engine/UI surface in `apps/web`. No router was contacted, no lab was run, no Docker/service was started. All findings below are plan-only; no implementation was changed.

## 2. Implementation Inventory (MEASURED from code read)

| Area | File(s) | Current state | Intended state (product docs) | Gap class |
|---|---|---|---|---|
| Core runtime | `apps/radar/cmd/radar/main.go`, `internal/` | Go HTTP daemon, `/api/v1/*`, embedded React/Vite UI | Go modular monolith, one runtime for local/desktop/VPS modes | Present, incomplete |
| UI surface | `apps/radar/internal/server/ui.go`, `@avatar/radar-ui` | Embedded inline UI + Vite build fallback; login token in `localStorage` | Embedded UI, secure session cookie, server-side RBAC | Partial |
| Next.js workbench / bridge | `apps/web/app/api/radar/route.ts` | `/api/radar` bridge; `tryGoDaemon` 2.5s timeout; falls back to seeded TS state; unauthenticated handler boundary; forwards privileged ops via shared `RADAR_API_TOKEN` | Integration adapter, not canonical RADAR API; must not masquerade seeded state as live | Gap |
| TS parity engine | `apps/web/lib/radar-engine.ts` | `RADAR_VERSION = '0.1.0'`, duplicate classification/parsing/analytics/report/fixtures/validation | Parity engine for browser sandbox; no Go↔TS golden parity tests | Gap |
| Persistence | `apps/radar/internal/store/memory.go` | Atomic JSON snapshot (tmp file `0o600` + rename, dir `0o750`); legacy v0.1.0 snapshot detected and preserved, not migrated; `maxStoredObservations = 2000` | SQLite with WAL and versioned migrations; backup/restore; legacy JSON→SQLite migration | Gap |
| Password hashing | `apps/radar/internal/auth/auth.go` | PBKDF2-HMAC-SHA256, 120,000 iterations (MEASURED) | Argon2id (SOURCE-REPORTED: PRD, ARCHITECTURE, SECURITY-PRIVACY) | Gap |
| Sessions | `apps/radar/internal/server/http.go`, `ui.go` | HMAC bearer token, 12h TTL, in-memory revocation; stored in browser `localStorage`; `requireAdminAuth` returns synthetic `local-unclaimed` claim and allows request when no superuser configured | Secure HttpOnly SameSite cookies, rotation after auth, rate limiting, CSRF, server-side RBAC on every protected route | Gap |
| Authorization | `apps/radar/internal/server/http.go` | Incomplete RBAC; static shared token treated as full admin | Super Admin/Admin/Analyst/Viewer/scoped Member enforced server-side | Gap |
| Router credentials | `apps/radar/internal/model/types.go` (`RouterProfile.PasswordEnvVar`), `internal/router/collector.go` | Runtime plaintext read from env var reference; no AEAD, no key lifecycle/rotation/backup/restore design | AEAD at rest; key outside DB; separate backup; read-only least-privilege router account | Gap |
| RouterOS connector | `apps/radar/internal/mikrotik/client.go` | REST client; DNS cache observations assigned fixed `RxBytes: 4096`, `TxBytes: 1024` (not measurements) | Verified API/API-SSL/REST adapter; capability/version discovery; no fabricated values | Gap |
| RouterOS script gen | `apps/web/lib/workshop-utils.ts` | `generateMikrotikScript()` emits `/ip dns set allow-remote-requests=yes cache-size=8192KiB` (generated command, no evidence any router was changed) | Read-only default; RADAR must not enable/reconfigure remote DNS automatically | Conflict with documented default |
| CI | `.github/workflows/ci.yml` | Bun `latest` + Go `-race` + Docker web image build; no RADAR release artifact/checksum pipeline | Versioned artifacts, checksum/signature, SBOM, reproducible build | Gap |
| Versions | `apps/radar/internal/model/types.go` `Version = "0.2.0"`; TS `RADAR_VERSION = '0.1.0'` | Go and TS versions diverge; no golden parity tests | Single canonical version contract | Gap |

## 3. Persistence Detail (MEASURED)

`MemoryStore` (`apps/radar/internal/store/memory.go`):
- `New(dataFile, seedDemo)` loads `StateSnapshot` JSON via `loadFromDisk()`; missing file is not an error.
- `persistLocked()` writes `dataFile + ".tmp` with mode `0o600`, then `os.Rename(tmp, dataFile)`; directory created `0o750`.
- `loadFromDisk()` detects legacy v0.1.0 snapshots (missing `Setup`) and preserves them (`LegacyDetected: true`); they are **not migrated** to SQLite.
- `CompleteSetup()` locks setup after first superuser; `ErrSetupAlreadyCompleted` on replay.
- Observations capped at `maxStoredObservations = 2000`; newest prepended, tail truncated.
- No schema version, no migrations, no backup/restore, no encryption-at-rest design, no key separation.

## 4. MikroTik Source Research (SOURCE-REPORTED — official docs only; no router contact, no lab, no performance measurements)

| Claim | Source | Confidence | Limitation |
|---|---|---|---|
| RouterOS API TCP 8728 / API-SSL 8729; plain API sends passwords plaintext | REFERENCE-SOURCES.md → help.mikrotik.com API page | HIGH | API-SSL cert behavior must be reviewed per build |
| REST available RouterOS v7.1beta4+; JSON wrapper around console API; HTTPS via www-ssl production path; HTTP warned against | REFERENCE-SOURCES.md → REST API page | HIGH | Exact paths/fields for DHCP/session/DNS/identity/RouterBOARD unverified |
| Built-in `read` group includes `reboot` and `sensitive` | MikroTik research | MEDIUM | Custom least-privilege account still required |
| Traffic Flow: NetFlow v1/v5/v9/IPFIX; CPU-processed traffic only; hardware-offloaded may be missing; active/idle defaults 30min/15s; UDP default 2055 | REFERENCE-SOURCES.md → Traffic Flow page | HIGH | Router CPU cost unknown; per-version variance |
| DHCP leases: time-bound device/network association, not human identity | REFERENCE-SOURCES.md → DHCP page | HIGH | MAC randomization, shared devices, IP reuse |
| HotSpot/PPP active sessions: username/address/MAC/session attributes when in use | REFERENCE-SOURCES.md → HotSpot/PPP pages | MEDIUM | Exact API/REST exposure, counters, universal history semantics lab-gated |
| Interface counters are aggregate interface totals, never per-device evidence | Product docs (TELEMETRY-MATRIX, DATA-MODEL) | HIGH | Cannot fairly allocate to devices |
| RADIUS accounting/interim updates documented; universal Start/Interim/Stop attr set unverified | MikroTik research | MEDIUM | Requires existing/deployed RADIUS accounting path |
| RouterOS DNS cache: no verified complete per-client query history; doesn't prove which client queried a name or when | MikroTik research | HIGH | DNS/domain != page access or content consumption |
| Syslog: event-dependent/incomplete; default remote action has no server; UDP may lose; TCP/TLS buffering/cert limits; debug logs may expose sensitive | MikroTik research | MEDIUM | Not a complete packet/accounting history |
| "External collectors provide more complete telemetry" — unverified as a general claim | MikroTik research | LOW | Needs lab matrix |
| Exact endpoints, fields, polling rates/cost, RouterOS-version compatibility, User Manager behavior, RADIUS field sets, topology/offload effects | — | UNKNOWN | Isolated lab matrix required (D-022) |

## 5. Discrepancies vs Accepted Product Documentation

| Doc | Intended (SOURCE-REPORTED) | Audited reality (MEASURED) | Severity |
|---|---|---|---|
| ARCHITECTURE.md | SQLite WAL + versioned migrations | Atomic JSON snapshot, no migration target | P0 |
| PRD.md / SECURITY-PRIVACY.md | Argon2id hashing | PBKDF2-HMAC-SHA256 120k | P0 |
| PRD.md / SECURITY-PRIVACY.md | Secure cookie sessions, CSRF, server-side RBAC | Bearer token in `localStorage`; `local-unclaimed` synthetic claim; incomplete RBAC; static shared token full admin | P0 |
| SECURITY-PRIVACY.md | AEAD credentials, key outside DB, separate backup | `PasswordEnvVar` runtime plaintext reference; no AEAD/key lifecycle/rotation/backup/restore | P0 |
| TELEMETRY-MATRIX.md / PRD.md | Interface totals stay interface totals; no per-device invention | `client.go` assigns fixed DNS byte values; `workshop-utils.ts` generates a DNS config-changing command | P0 |
| DECISIONS.md D-011 | Read-only router integration in MVP | Generated script includes `/ip dns set allow-remote-requests=yes` (command only, no evidence of router change) | P1 |
| roadmap/ISSUES.md | AV-001–AV-015 marked "Done" | Implementation does not yet match SQLite/Argon2id/secure-session/audit/encryption acceptance criteria; "Done" statuses unverified | P1 |
| DECISIONS.md D-020 | Marketing site and RADAR app separate deployables | `apps/web` `/api/radar` bridge falls back to seeded TS state, can look functional without live daemon data | P1 |

## 6. Existing GitHub Backlog State (MEASURED via GitHub API)

- 111 total repository issues; 42 title-match RADAR/AV issues (#1–#39) plus E-ISP RADAR-overlap issues #58, #60, #73.
- AV-001–AV-030 all exist as issues; AV-020 has a closed duplicate (#28) pointing to canonical open #29.
- Umbrella issues: #1 [META] AVATAR ecosystem/RADAR MVP delivery; #2 AV-001–AV-005; #3 AV-006–AV-010; #4 AV-011–AV-015; #5 AV-016–AV-021; #6 AV-022; #7 AV-023–AV-025; #8 AV-026.
- ISSUES.md marks AV-001–AV-015 as "Done" and AV-016–AV-030 as open/expansion; those statuses are **not verified against implementation** (see discrepancies above).
- Milestones: 19 exist, all E-ISP/CALO (P0/P1/P2 and M0–M15); **no RADAR milestone exists**.
- Labels exist: `component:radar`, `priority:p0/p1/p2`, `type:*`, `product:e-isp`, `product:calo`; **no `product:radar` label**.
- GitHub write access is authenticated (`repo` scope); no issue/milestone creation was attempted in this audit.

## 7. Scorecard

Scale 0–10. Weights total 100%.

| Dimension | Weight | Score | Weighted | Evidence / key gap |
|---|---|---|---|---|
| Architecture fidelity to docs | 20 | 4 | 0.80 | Go monolith present; SQLite/Argon2id/secure sessions/audit/encryption missing |
| Persistence correctness | 15 | 3 | 0.45 | Atomic JSON snapshot works; no migrations, backup/restore, schema version |
| Authentication & sessions | 15 | 3 | 0.45 | PBKDF2 + bearer token work; Argon2id, secure cookies, CSRF, rotation missing |
| Authorization | 15 | 2 | 0.30 | Incomplete RBAC; synthetic `local-unclaimed` bypass; shared token full admin |
| Router credential protection | 10 | 2 | 0.20 | Plaintext env-var pattern; no AEAD, key separation, rotation, backup/restore |
| Telemetry truth / privacy | 10 | 3 | 0.30 | Fixed DNS byte values; generated config-changing command; interface-totals rule documented but violated in code |
| CI / release hygiene | 10 | 4 | 0.40 | Go `-race`, Bun lint/tests, Docker build present; no RADAR artifact/checksum pipeline |
| Backlog traceability | 5 | 6 | 0.30 | AV-001–AV-030 issues exist; #28→#29 duplicate resolved; statuses unverified |
| **TOTAL** | **100** | | **3.70** | WEAK — major gaps; plan-only, no implementation performed |

Confidence: High (based on direct code reads and GitHub API inventory).

## 8. Statistics

- Tracked RADAR-related files in tree at audited SHA: 127 under `apps/` + `product/radar/*` (MEASURED via `git ls-tree`).
- RADAR/AV issues: 30 (AV-001–AV-030) open except #28 closed duplicate; E-ISP overlaps #58/#60/#73 open (MEASURED via GitHub API).
- Milestones: 19 total, 0 RADAR (MEASURED via GitHub API).
- Labels relevant to RADAR: `component:radar`, `priority:p0/p1/p2`, `type:feature/engineering/security/testing/documentation` exist; `product:radar` missing (MEASURED).
- Code findings: 1 persistence gap, 2 auth/session gaps, 3 authorization gaps, 1 secrets gap, 2 telemetry-truth gaps, 1 bridge/fallback gap, 1 version-divergence gap (MEASURED).

## 9. Risks / Open Items

- Treating ISSUES.md "Done" markers (AV-001–AV-015) as evidence of implemented acceptance criteria would be false progress; they require verification against code (P1).
- The `apps/web` seeded-TypeScript fallback can make the workbench look functional while showing no live daemon data — risk of false "live" impressions in demos (P1).
- Fixed `RxBytes: 4096`/`TxBytes: 1024` DNS values must never be presented as measured traffic (P0).
- The generated `/ip dns set allow-remote-requests=yes` command conflicts with the documented read-only default even though no router change is evidenced (P1).
- MikroTik endpoint/field/compat claims remain UNKNOWN until an isolated lab matrix (D-022); no public compatibility claims should be made (P1).
- No backup/restore, no encryption-at-rest, no key lifecycle — data-loss and credential-exposure risk before pilot (P0).

## 10. Delivery

- No commits, pushes, PRs, issues, or milestones were created in this audit.
- Branch `planning/radar-audit-2026-12-02` at audited SHA `09496ba`; concurrent untracked content (`.plan/`, `docs/avatar-web/`) preserved.
- Next action: write `ARCHITECTURE-REVIEW.md` and the remaining planning documents, then reconcile GitHub backlog (labels/milestones/duplicates) before any issue creation.

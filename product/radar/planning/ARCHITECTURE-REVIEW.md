# RADAR Architecture Review

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed recommendation. No implementation authorized.

---

## 1. Accepted Baseline: ADR-001 (Hybrid Modular Monolith + Local Go Daemons)

**Source:** `docs/architecture/ARCHITECTURE_DECISION_RECORDS/ADR-001-hybrid-modular-monolith-plus-local-go-daemons.md`

- **Accepted:** Hybrid Next.js/cloud surface + local Go daemons
- **TypeScript parity engines** retained for browser sandboxes
- **Embedded UI** in Go daemon for desktop/local deployments
- **SQLite/WAL** with versioned migrations
- **Argon2id** password hashing
- **Secure cookie sessions** with CSRF
- **Read-only RouterOS** integration in MVP

---

## 2. Current Implementation State (MEASURED)

| Layer | Audited State | Intended State (ADR-001) | Gap |
|---|---|---|---|
| Core runtime | Go HTTP daemon (`apps/radar`) | Go modular monolith, one runtime for local/desktop/VPS | Present, incomplete |
| UI surface | Embedded inline UI + Vite fallback; `localStorage` bearer token | Embedded UI, secure session cookie, server-side RBAC | Partial |
| Next.js workbench | `/api/radar` bridge; 2.5s timeout; falls back to seeded TS state; forwards privileged ops via `RADAR_API_TOKEN` | Integration adapter only; must not masquerade seeded state as live | Gap |
| TS parity engine | `RADAR_VERSION = '0.1.0'`, duplicate classification/analytics/reports | Parity engine for browser sandbox; **golden parity tests required** | Gap |
| Persistence | Atomic JSON snapshot (tmp + rename); legacy v0.1.0 preserved, not migrated; cap 2000 obs | SQLite WAL + versioned migrations; backup/restore; legacy JSON→SQLite migration | **P0 Gap** |
| Password hashing | PBKDF2-HMAC-SHA256, 120k iterations | Argon2id | **P0 Gap** |
| Sessions | HMAC bearer token, 12h TTL, in-memory revocation; `localStorage`; synthetic `local-unclaimed` bypass | Secure HttpOnly SameSite cookies, rotation, rate limiting, CSRF, server-side RBAC | **P0 Gap** |
| Authorization | Incomplete RBAC; static shared token = full admin | Super Admin/Admin/Analyst/Viewer/scoped Member enforced server-side | **P0 Gap** |
| Router credentials | Runtime plaintext env-var reference (`PasswordEnvVar`); no AEAD | AEAD at rest; key outside DB; separate backup; read-only least-privilege account | **P0 Gap** |
| RouterOS connector | REST client; DNS cache assigned fixed `RxBytes: 4096`, `TxBytes: 1024` | Verified API/API-SSL/REST adapter; capability discovery; no fabricated values | **P0 Gap** |
| RouterOS script gen | `generateMikrotikScript()` emits `/ip dns set allow-remote-requests=yes cache-size=8192KiB` | Read-only default; must not enable/reconfigure remote DNS automatically | **P1 Conflict** |
| CI | Bun `latest` + Go `-race` + Docker web image build | Versioned artifacts, checksum/signature, SBOM, reproducible build | Gap |
| Versions | Go `0.2.0`; TS `0.1.0` | Single canonical version contract | Gap |

---

## 3. Architecture Recommendation

### 3.1 Preserve D-006: Go Modular Monolith (Not Rust Rewrite)

**Decision:** Keep Go modular monolith as canonical local runtime.

**Rationale:**
- ADR-001 accepted this topology; no evidence it fails the product constraints
- Rust rewrite would discard working Go daemon, embedded UI, JSON persistence, auth scaffold
- Go standard library covers HTTP, crypto, SQLite, JSON, templating — no framework lock-in
- Desktop packaging via Wails (D-008) uses Go core directly
- Migration cost of Rust rewrite is unjustified for a local-first MVP

**Evidence against rewrite:**
- No performance bottleneck demonstrated in local-first scope
- No memory safety incidents in audited Go code
- TypeScript parity engine already exists for browser sandbox
- E-ISP and CALO have their own Go services; consistency matters

### 3.2 Resolve Go/TypeScript Overlap

**Current conflict:** Two live engines claim to be "the RADAR API"

| Engine | Location | Role | Canonical? |
|---|---|---|---|
| Go daemon | `apps/radar` | Local runtime, embedded UI, desktop, VPS | **YES** |
| TS parity engine | `apps/web/lib/radar-engine.ts` | Browser sandbox, marketing demos | **SANDBOX ONLY** |
| Next.js bridge | `apps/web/app/api/radar/route.ts` | Proxy to Go daemon + seeded fallback | **ADAPTER ONLY** |

**Required resolution (D-R01, D-R03, D-R07, D-R10):**
1. Go daemon = **sole canonical runtime** for all local/desktop/VPS deployments
2. Next.js bridge = **read-only proxy** with explicit `X-Data-Source: live|fallback` header; never forwards privileged ops without user session
3. TS parity engine = **sandbox/demo only**; golden parity tests against Go daemon required before any workbench reuse
4. Version contract: single source of truth in Go; TS reads at build time

### 3.3 Desktop Shell Decision (OD-03)

**Default per OPEN-OWNER-DECISIONS.md:** Wails around Go core (D-008)

**Supporting evidence:**
- Go daemon already builds standalone binary; Wails wraps it without Electron overhead
- Embedded React UI (`@avatar/radar-ui`) already compiles to static assets
- `localStorage` bearer token issue (F-03) is resolved by secure cookies in Go daemon
- No Electron dependency reduces binary size and attack surface

---

## 4. Named Gaps from CURRENT-STATE-AUDIT.md

| ID | Finding | Severity | Resolution Task |
|---|---|---|---|
| F-01 | JSON persistence vs SQLite | P0 | T001–T003 |
| F-02 | PBKDF2 vs Argon2id | P0 | T004 |
| F-03 | localStorage bearer vs secure cookies | P0 | T007 |
| F-04 | Synthetic bootstrap identity | P0 | T005 |
| F-05 | Workbench privileged proxy | P0 | T011 |
| F-06 | Router secret lifecycle | P0 | T006 |
| F-07 | Generated DNS write command | P1 | T010 + D-R06 |
| F-08 | Fabricated DNS bytes | P0 | T008 |
| F-09 | Engine parity/drift | P1 | T105 |
| F-10 | Unvalidated compatibility | P1 | T102 |

---

## 5. Verification of Acceptance Criteria

- [x] **D-006 Go modular monolith is preserved** — Recommended as canonical runtime; no Rust rewrite proposed
- [x] **No Rust rewrite is proposed** — Explicitly rejected; migration cost unjustified
- [x] **Current Go/TypeScript overlap is named** — Three-engine conflict documented with resolution path

---

*This review is derived from read-only code inspection and ADR-001. No implementation changes were made.*
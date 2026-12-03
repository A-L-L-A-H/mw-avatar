# RADAR — API & UI Ownership

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed ownership model. No implementation authorized.

---

## 1. Ownership Principles

| Principle | Enforcement |
|---|---|
| Single canonical owner per API surface | Go daemon owns all `/api/v1/*` |
| UI consumes API; does not define it | Next.js workbench is a consumer |
| Provenance envelope is part of API contract | Go daemon enforces; workbench passes through |
| No duplicate business logic | Classification, aggregation, auth in Go only |
| Workbench is read-only mirror + sandbox | D-R03, D-R10 |

---

## 2. API Ownership Map

| Surface | Owner | Technology | Scope |
|---|---|---|---|
| `/api/v1/*` (all) | Go daemon (`apps/radar`) | Go 1.23+ | Canonical API; all business logic, auth, RBAC, provenance |
| `/api/radar/*` (Next.js bridge) | Next.js workbench (`apps/web`) | TypeScript/Next.js | Read-only proxy; fallback to seeded TS state; `X-Data-Source` header |
| `/api/v2/*` (future) | Go daemon | Go | Breaking changes only; D-R11 |

### Go Daemon API Responsibilities (Canonical)

- Authentication, sessions, CSRF, RBAC
- Bootstrap (one-time Super Admin)
- Router profiles, credentials, diagnostics, discovery
- Telemetry collection, aggregation, classification
- Identity, attribution, NetworkSession
- Reports, CSV export
- Audit logging, diagnostics
- Provenance envelope on every response
- Version contract

### Next.js Workbench API Responsibilities (Proxy Only)

- `GET /api/radar/*` → forwards to Go daemon with user session
- Returns `X-Data-Source: live` when Go daemon responds
- Returns `X-Data-Source: fallback` with seeded TS state when Go unavailable
- **Never** forwards privileged operations without authenticated session
- **Never** modifies provenance envelope
- **Never** implements business logic (classification, aggregation, auth)

---

## 3. UI Package Ownership

| Package | Owner | Technology | Purpose |
|---|---|---|---|
| `@avatar/radar-ui` | Go daemon (embedded) | React + Vite | Embedded UI for Go daemon, Wails desktop |
| `@avatar/ui` | Shared | React | Design tokens, primitives (used by both) |
| `apps/web` (Next.js) | Workbench | Next.js 14+ | Marketing site + workbench proxy UI |

### Embedded UI (`@avatar/radar-ui`)

- **Built by:** Go daemon build (`wails build` / `go generate`)
- **Served by:** Go daemon HTTP handler (`/ui/*`, `/` → index.html)
- **Auth:** Secure cookies from Go daemon
- **API calls:** Direct to `/api/v1/*` (same origin)
- **No** `localStorage` bearer tokens

### Workbench UI (`apps/web`)

- **Built by:** `bun run build` / `next build`
- **Served by:** Next.js (Vercel/standalone)
- **Auth:** Proxies cookies to Go daemon
- **API calls:** Via `/api/radar/*` proxy
- **Shows:** "Demo Data" badge when `X-Data-Source: fallback`

---

## 4. Shared Contracts (Single Source of Truth)

| Contract | Location | Owned By | Consumers |
|---|---|---|---|
| API OpenAPI spec | `apps/radar/docs/api/openapi.yaml` | Go daemon | Workbench, TS engine, external |
| Provenance envelope schema | `apps/radar/internal/api/envelope.go` | Go daemon | All API responses |
| Version | `apps/radar/internal/version/version.go` | Go daemon | Workbench, TS engine, Wails |
| Classification rules | `apps/radar/internal/classification/rules/` | Go daemon | TS engine (build-time copy) |
| RBAC role definitions | `apps/radar/internal/auth/rbac.go` | Go daemon | Workbench (read-only for UI) |

### Contract Enforcement

- Go daemon **generates** OpenAPI spec from code (not hand-written)
- Workbench **consumes** OpenAPI spec for TypeScript client generation
- TS parity engine **imports** classification rules at build time only
- Wails build **embeds** `@avatar/radar-ui` built from same source

---

## 5. Anti-Patterns (Explicitly Forbidden)

| Anti-Pattern | Forbidden Because |
|---|---|
| Workbench implements auth/RBAC | Duplicate logic; security boundary violation |
| Workbench modifies provenance | Breaks contract; fake data |
| TS engine runs live in production | Dual-engine ambiguity (D-R01, D-R10) |
| Go daemon calls workbench API | Circular dependency |
| Separate version in workbench | Version drift |
| Workbench writes to router | Read-only MVP (D-002, D-004) |

---

## 6. Verification Checklist

- [x] Go daemon owns all `/api/v1/*`
- [x] Workbench is read-only proxy with `X-Data-Source` header
- [x] Embedded UI served by Go daemon, uses secure cookies
- [x] Single version source in Go daemon
- [x] OpenAPI spec generated from Go, consumed by workbench
- [x] No business logic in workbench or TS engine
- [x] Classification rules single source in Go
- [x] RBAC enforced only in Go daemon

---

*This ownership model is derived from read-only audit of ADR-001, ARCHITECTURE-REVIEW.md, and OPEN-OWNER-DECISIONS.md. No implementation changes were made.*
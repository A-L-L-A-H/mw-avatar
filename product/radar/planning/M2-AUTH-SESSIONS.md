# RADAR M2 — Auth & Sessions

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed milestone specification. No work authorized.

---

## 1. Milestone Scope

| Item | Value |
|---|---|
| **Milestone ID** | `radar-m2` |
| **Name** | Auth & Sessions |
| **Target** | AV-013, AV-014, AV-015, AV-016, AV-017, AV-023 complete |
| **Exit Gate** | Argon2id, secure cookies, CSRF, RBAC 5 roles, Member accounts, audit log, router profiles, connection diagnostics, RouterOS capability discovery |
| **Duration** | 3–5 weeks after M1 |
| **Team** | Build, Security, Quality, Ops |

---

## 2. Required Owner Decisions

| Decision | ID | Required By | Default if Silent |
|---|---|---|---|
| Session model | OD-05 / D-R04 | All tasks | Secure cookies + CSRF |
| Router credential encryption | OD-06 / D-R05 | T203, T204 | Age/AEAD versioned keys |
| Password migration strategy | OD-07 | T201 | Lazy rehash on login |
| Read-only enforcement tests | OD-08 / D-R06 | T205 | Denylist + allowlist |

---

## 3. Task Specifications

### T201 — Argon2id Implementation & PBKDF2 Migration
- **Maps to:** AV-014 (partial), AV-013 (bootstrap uses it)
- **Owner:** Build
- **Depends On:** M1 complete
- **Files:** `apps/radar/internal/auth/password.go`, `apps/radar/internal/auth/migration.go`
- **Acceptance:**
  - Argon2id: memory=64MB, iterations=3, parallelism=4 (documented)
  - PBKDF2 verification works for existing hashes
  - Lazy rehash on successful login (OD-07 default)
  - Timing-safe comparison for both
  - No forced reset at pilot start

### T202 — Secure Cookie Sessions + CSRF + RBAC
- **Maps to:** AV-014
- **Owner:** Build
- **Depends On:** M1 complete
- **Files:** `apps/radar/internal/auth/session.go`, `apps/radar/internal/auth/csrf.go`, `apps/radar/internal/auth/rbac.go`, `apps/radar/internal/api/middleware.go`
- **Acceptance:**
  - HttpOnly, Secure, SameSite=Lax session cookies
  - CSRF double-submit cookie + header
  - Session rotation on privilege change
  - 12h idle TTL, 30d absolute max
  - Rate limiting on auth endpoints
  - 5 roles enforced server-side on every mutating route
  - `localStorage` bearer and `local-unclaimed` removed

### T203 — Audit Logging & Encrypted Router Secret Storage
- **Maps to:** AV-015
- **Owner:** Build
- **Depends On:** M1 complete, T201
- **Files:** `apps/radar/internal/audit/*`, `apps/radar/internal/secrets/*`, `apps/radar/internal/router/credentials.go`
- **Acceptance:**
  - Append-only audit log: actor, action, resource, timestamp, outcome, provenance
  - PII redaction in logs (MAC, IP, credentials)
  - AEAD encryption for router credentials (Age or libsodium per OD-06)
  - Versioned keys; active key outside DB
  - Separate backup key; rotation CLI
  - Read-only least-privilege router account tested

### T204 — Router Profiles & Connection Diagnostics
- **Maps to:** AV-016
- **Owner:** Build
- **Depends On:** M1 complete, T203
- **Files:** `apps/radar/internal/router/profile.go`, `apps/radar/internal/router/diagnostics.go`, `apps/radar/internal/api/routes_routers.go`
- **Acceptance:**
  - CRUD for router profiles (name, address, credentials ref, protocol, TLS config)
  - Credentials stored encrypted (T203)
  - `POST /api/v1/routers/:id/test` runs connection diagnostics
  - Diagnostics: latency, auth success, API capability, TLS verification
  - Results returned with provenance envelope
  - No write operations in diagnostics

### T205 — RouterOS Capability & Version Discovery
- **Maps to:** AV-017
- **Owner:** Build
- **Depends On:** M1 complete, T204
- **Files:** `apps/radar/internal/router/discovery.go`, `apps/radar/internal/router/client.go`
- **Acceptance:**
  - Detects API / API-SSL / REST availability
  - Reads RouterOS version, build time, architecture
  - Capability flags: `has-api`, `has-api-ssl`, `has-rest`, `has-ipv6`, `has-dns-cache`, `has-hotspot`, `has-pppoe`
  - Results cached with TTL; provenance envelope includes `source: "router-discovery"`
  - Graceful degradation when capabilities missing

### T206 — Atomic Super Admin Bootstrap
- **Maps to:** AV-013
- **Owner:** Build
- **Depends On:** M1 complete, T201
- **Files:** `apps/radar/internal/auth/bootstrap.go`, `apps/radar/internal/api/routes_admin.go`
- **Acceptance:**
  - `POST /api/v1/bootstrap` creates Super Admin exactly once
  - Idempotent: second call returns 409 with audit reference
  - Locked after success; `bootstrap_completed_at` timestamp
  - Uses Argon2id from T201
  - Audit log entry with provenance

---

## 4. M2 Exit Gate (All Required)

- [ ] Argon2id hashing with PBKDF2 lazy migration
- [ ] Secure cookies, CSRF, rate limiting active
- [ ] 5 roles enforced server-side on every mutating route
- [ ] Member accounts with scoped access working
- [ ] Audit logging with PII redaction
- [ ] Router credentials encrypted at rest with versioned keys
- [ ] Router profiles CRUD + connection diagnostics
- [ ] RouterOS capability/version discovery working
- [ ] Atomic bootstrap one-time, audited

---

## 5. Parallelization

| Group | Tasks | Can Start After |
|---|---|---|
| A | T201, T206 | M1 complete (T206 needs T201) |
| B | T202 | M1 complete |
| C | T203 | M1 complete, T201 |
| D | T204 | M1 complete, T203 |
| E | T205 | M1 complete, T204 |

---

*This milestone spec is derived from read-only audit of OPEN-OWNER-DECISIONS.md and roadmap/ISSUES.md. No implementation changes were made.*
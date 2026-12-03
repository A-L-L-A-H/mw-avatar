# RADAR — Security Gap Analysis

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed analysis. No implementation authorized.

---

## 1. Current Security Posture (Measured)

| Area | Current State | Target State | Gap Severity |
|---|---|---|---|
| **Password Hashing** | PBKDF2-HMAC-SHA256, 120k iterations | Argon2id (memory=64MB, iter=3, parallelism=4) | P0 |
| **Session Management** | HMAC bearer token, 12h TTL, in-memory revocation, `localStorage` | Secure HttpOnly SameSite cookies, CSRF, rotation, rate limiting | P0 |
| **RBAC** | Incomplete; static shared token = full admin | 5 roles enforced server-side on every mutating route | P0 |
| **Router Credentials** | Plaintext env-var reference (`PasswordEnvVar`) | AEAD encryption, versioned keys, key outside DB, read-only least-privilege account | P0 |
| **Router Adapter** | Generates write commands (`/ip dns set allow-remote-requests=yes`) | Read-only verified: denylist + allowlist, parser rejects writes | P0 |
| **Workbench Proxy** | Forwards privileged ops via `RADAR_API_TOKEN` | Read-only mirror; no privileged forwarding without user session | P0 |
| **Telemetry Fabrication** | DNS cache assigned fixed `RxBytes: 4096`, `TxBytes: 1024` | No fabricated values; nullable fields; provenance envelope | P0 |
| **Transport** | HTTP in development; no TLS enforced | HTTPS in production; TLS cert management | P1 |
| **Secret Rotation** | None | Key rotation CLI, versioned keys, backup key | P1 |
| **Audit Logging** | None | Append-only, PII redaction, provenance | P1 |
| **CSRF Protection** | None | Double-submit cookie + header | P1 |
| **Rate Limiting** | None on auth endpoints | Login/bootstrap rate limiting | P1 |

---

## 2. Gap Details with Remediation Tasks

### SG-01: Password Hashing (P0)
- **Finding:** PBKDF2 used instead of Argon2id (D-010 accepted)
- **Risk:** Weaker resistance to GPU/ASIC cracking
- **Remediation:** T004 — Argon2id with PBKDF2 lazy migration
- **Verification:** Timing-safe compare; golden tests

### SG-02: Session Management (P0)
- **Finding:** Bearer token in `localStorage`; synthetic `local-unclaimed` bypass
- **Risk:** XSS steals tokens; unauthenticated access via synthetic identity
- **Remediation:** T007 — Secure cookies, CSRF, remove `localStorage` bearer
- **Verification:** No `localStorage` token in UI; CSRF tests pass

### SG-03: RBAC Incomplete (P0)
- **Finding:** Static shared token grants full admin; no role checks on routes
- **Risk:** Any authenticated request = admin; no Member scope isolation
- **Remediation:** T005, T202 — 5 roles, server-side enforcement on every mutating route
- **Verification:** 403 on mutating routes without valid role/scope

### SG-04: Router Credentials Plaintext (P0)
- **Finding:** `PasswordEnvVar` references plaintext env var; no encryption at rest
- **Risk:** Credentials exposed in memory, logs, backups, DB
- **Remediation:** T006, T203 — AEAD encryption, versioned keys, key outside DB
- **Verification:** Encrypted at rest; decryption only in-memory for API call

### SG-05: Router Adapter Generates Writes (P0)
- **Finding:** `generateMikrotikScript()` emits `/ip dns set allow-remote-requests=yes cache-size=8192KiB`
- **Risk:** Violates read-only MVP (D-002, D-004); unintended router config changes
- **Remediation:** T010 — Remove write verbs; denylist + allowlist; parser rejects writes
- **Verification:** Integration test against lab router confirms no writes

### SG-06: Workbench Privileged Proxy (P0)
- **Finding:** Next.js bridge forwards admin ops via `RADAR_API_TOKEN` env var
- **Risk:** Workbench (public-facing) can invoke daemon admin actions
- **Remediation:** T011 — Read-only mirror; `X-Data-Source` header; no privileged forwarding without user session
- **Verification:** Workbench cannot call admin endpoints without auth session

### SG-07: Fabricated Telemetry Values (P0)
- **Finding:** DNS cache observations assigned `RxBytes: 4096`, `TxBytes: 1024`
- **Risk:** False traffic data; violates telemetry honesty (D-013, D-014)
- **Remediation:** T008 — Remove fabricated bytes; nullable fields; provenance with limitations
- **Verification:** DNS responses never contain byte totals; adversarial tests fail on fabrication

### SG-08: No HTTPS Enforcement (P1)
- **Finding:** HTTP in development; no TLS cert management
- **Risk:** Credentials and data in transit unencrypted
- **Remediation:** T014 (Wails), T601 (release) — HTTPS enforcement, cert management
- **Verification:** Production daemons only listen on HTTPS

### SG-09: No Secret Rotation (P1)
- **Finding:** No key rotation mechanism for router credential encryption
- **Risk:** Long-lived keys; compromise = all credentials exposed
- **Remediation:** T006, T203 — Key rotation CLI, versioned keys, backup key
- **Verification:** Rotation CLI works; old key decrypts, new key encrypts

### SG-10: No Audit Logging (P1)
- **Finding:** No audit trail for auth, admin actions, router access
- **Risk:** No accountability; cannot investigate incidents
- **Remediation:** T203 — Append-only audit log, PII redaction, provenance
- **Verification:** All mutating actions logged; PII redacted

### SG-11: No CSRF Protection (P1)
- **Finding:** No CSRF tokens on state-changing endpoints
- **Risk:** Cross-site request forgery on admin actions
- **Remediation:** T007 — Double-submit cookie + header pattern
- **Verification:** CSRF token required on all mutating routes

### SG-12: No Rate Limiting (P1)
- **Finding:** Unlimited login/bootstrap attempts
- **Risk:** Brute force on Super Admin bootstrap and login
- **Remediation:** T007 — Rate limiting on auth endpoints
- **Verification:** 429 after threshold; exponential backoff

---

## 3. Threat Model Summary

| Threat | Likelihood | Impact | Mitigation |
|---|---|---|---|
| Router credential theft from DB/backup | HIGH | CRITICAL | AEAD encryption, key outside DB (SG-04) |
| Unintended router config change | HIGH | HIGH | Read-only adapter verified (SG-05) |
| Workbench used as admin backdoor | MEDIUM | HIGH | Workbench boundary enforcement (SG-06) |
| Session hijack via XSS | MEDIUM | HIGH | Secure HttpOnly cookies (SG-02) |
| Privilege escalation via missing RBAC | HIGH | HIGH | Server-side RBAC on every route (SG-03) |
| Brute force bootstrap/login | MEDIUM | MEDIUM | Rate limiting (SG-12) |
| CSRF on admin actions | LOW | HIGH | CSRF tokens (SG-11) |
| Audit gap for compliance | MEDIUM | MEDIUM | Append-only audit log (SG-10) |
| Telemetry data integrity | HIGH | MEDIUM | No fabrication, provenance (SG-07) |
| TLS downgrade / MITM | MEDIUM | HIGH | HTTPS enforcement (SG-08) |

---

## 4. Security Gates (Must Pass Before Pilot)

| Gate | Tasks | Evidence |
|---|---|---|
| **Auth Baseline** | T004, T005, T007, T201, T202 | Argon2id, RBAC 5 roles, secure cookies, CSRF, rate limiting |
| **Secret Baseline** | T006, T203 | AEAD encryption, versioned keys, key outside DB, rotation CLI |
| **Router Adapter** | T010, T301 | Denylist+allowlist, parser tests, lab integration test |
| **Workbench Boundary** | T011 | `X-Data-Source` header, no privileged forwarding |
| **Telemetry Honesty** | T008, T401, T405 | No fabricated values, adversarial tests |
| **Audit Trail** | T203 | Append-only log, PII redaction |
| **Transport Security** | T014, T601 | HTTPS, signed binaries, cert management |

---

## 5. Verification Checklist

- [x] All P0 gaps mapped to T001–T014
- [x] All P1 gaps mapped to M2/M6 tasks
- [x] Threat model covers auth, router, workbench, telemetry, transport
- [x] Security gates defined with task mapping
- [x] No fabricated values in analysis

---

*This analysis is derived from read-only audit of CURRENT-STATE-AUDIT.md (F-01 through F-10), ADR-001, and OPEN-OWNER-DECISIONS.md. No implementation changes were made.*
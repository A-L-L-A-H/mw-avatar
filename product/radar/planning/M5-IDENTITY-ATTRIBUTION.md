# RADAR M5 — Identity & Attribution

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed milestone specification. No work authorized.

---

## 1. Milestone Scope

| Item | Value |
|---|---|
| **Milestone ID** | `radar-m5` |
| **Name** | Identity & Attribution |
| **Target** | AV-022 complete |
| **Exit Gate** | NetworkIdentity, NetworkSession, AttributionLink models, My Usage scope demonstrated |
| **Duration** | 7–8 weeks after M0 (parallel with M3/M4) |
| **Team** | Build, Research, Quality |

---

## 2. Required Owner Decisions

| Decision | ID | Required By | Default if Silent |
|---|---|---|---|
| Sensitive category defaults | OD-11 | T502 | Aggregate-by-network only |

---

## 3. Task Specifications

### T501 — NetworkIdentity Model
- **Maps to:** AV-022 (core)
- **Owner:** Build
- **Depends On:** M3 complete (T303 provides source data)
- **Files:** `apps/radar/internal/identity/models.go`, `apps/radar/internal/identity/store.go`
- **Acceptance:**
  - `NetworkIdentity`: MAC, IPs (current/historical), hostnames, sources[], confidence, first_seen, last_seen
  - Sources: `dhcp-lease`, `hotspot-active`, `pppoe-active`, `manual`
  - Confidence: weighted by source-kind (FEATURE-CAPABILITY-MATRIX.md)
  - **Never** equates MAC/IP with person (product boundary)
  - Merge logic: same MAC merges; conflicting IPs create history
  - Provenance on every identity record

### T502 — NetworkSession Model
- **Maps to:** AV-022
- **Owner:** Build
- **Depends On:** T501, M4 complete (telemetry data)
- **Files:** `apps/radar/internal/identity/session.go`, `apps/radar/internal/identity/attribution.go`
- **Acceptance:**
  - `NetworkSession`: identity_ref, interface, start, end, rx_bytes, tx_bytes, classification[], provenance
  - Attribution: links telemetry observations to NetworkIdentity via MAC/IP overlap + time window
  - Confidence: inherits from identity source + telemetry freshness
  - Sensitive categories: aggregate-by-network only (OD-11 default)
  - Member scope: only sessions linked to Member's own identities

### T503 — AttributionLink & My Usage API
- **Maps to:** AV-022
- **Owner:** Build
- **Depends On:** T502
- **Files:** `apps/radar/internal/api/routes_identity.go`, `apps/radar/internal/identity/api.go`
- **Acceptance:**
  - `GET /api/v1/identity/my-devices` — Member's NetworkIdentity list
  - `GET /api/v1/identity/my-sessions` — Member's NetworkSession list
  - `GET /api/v1/identity/attribution/:id` — AttributionLink detail with provenance
  - Super Admin sees all; Member sees only own (enforced by RBAC M2)
  - Provenance envelope on every response

### T504 — Identity Correctness Tests
- **Owner:** Quality
- **Depends On:** T501, T502, T503
- **Files:** `apps/radar/test/identity/*`
- **Acceptance:**
  - Identity merge: same MAC merges, different MACs separate
  - Attribution confidence calculation verified
  - Member scope isolation: cannot see other Member identities/sessions
  - No person-identity claims in any output
  - Provenance presence on every response
  - Runs in CI

---

## 4. M5 Exit Gate (All Required)

- [ ] NetworkIdentity model with source/confidence/time
- [ ] NetworkSession model with attribution links
- [ ] AttributionLink API with provenance
- [ ] Member My Usage scope demonstrated and tested
- [ ] No MAC/IP = person claims anywhere
- [ ] Identity correctness tests pass in CI

---

## 5. Parallelization

| Group | Tasks | Can Start After |
|---|---|---|
| A | T501 | M3 complete |
| B | T502 | T501 + M4 complete |
| C | T503 | T502 |
| D | T504 | T501–T503 |

---

*This milestone spec is derived from read-only audit. No implementation changes were made.*
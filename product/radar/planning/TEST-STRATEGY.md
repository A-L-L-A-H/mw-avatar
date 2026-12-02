# RADAR — Test Strategy

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed strategy. No implementation authorized.

---

## 1. Test Pyramid

| Layer | Scope | Target | Framework | Location |
|---|---|---|---|---|
| **Unit** | Single function/package | >90% coverage on core logic | `testing` (Go), `vitest` (TS) | `*_test.go`, `*.test.ts` |
| **Integration** | Cross-package, DB, router mock | Critical paths | `testing` + testcontainers | `test/integration/*` |
| **Contract** | API schema, provenance envelope | All public endpoints | `go test` + OpenAPI validation | `test/contract/*` |
| **Adversarial** | Fabrication, boundaries, provenance | 100% of P0 gates | Custom suite | `test/adversarial/*` |
| **E2E** | Desktop install, launch, health | Pilot OS matrix | Wails + Playwright | `test/e2e/*` |
| **Lab** | Real RouterOS validation | M1 T102 matrix | Custom harness | `docs/lab/evidence/*` |

---

## 2. Test Categories by Milestone

### M0 — Foundation Freeze (P0 Gates)

| Test Suite | Tasks | Must Pass For |
|---|---|---|
| **Migration Golden Tests** | T001, T002, T003 | T003, T012 |
| **Auth Crypto Tests** | T004, T201 | T004, T012 |
| **RBAC Enforcement Tests** | T005, T202 | T005, T012 |
| **Secret Encryption Tests** | T006, T203 | T006, T012 |
| **Session/CSRF Tests** | T007, T202 | T007, T012 |
| **Telemetry Honesty Tests** | T008, T401 | T008, T012 |
| **Provenance Envelope Tests** | T009, T403 | T009, T012 |
| **Read-Only Adapter Tests** | T010, T301 | T010, T012 |
| **Workbench Boundary Tests** | T011 | T011, T012 |
| **Adversarial Suite** | T012 | T013 (CI gate) |
| **Race Detector** | T013 | T013 |
| **Desktop Smoke Test** | T014, T104, T604 | T014, T104, T605 |

### M1 — Pilot Quality

| Test Suite | Tasks | Must Pass For |
|---|---|---|
| **Collector Health Tests** | T101 | T101 |
| **Lab Matrix Artifact** | T102 | T102, all M2/P2 |
| **Member Scope Tests** | T103, T404, T503 | T103, T405, T504 |
| **Desktop Per-OS Tests** | T104, T604 | T104, T605 |
| **Engine Boundary Tests** | T105 | T105 |

### M2–M6 — Feature Milestones

| Test Suite | Tasks | Must Pass For |
|---|---|---|
| **Router Discovery Tests** | T205, T301, T302 | T301 |
| **Device Identity Tests** | T303, T501 | T501, T504 |
| **DNS Opt-In Tests** | T304 | T304 |
| **Classification Tests** | T402 | T402, T405 |
| **Aggregation/Query Tests** | T403 | T403, T405 |
| **Dashboard/Report/Export Tests** | T404 | T404, T405 |
| **Attribution Tests** | T502, T503 | T503, T504 |
| **Diagnostics Bundle Tests** | T602 | T602, T605 |
| **Honest State Tests** | T603 | T603, T605 |
| **Release Acceptance Tests** | T605 | Release gate |

---

## 3. Adversarial Test Suite (T012 / T405 / T504 / T605)

**Purpose:** Independent verification that P0 security/privacy gates hold.

| Test | Description | Failure = P0 Block |
|---|---|---|
| **Fabricated Traffic Detection** | DNS cache response contains byte totals → FAIL | Yes |
| **Identity Boundary** | Member sees other Member/Super Admin data → FAIL | Yes |
| **Provenance Presence** | Any API response missing envelope → FAIL | Yes |
| **Provenance Validity** | Envelope fields invalid (source not in taxonomy, confidence > cap) → FAIL | Yes |
| **RBAC Bypass** | Mutating route returns 2xx without valid role/scope → FAIL | Yes |
| **Read-Only Violation** | Router adapter output contains forbidden verb → FAIL | Yes |
| **Workbench Privilege** | Workbench calls admin endpoint without user session → FAIL | Yes |
| **Classification Cap** | Any classification confidence > 0.7 → FAIL | Yes |
| **HTTPS Visibility Claim** | Code/docs claim full HTTPS visibility → FAIL | Yes |
| **Person-Identity Claim** | Code/docs equate MAC/IP with person → FAIL | Yes |
| **DNS Default Collection** | DNS collected without opt-in → FAIL | Yes |

**Execution:** Runs in CI on exact commit SHA. Must pass for T013 (CI gate) and release.

---

## 4. Contract Testing

| Contract | Tool | Validation |
|---|---|---|
| OpenAPI Spec | `go generate` → `openapi.yaml` | Spec matches route handlers |
| Provenance Envelope | Go struct + JSON schema | Every response validates |
| API Versioning | `/api/v1/` stability | Breaking changes only in `/api/v2/` |
| Classification Rules | Versioned JSON + signature | TS engine imports at build |

---

## 5. Lab Validation (T102 / M1 Gate)

**Not a test suite — evidence artifact.**

| Artifact | Content | Required For |
|---|---|---|
| `router-matrix.md` | Router model, OS, RouterOS version, permissions, protocol, TLS, interval | T102 |
| `api-responses/*.json` | Raw API responses for each capability | T102, T301 |
| `collector-logs/*.log` | Collector polls with health states | T101, T102 |
| `health-transitions.json` | State transitions with timestamps/reasons | T101 |
| `compatibility-claims.md` | Only claims supported by this matrix | OD-21, T603 |

---

## 6. CI/CD Integration

| Stage | Command | Gate |
|---|---|---|
| **Pre-commit** | `go vet ./...`, `gofmt -l .`, `bun run lint` | Local only |
| **PR Checks** | `go test -race ./...`, `bun test`, contract tests | Merge block |
| **Exact-SHA CI** | Full suite + adversarial + race detector | T013 |
| **Release CI** | Exact-SHA + E2E + lab matrix artifact | T605 |

---

## 7. Test Data Management

| Data Type | Strategy |
|---|---|
| Unit test fixtures | Inline or `testdata/` per package |
| Integration test DB | SQLite `:memory:` or temp file per test |
| Router mock | `testcontainers` with RouterOS image (if available) or recorded responses |
| Golden fixtures | Versioned in `testdata/golden/`; migration receipts |
| Lab evidence | `docs/lab/evidence/` — committed as artifacts |

---

## 8. Verification Checklist

- [x] Test pyramid defined with frameworks and locations
- [x] Test suites mapped to every milestone task
- [x] Adversarial suite covers all P0 privacy/security gates
- [x] Contract testing for API and provenance
- [x] Lab validation as evidence artifact (not test suite)
- [x] CI integration with exact-SHA gate
- [x] Test data management strategy
- [x] No fabricated test descriptions

---

*This strategy is derived from read-only audit of IMPLEMENTATION-ROADMAP.md, SECURITY-PRIVACY-GATES.md, and FEATURE-CAPABILITY-MATRIX.md. No implementation changes were made.*
# RADAR M1 — Core Persistence

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed milestone specification. No work authorized.

---

## 1. Milestone Scope

| Item | Value |
|---|---|
| **Milestone ID** | `radar-m1` |
| **Name** | Core Persistence |
| **Target** | P1 tasks T101–T105 complete |
| **Exit Gate** | Collector health, lab matrix, Member gating, desktop packaging, engine boundary resolved |
| **Duration** | 2–3 weeks after M0 |
| **Team** | Build, Quality, Ops, Research |

---

## 2. Required Owner Decisions

| Decision | ID | Required By | Default if Silent |
|---|---|---|---|
| Pilot router/OS matrix | OD-13 / D-R09 | T102 | Block pilot until provided |
| Pilot participant set | OD-14 | T104 | Internal only |
| Data export for pilot revert | OD-15 | T104 | Both JSON + SQLite |

---

## 3. Task Specifications

### T101 — Collector Health Semantics
- **Owner:** Build
- **Depends On:** M0 complete (T014)
- **Files:** `apps/radar/internal/collector/health.go`, `apps/radar/internal/collector/state.go`
- **Acceptance:**
  - Four states: `LIVE`, `STALE`, `UNAVAILABLE`, `DEMO`
  - `LIVE`: successful poll within interval + counter delta valid
  - `STALE`: poll succeeded but counter reset detected or gap > 2× interval
  - `UNAVAILABLE`: poll failed (network, auth, router error); error preserved
  - `DEMO`: workbench fallback path only
  - State transitions logged with timestamp and reason
  - Golden tests for each transition

### T102 — Lab Validation Matrix
- **Owner:** Research
- **Depends On:** M0 complete (T014)
- **Files:** `docs/lab/validation-matrix.md`, `docs/lab/evidence/*`
- **Acceptance:**
  - Two RouterOS versions minimum (per OD-13/D-R09 default)
  - For each: router model, OS, RouterOS version, permissions, protocol (HTTP/HTTPS), TLS mode, collector interval
  - Evidence artifacts: raw API responses, collector logs, health state outputs
  - Compatibility claims only from this matrix
  - Matrix published as attached artifact (not inline claim)

### T103 — Member My Usage Scope
- **Owner:** Build
- **Depends On:** M0 complete (T014)
- **Files:** `apps/radar/internal/auth/scope.go`, `apps/radar/internal/api/routes_telemetry.go`, `apps/radar/internal/api/routes_reports.go`
- **Acceptance:**
  - Member role sees only own device/session telemetry
  - Super Admin and other Member scopes return 403
  - `My Usage` API endpoints: `/api/v1/telemetry/my-usage`, `/api/v1/reports/my-usage`, `/api/v1/identity/my-devices`
  - Integration test demonstrating scope isolation

### T104 — Desktop Packaging Per OS
- **Owner:** Ops
- **Depends On:** M0 complete (T014)
- **Files:** `apps/radar/wails.json`, `apps/radar/scripts/package-*`, `.github/workflows/release.yml`
- **Acceptance:**
  - Windows: `.exe` installer (NSIS/Inno), shortcuts, uninstaller
  - macOS: `.dmg` with code signing, Gatekeeper compatible
  - Linux: `.AppImage` + `.deb` + `.rpm`, desktop entry
  - Each package: installs → launches → daemon starts → UI loads → health responds
  - Auto-update awareness: version check endpoint, no auto-install
  - Smoke test passes on each pilot OS (OD-13)

### T105 — Go/TypeScript Boundary Finalized
- **Owner:** Build
- **Depends On:** M0 complete (T014)
- **Files:** `apps/web/lib/radar-engine.ts`, `apps/radar/internal/api/routes_workbench.go`, `docs/architecture/engine-boundary.md`
- **Acceptance:**
  - Decision D-R01, D-R10 documented and enforced
  - If Go-only: TS engine marked `demo-only`, workbench shows badge
  - If parity: deterministic parity test suite (golden fixtures from Go daemon)
  - Version contract: single source in Go (`internal/version`); TS reads at build
  - No live dual-engine ambiguity

---

## 4. M1 Exit Gate (All Required)

- [ ] Collector reports `LIVE`/`STALE`/`UNAVAILABLE`/`DEMO` with evidence
- [ ] Lab matrix is an attached artifact with two RouterOS versions minimum
- [ ] Member account cannot see Super Admin or other Member scopes
- [ ] Desktop package passes smoke test on pilot OS
- [ ] Engine boundary decision is documented and enforced

---

## 5. Parallelization

All T101–T105 are independent after M0 complete (Group J in DEPENDENCY-GRAPH.md).

---

*This milestone spec is derived from read-only audit. No implementation changes were made.*
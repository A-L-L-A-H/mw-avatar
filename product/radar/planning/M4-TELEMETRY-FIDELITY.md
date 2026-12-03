# RADAR M4 — Telemetry Fidelity

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed milestone specification. No work authorized.

---

## 1. Milestone Scope

| Item | Value |
|---|---|
| **Milestone ID** | `radar-m4` |
| **Name** | Telemetry Fidelity |
| **Target** | AV-007, AV-009, AV-010, AV-020, AV-021 complete |
| **Exit Gate** | Classification, aggregation, freshness, source-kind, no fabricated bytes, dashboard, reports, CSV export, provenance |
| **Duration** | 5–7 weeks after M3 |
| **Team** | Build, Research, Quality, Ops |

---

## 2. Required Owner Decisions

| Decision | ID | Required By | Default if Silent |
|---|---|---|---|
| Provenance envelope schema | OD-09 / D-R02 | All tasks | Required on every response |
| Freshness vocabulary | OD-10 | All tasks | LIVE/STALE/UNAVAILABLE/DEMO |
| Sensitive category defaults | OD-11 | T403 | Aggregate-by-network only |

---

## 3. Task Specifications

### T401 — Bounded Traffic Collection & Aggregation
- **Maps to:** AV-020 (canonical `#29`)
- **Owner:** Build
- **Depends On:** M3 complete
- **Files:** `apps/radar/internal/collector/poller.go`, `apps/radar/internal/observation/aggregation.go`
- **Acceptance:**
  - Bounded polling: configurable interval (default 60s), max concurrent polls
  - Counter delta math: 32/64-bit wrap, reset detection, negative delta handling
  - Per-interface time-series: Rx/Tx bytes, packets, errors, drops
  - Aggregation windows: 1m, 5m, 1h, 24h with provenance
  - Health state per collector (LIVE/STALE/UNAVAILABLE)
  - No fabrication: zero/unset != fabricated; nullable fields

### T402 — Classification Engine (Evidence-Based)
- **Maps to:** AV-025 (P2 but foundational for M4)
- **Owner:** Research + Build
- **Depends On:** M3 complete
- **Files:** `apps/radar/internal/classification/*`, `apps/radar/internal/classification/rules/`
- **Acceptance:**
  - Rule-based classification: domain lists, port patterns, SNI (when available)
  - Evidence/confidence per classification (max 0.7 per FEATURE-CAPABILITY-MATRIX.md)
  - No HTTPS visibility claim; UNKNOWN default for encrypted
  - Rule feeds: versioned, signed, updateable
  - Provenance: `source: "classification"`, `confidence`, `evidence: ["domain:netflix.com", "port:443"]`
  - Extensible for M2 NetFlow/syslog enrichment

### T403 — Aggregation & Freshness API
- **Maps to:** AV-007, AV-009, AV-010
- **Owner:** Build
- **Depends On:** T401
- **Files:** `apps/radar/internal/api/routes_telemetry.go`, `apps/radar/internal/observation/query.go`
- **Acceptance:**
  - `GET /api/v1/telemetry/summary` — network-level aggregates with provenance
  - `GET /api/v1/telemetry/interfaces/:id` — per-interface time series
  - `GET /api/v1/telemetry/devices/:id` — per-device (opt-in attribution)
  - Query params: `window`, `interval`, `freshness`
  - Response includes provenance envelope on every entry
  - Freshness values: LIVE/STALE/UNAVAILABLE/DEMO (OD-10)
  - Sensitive categories: aggregate-by-network only (OD-11 default)

### T404 — Dashboard, Reports & CSV Export
- **Maps to:** AV-021
- **Owner:** Build
- **Depends On:** T403
- **Files:** `apps/web/app/dashboard/*`, `apps/radar/internal/api/routes_reports.go`, `apps/radar/internal/reports/*`
- **Acceptance:**
  - Dashboard: real-time interface health, top talkers, classification breakdown
  - Member `My Usage` scope enforced (M1 T103)
  - Reports: daily/weekly/monthly with provenance
  - CSV export: `GET /api/v1/reports/export?format=csv&window=...`
  - Export includes provenance columns (source, freshness, confidence, limitations)
  - No synthetic data in exports

### T405 — Telemetry Correctness Tests
- **Owner:** Quality
- **Depends On:** T401, T402, T403, T404
- **Files:** `apps/radar/test/telemetry/*`
- **Acceptance:**
  - Counter wrap/Reset detection golden tests
  - Classification confidence caps enforced
  - Provenance presence on every response
  - Fabricated traffic detection: DNS bytes, synthetic totals fail
  - Member scope isolation in telemetry/reports
  - Runs in CI; must pass

---

## 4. M4 Exit Gate (All Required)

- [ ] Bounded polling with counter delta math correct
- [ ] Classification evidence-based, confidence caps enforced, no HTTPS claim
- [ ] Aggregation API with provenance on every entry
- [ ] Dashboard + reports + CSV export with provenance
- [ ] Member `My Usage` scope enforced in telemetry
- [ ] Adversarial telemetry tests pass in CI

---

## 5. Parallelization

| Group | Tasks | Can Start After |
|---|---|---|
| A | T401, T402 | M3 complete |
| B | T403 | T401 complete |
| C | T404 | T403 complete |
| D | T405 | T401–T404 complete |

---

*This milestone spec is derived from read-only audit. No implementation changes were made.*
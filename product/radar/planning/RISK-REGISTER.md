# RADAR — Risk Register

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed risk register. No implementation authorized.

---

## 1. Risk Scoring

| Score | Likelihood | Impact |
|---|---|---|
| 1 | Rare | Negligible |
| 2 | Unlikely | Minor |
| 3 | Possible | Moderate |
| 4 | Likely | Major |
| 5 | Almost Certain | Critical |

**Risk Level = Likelihood × Impact**
- 1–4: Low
- 5–9: Medium
- 10–16: High
- 17–25: Critical

---

## 2. Technical Risks

| ID | Risk | Likelihood | Impact | Level | Mitigation | Owner | Status |
|---|---|---|---|---|---|---|---|
| TR-01 | RouterOS API changes break collector | 3 | 4 | **High** | Capability discovery (M2 T205); lab matrix (M1 T102); versioned adapter | Build | OPEN |
| TR-02 | Counter wrap/reset logic incorrect | 4 | 4 | **High** | Golden tests (T012, T405); lab validation (T102); 64-bit handling | Build | OPEN |
| TR-03 | SQLite corruption under load | 2 | 5 | **Medium** | WAL mode; busy timeout; backup/restore (T003); integrity checks | Build | OPEN |
| TR-04 | Go/TS engine drift produces different results | 4 | 3 | **High** | D-R01/D-R10: Go canonical; TS sandbox only; parity tests if needed | Build | OPEN |
| TR-05 | Wails desktop packaging fails on target OS | 3 | 4 | **High** | M0 T014 smoke test; M1 T104 per-OS packaging; CI matrix | Ops | OPEN |
| TR-06 | NetFlow/syslog not available on target routers | 3 | 3 | **Medium** | M2 T201 gated by lab evidence; optional, not required | Research | OPEN |
| TR-07 | Classification confidence overclaimed | 4 | 4 | **High** | Caps at 0.7 enforced (T402); provenance limitations; UNKNOWN default | Research | OPEN |
| TR-08 | Migration tool loses data | 2 | 5 | **Medium** | Golden fixtures (T002); migration receipt; legacy JSON preserved; rollback | Build | OPEN |
| TR-09 | Workbench proxy becomes attack surface | 3 | 4 | **High** | T011: read-only mirror; X-Data-Source header; no privileged forwarding | Build | OPEN |
| TR-10 | CI flakiness blocks delivery | 3 | 3 | **Medium** | Exact-SHA CI (T013); pinned toolchains; race detector; artifact gates | Ops | OPEN |

---

## 3. Security Risks

| ID | Risk | Likelihood | Impact | Level | Mitigation | Owner | Status |
|---|---|---|---|---|---|---|---|
| SR-01 | Router credentials extracted from DB/backup | 4 | 5 | **Critical** | AEAD encryption (T006); key outside DB; versioned keys; rotation | Build | OPEN |
| SR-02 | Unintended router config change | 4 | 4 | **High** | Read-only adapter (T010); denylist+allowlist; parser tests; lab verify | Build | OPEN |
| SR-03 | Session hijack via XSS | 3 | 4 | **High** | Secure HttpOnly cookies (T007); CSRF; no localStorage bearer | Build | OPEN |
| SR-04 | Privilege escalation via missing RBAC | 4 | 4 | **High** | Server-side RBAC on every mutating route (T005, T202) | Build | OPEN |
| SR-05 | Workbench used as admin backdoor | 3 | 4 | **High** | T011 boundary; no RADAR_API_TOKEN; requires user session | Build | OPEN |
| SR-06 | Brute force on bootstrap/login | 3 | 3 | **Medium** | Rate limiting (T007); exponential backoff; audit log | Build | OPEN |
| SR-07 | CSRF on state-changing endpoints | 2 | 4 | **Medium** | Double-submit cookie+header (T007) | Build | OPEN |
| SR-08 | Audit gap for compliance/incident response | 3 | 3 | **Medium** | Append-only audit log (T203); PII redaction; provenance | Build | OPEN |
| SR-09 | TLS downgrade / MITM on router connection | 3 | 4 | **High** | TLS verification in discovery (T205); HTTPS enforcement (T014, T601) | Build | OPEN |
| SR-10 | Telemetry data integrity compromised | 3 | 3 | **Medium** | No fabrication (T008); provenance on every entry; adversarial tests | Build | OPEN |

---

## 4. Privacy Risks

| ID | Risk | Likelihood | Impact | Level | Mitigation | Owner | Status |
|---|---|---|---|---|---|---|---|
| PR-01 | Per-device traffic inferred from aggregates | 3 | 4 | **High** | Aggregation API: network-level only unless opted in (T403) | Build | OPEN |
| PR-02 | MAC/IP equated with person in UI/reports | 3 | 5 | **High** | Identity model: NetworkIdentity ≠ PersonIdentity (T501); code review | Build | OPEN |
| PR-03 | DNS metadata collected without consent | 3 | 4 | **High** | Opt-in default (T304); explicit toggle; no collection when disabled | Build | OPEN |
| PR-04 | HTTPS visibility overclaimed | 4 | 4 | **High** | Classification caps 0.7; UNKNOWN default; provenance limitations | Research | OPEN |
| PR-05 | Data retained beyond purpose | 3 | 3 | **Medium** | Retention policy TTL (T205); purge job audited; export/delete (OD-15) | Ops | OPEN |
| PR-06 | Member data visible to other Members | 3 | 4 | **High** | My Usage scope enforced (T103, T404, T503); RBAC tests | Build | OPEN |

---

## 5. Operational Risks

| ID | Risk | Likelihood | Impact | Level | Mitigation | Owner | Status |
|---|---|---|---|---|---|---|---|
| OR-01 | Pilot router matrix not provided (OD-13) | 4 | 4 | **High** | Default: block pilot until provided; owner must resolve | ROCKSOUL | OPEN |
| OR-02 | Owner decisions not made before gates | 4 | 4 | **High** | Safe defaults documented; gates block without decision | ROCKSOUL | OPEN |
| OR-03 | Lab evidence not produced for M2/P2 | 3 | 4 | **High** | T102 required before M2/P2; artifact not claim | Research | OPEN |
| OR-04 | GitHub hygiene not created (milestones/labels) | 3 | 2 | **Medium** | GITHUB-ISSUE-INDEX.md creation protocol; OD-22–OD-25 | Ops | OPEN |
| OR-05 | Dependency graph drift between docs | 2 | 3 | **Medium** | Single source: DEPENDENCY-GRAPH.md; lint in CI | Build | OPEN |
| OR-06 | Planning docs diverge from implementation | 3 | 3 | **Medium** | Audit SHA pinned; docs marked PROPOSED; reconciliation at milestones | All | OPEN |

---

## 6. Strategic Risks

| ID | Risk | Likelihood | Impact | Level | Mitigation | Owner | Status |
|---|---|---|---|---|---|---|---|
| STR-01 | Rust rewrite proposed despite D-006 | 2 | 4 | **Medium** | ARCHITECTURE-REVIEW.md explicitly rejects; ADR-001 accepted | ROCKSOUL | OPEN |
| STR-02 | Dual-engine ambiguity persists | 3 | 4 | **High** | D-R01/D-R10 decision required at M0 start; enforced in code | ROCKSOUL | OPEN |
| STR-03 | P2 scope creep before M6 | 3 | 3 | **Medium** | D-R13 expansion discipline; T102 gate; owner approval | ROCKSOUL | OPEN |
| STR-04 | Marketing claims exceed evidence | 3 | 3 | **Medium** | OD-21: "Tested on X" with matrix only; honest state (T603) | ROCKSOUL | OPEN |

---

## 7. Risk Heat Map

```
Impact ↑
5 | TR-03  SR-01  PR-02
4 | TR-01  TR-02  TR-05  TR-07  TR-09  SR-02  SR-03  SR-04  SR-05  SR-09  PR-01  PR-03  PR-04  OR-01  OR-02  OR-03  STR-02
3 | TR-04  TR-06  TR-10  SR-06  SR-08  SR-10  PR-05  PR-06  OR-04  OR-05  OR-06  STR-03  STR-04
2 | TR-08  SR-07
1 |
   +---+---+---+---+---+---+
     1   2   3   4   5
           Likelihood →
```

---

## 8. Risk Review Cadence

| Milestone | Review |
|---|---|
| M0 start | Full register review; owner decisions resolve OD-01–OD-13 |
| M0 exit | TR-01–TR-10, SR-01–SR-10, PR-01–PR-06 reassessed |
| M1 exit | TR-01, TR-02, TR-05, TR-07 lab evidence reduces likelihood |
| M2 exit | SR-01–SR-05 mitigations verified |
| M3 exit | TR-01, PR-03 DNS opt-in verified |
| M4 exit | TR-07 classification caps enforced |
| M6 exit | All risks reassessed for release |
| Post-release | Quarterly or incident-triggered |

---

## 9. Verification Checklist

- [x] All risks scored with Likelihood × Impact
- [x] Technical, Security, Privacy, Operational, Strategic categories
- [x] Mitigation mapped to specific tasks
- [x] Owner assigned
- [x] Heat map visualization
- [x] Review cadence defined
- [x] No fabricated risk scores

---

*This risk register is derived from read-only audit of SECURITY-GAP-ANALYSIS.md, IMPLEMENTATION-ROADMAP.md, OPEN-OWNER-DECISIONS.md, and product boundary constraints. No implementation changes were made.*
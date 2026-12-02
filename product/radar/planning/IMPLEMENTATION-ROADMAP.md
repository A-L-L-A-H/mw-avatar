# RADAR — Implementation Roadmap

- **Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
- **Status:** proposed sequencing. No work is authorized by this document.

## 1. Milestone structure

| Milestone | Name | Target | Exit gate |
|---|---|---|---|
| M0 | Foundation freeze | P0 tasks T001–T014 | Migration working, auth/RBAC complete, telemetry honest, security baseline, exact-SHA CI, OS artifacts. |
| M1 | Pilot quality | P1 tasks T101–T105 | Collector health, lab matrix, Member gating, desktop packaging, engine boundary resolved. |
| M2 | Telemetry expansion | P2 tasks T201–T205 | Flow/syslog/DNS/category depth, VPS installer, PostgreSQL, edge collector, retention. |

## 2. M0 — Foundation freeze (P0 pilot gate)

**Duration estimate:** 4–6 focused engineering weeks with the full security scope.  
**Team:** Build (Go core), Quality (tests), Ops (CI/artifacts), Research (lab matrix start).

### Must-ship items (in DAG order)

1. **T001 + T002 + T003** — SQLite migration framework, legacy JSON tool, integration. Legacy file preserved; daemon serves from SQLite.
2. **T004** — Argon2id with PBKDF2 migration on login.
3. **T005** — Atomic bootstrap + server-side RBAC. No synthetic claims.
4. **T006** — AEAD secret lifecycle for router credentials.
5. **T007** — Secure cookie/CSRF/session model; `localStorage` bearer removed.
6. **T008** — Remove fabricated DNS bytes; nullable fields.
7. **T009** — Provenance envelope on every API response.
8. **T010** — Read-only router adapter verified (no write verbs in output; parser tests).
9. **T011** — Workbench boundary: privileged proxy removed or requires user auth + scope.
10. **T012** — Adversarial acceptance tests (telemetry correctness, identity boundaries, fabricated traffic detection, provenance presence).
11. **T013** — Exact-SHA CI with pinned toolchains; race detector clean.
12. **T014** — Signed OS binaries, checksums, Wails desktop smoke test.

### M0 acceptance (all required)

- Daemon starts from SQLite; no JSON writes.
- Super Admin creation is one-time and audited.
- Every mutating route returns 403 without valid role/scope.
- Router credentials are encrypted at rest with versioned keys.
- DNS cache observations never produce traffic totals.
- Workbench cannot invoke daemon admin actions without an authenticated user session.
- CI green on exact commit SHA; artifact metadata published.
- Desktop package installs and launches the local daemon.

## 3. M1 — Pilot quality (P1)

**Duration estimate:** 2–3 weeks after M0.  
**Team:** Build, Quality, Ops, Research.

### Must-ship items (parallel-safe group E)

1. **T101** — Collector health semantics (offline, stale, counter reset, dedup).
2. **T102** — Lab validation matrix delivered (router model, OS, RouterOS version, permissions, protocol/TLS mode, collector interval, evidence).
3. **T103** — Member My Usage scope enforced and demonstrated.
4. **T104** — Desktop packaging per target OS (installer, shortcuts, auto-update awareness).
5. **T105** — Go/TypeScript boundary finalized: demo-only sandbox or deterministic parity tests.

### M1 acceptance

- Collector reports `LIVE`/`STALE`/`UNAVAILABLE` with evidence.
- Lab matrix is an attached artifact, not a claim.
- Member account cannot see Super Admin or other Member scopes.
- Desktop package passes smoke test on pilot OS.
- Engine boundary decision is documented and enforced.

## 4. M2 — Telemetry expansion (P2)

**Duration estimate:** variable; each item requires its own lab gate.  
**Team:** Build, Research, Ops.

### Items (parallel-safe group G; each requires T102 first)

1. **T201** — Flow (NetFlow/IPFIX), syslog, opt-in DNS metadata, category rules.
2. **T202** — VPS installer with systemd, reverse proxy, secret injection.
3. **T203** — PostgreSQL option with migration and scale threshold documentation.
4. **T204** — Edge collector (outbound, WireGuard/site-to-site, config template).
5. **T205** — Retention governance (policy, purge, audit).

No M2 item may enter the release candidate pipeline without its own lab evidence and owner approval.

## 5. Dependency on owner decisions

| Decision | Required before |
|---|---|
| D-R01 canonical engine | M0 start |
| D-R02 provenance envelope | M0 T009 |
| D-R03 workbench boundary | M0 T011 |
| D-R04 server-side RBAC | M0 T005 |
| D-R05 secret lifecycle | M0 T006 |
| D-R06 read-only enforcement | M0 T010 |
| D-R07 no synthetic truth | M0 T008 |
| D-R08 migration path | M0 T001–T003 |
| D-R09 lab matrix | M1 T102 |
| D-R10 single core | M0 throughout |
| D-R11 API versioning | M0 T009 |
| D-R12 CI/artifact gates | M0 T013 |
| D-R13 expansion discipline | M2 gate |

## 6. Release blockers summary

| Blocker | Origin | Resolution |
|---|---|---|
| JSON persistence vs SQLite | F-01 | T001–T003 |
| PBKDF2 vs Argon2id | F-02 | T004 |
| localStorage bearer vs secure cookies | F-03 | T007 |
| Synthetic bootstrap identity | F-04 | T005 |
| Workbench privileged proxy | F-05 | T011 |
| Router secret lifecycle | F-06 | T006 |
| Generated DNS write command | F-07 | T010 + D-R06 |
| Fabricated DNS bytes | F-08 | T008 |
| Engine parity/drift | F-09 | T105 |
| Unvalidated compatibility | F-10 | T102 |

## 7. Extended Milestone Map (M3–M10 from MILESTONE-SUMMARY.md)

| Milestone | Name | Tasks | Priority | Duration | Dependencies |
|---|---|---|---|---|---|
| M3 | Router Integration | T301–T304 | P0 | 4–5 weeks | M2 complete |
| M4 | Telemetry Fidelity | T401–T405 | P1 | 5–7 weeks | M3 complete |
| M5 | Identity & Attribution | T501–T504 | P1 | 7–8 weeks | M3 + M4 |
| M6 | Release Readiness | T601–T605 | P1 | 8–9 weeks | M5 + M4 |
| M7 | Multi-Site Operations | T701–T704 | P2 | Post-M6 | M6 complete |
| M8 | Advanced Analytics | T801–T804 | P2 | Post-M7 | M7 complete |
| M9 | Enterprise Integrations | T901–T904 | P2 | Post-M8 | M8 complete |
| M10 | Long-Term Maintenance | T1001–T1004 | P2 | Post-M9 | M9 complete |

**Note:** M3–M10 are provisional and require owner approval (OD-22–OD-25) before any work begins. Each milestone requires its own lab evidence and exit gates.

## 8. Recommended first implementation issue

**Title:** `radar: SQLite/WAL migration framework and legacy JSON loader`  
**Scope:** T001 + T002 + T003.  
**Why first:** unlocks every subsequent P0 task; preserves legacy data; no security/auth changes yet.  
**Acceptance:** schema creation, up/down migrations, version table, legacy loader with golden tests, migration receipt, preserved legacy file.  
**Owner:** Build team.  
**Parallel-safe with:** T004 (Argon2id) and T006 (AEAD secrets).

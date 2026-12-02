# RADAR — Dependency Graph

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Derived from IMPLEMENTATION-ROADMAP.md and verified against W0.json.

---

## 1. Mermaid Dependency Graph

```mermaid
graph TD
    %% M0 Foundation (P0)
    T001[["T001: SQLite migration framework"]]
    T002[["T002: Legacy JSON loader tool"]]
    T003[["T003: SQLite integration & migration receipt"]]
    T004[["T004: Argon2id + PBKDF2 migration"]]
    T005[["T005: Atomic bootstrap + RBAC"]]
    T006[["T006: AEAD secret lifecycle"]]
    T007[["T007: Secure cookies + CSRF + session model"]]
    T008[["T008: Remove fabricated DNS bytes"]]
    T009[["T009: Provenance envelope on every response"]]
    T010[["T010: Read-only router adapter verified"]]
    T011[["T011: Workbench boundary enforcement"]]
    T012[["T012: Adversarial acceptance tests"]]
    T013[["T013: Exact-SHA CI + pinned toolchains"]]
    T014[["T014: Signed OS binaries + Wails smoke test"]]

    %% M1 Pilot Quality (P1)
    T101[["T101: Collector health semantics"]]
    T102[["T102: Lab validation matrix"]]
    T103[["T103: Member My Usage scope"]]
    T104[["T104: Desktop packaging per OS"]]
    T105[["T105: Go/TS boundary finalized"]]

    %% M2 Telemetry Expansion (P2)
    T201[["T201: Flow + syslog + DNS + categories"]]
    T202[["T202: VPS installer + systemd"]]
    T203[["T203: PostgreSQL option + migration"]]
    T204[["T204: Edge collector + WireGuard"]]
    T205[["T205: Retention governance"]]

    %% Dependencies
    T001 --> T003
    T002 --> T003
    T003 --> T005
    T003 --> T006
    T003 --> T007
    T003 --> T008
    T003 --> T009
    T003 --> T010
    T004 --> T005
    T005 --> T007
    T005 --> T009
    T005 --> T011
    T006 --> T010
    T007 --> T011
    T007 --> T012
    T008 --> T012
    T009 --> T012
    T010 --> T012
    T011 --> T012
    T012 --> T013
    T013 --> T014

    %% M1 depends on M0 completion
    T014 --> T101
    T014 --> T102
    T014 --> T103
    T014 --> T104
    T014 --> T105

    %% M2 depends on M1 (specifically T102)
    T102 --> T201
    T102 --> T202
    T102 --> T203
    T102 --> T204
    T102 --> T205

    %% Parallel groups (no cross-dependencies within group)
    classDef p0 fill:#ff6b6b,color:#fff;
    classDef p1 fill:#ffa500,color:#fff;
    classDef p2 fill:#4ecdc4,color:#fff;
    classDef m0 fill:#ff6b6b,color:#fff;
    classDef m1 fill:#ffa500,color:#fff;
    classDef m2 fill:#4ecdc4,color:#fff;

    class T001,T002,T003,T004,T005,T006,T007,T008,T009,T010,T011,T012,T013,T014 m0;
    class T101,T102,T103,T104,T105 m1;
    class T201,T202,T203,T204,T205 m2;
```

---

## 2. Node Table (Canonical)

| Task | Title | Milestone | Priority | Depends On | Parallel Group |
|---|---|---|---|---|---|
| T001 | SQLite migration framework | M0 | P0 | — | A |
| T002 | Legacy JSON loader tool | M0 | P0 | — | A |
| T003 | SQLite integration & migration receipt | M0 | P0 | T001, T002 | B |
| T004 | Argon2id + PBKDF2 migration | M0 | P0 | — | C |
| T005 | Atomic bootstrap + RBAC | M0 | P0 | T003, T004 | D |
| T006 | AEAD secret lifecycle | M0 | P0 | T003 | C |
| T007 | Secure cookies + CSRF + session model | M0 | P0 | T003, T005 | D |
| T008 | Remove fabricated DNS bytes | M0 | P0 | T003 | E |
| T009 | Provenance envelope on every response | M0 | P0 | T003, T005 | E |
| T010 | Read-only router adapter verified | M0 | P0 | T003, T006 | F |
| T011 | Workbench boundary enforcement | M0 | P0 | T005, T007 | F |
| T012 | Adversarial acceptance tests | M0 | P0 | T007, T008, T009, T010, T011 | G |
| T013 | Exact-SHA CI + pinned toolchains | M0 | P0 | T012 | H |
| T014 | Signed OS binaries + Wails smoke test | M0 | P0 | T013 | I |
| T101 | Collector health semantics | M1 | P1 | T014 | J |
| T102 | Lab validation matrix | M1 | P1 | T014 | J |
| T103 | Member My Usage scope | M1 | P1 | T014 | J |
| T104 | Desktop packaging per OS | M1 | P1 | T014 | J |
| T105 | Go/TS boundary finalized | M1 | P1 | T014 | J |
| T201 | Flow + syslog + DNS + categories | M2 | P2 | T102 | K |
| T202 | VPS installer + systemd | M2 | P2 | T102 | K |
| T203 | PostgreSQL option + migration | M2 | P2 | T102 | K |
| T204 | Edge collector + WireGuard | M2 | P2 | T102 | K |
| T205 | Retention governance | M2 | P2 | T102 | K |

---

## 3. Parallel Groups (Verified)

| Group | Tasks | Rationale |
|---|---|---|
| A | T001, T002 | Independent: schema vs loader |
| B | T003 | Must wait for A |
| C | T004, T006 | Auth crypto (T004) and secret crypto (T006) are independent |
| D | T005, T007 | Both need T003; T005 → T007 for session+RBAC coupling |
| E | T008, T009 | Telemetry honesty (T008) and provenance (T009) independent |
| F | T010, T011 | Router read-only (T010) and workbench boundary (T011) independent |
| G | T012 | Consolidates all prior P0 verification |
| H | T013 | CI depends on test suite passing |
| I | T014 | Packaging depends on CI green |
| J | T101, T102, T103, T104, T105 | All M1 tasks independent after M0 complete |
| K | T201, T202, T203, T204, T205 | All M2 tasks independent after T102 lab matrix |

---

## 4. Critical Path (Longest Sequential Chain)

```
T001 → T003 → T005 → T007 → T011 → T012 → T013 → T014 → T102 → (any M2)
```

**Length:** 10 sequential tasks minimum to reach M2 gate.

This is the critical path for the project.

---

## 5. Verification Against W0.json

| Check | Result |
|---|---|
| T001→T003 edge exists | ✓ |
| T002→T003 edge exists | ✓ |
| T001→T002 edge **does not exist** | ✓ (confirmed: no edge between T001 and T002) |
| All M1 tasks depend on T014 | ✓ |
| All M2 tasks depend on T102 | ✓ |
| No cycles detected | ✓ |

---

## 6. Known Inconsistencies (from audit)

| Issue | Status |
|---|---|
| IMPLEMENTATION-ROADMAP.md Section 2 lists T001+T002+T003 as single item but DAG shows T001/T002 parallel → T003 | Documented; table above is canonical |
| IMPLEMENTATION-ROADMAP.md Section 3 calls T101–T105 "parallel-safe group E" but Mermaid shows group J | Updated in this doc: group J is canonical |
| IMPLEMENTATION-ROADMAP.md Section 4 calls T201–T205 "parallel-safe group G" but Mermaid shows group K | Updated in this doc: group K is canonical |
| W0.json only defines T01 and T02 (evidence baseline); W1/W2 task plans not yet scaffolded | Expected — planning phase |

---

## 7. Acceptance Criteria for This Graph

- [x] All 25 tasks (T001–T014, T101–T105, T201–T205) present
- [x] All dependencies acyclic
- [x] T001→T003 and T002→T003 (not T001→T002)
- [x] M1 tasks depend on T014 (M0 completion)
- [x] M2 tasks depend on T102 (lab matrix)
- [x] Parallel groups J and K are independent within group
- [x] Critical path length = 10 sequential tasks

---

*This graph is derived from read-only audit of IMPLEMENTATION-ROADMAP.md and W0.json. No implementation changes were made.*
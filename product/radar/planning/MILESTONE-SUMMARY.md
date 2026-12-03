# RADAR — Milestone Summary

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Consolidated view. No implementation authorized.

---

## 1. Milestone Overview

| Milestone | ID | Name | Target | Duration | Dependencies |
|---|---|---|---|---|---|
| M0 | `radar-m0` | Foundation Freeze | T001–T014 (P0) | 4–6 weeks | OD-01–OD-13, D-R01–D-R12 |
| M1 | `radar-m1` | Pilot Quality | T101–T105 (P1) | 2–3 weeks | M0 complete |
| M2 | `radar-m2` | Auth & Sessions | T201–T206 (P0/P1) | 3–5 weeks | M1 complete |
| M3 | `radar-m3` | Router Integration | T301–T304 (P0) | 4–5 weeks | M2 complete |
| M4 | `radar-m4` | Telemetry Fidelity | T401–T405 (P1) | 5–7 weeks | M3 complete |
| M5 | `radar-m5` | Identity & Attribution | T501–T504 (P1) | 7–8 weeks | M3 + M4 |
| M6 | `radar-m6` | Release Readiness | T601–T605 (P1) | 8–9 weeks | M5 + M4 |
| P2 | `radar-p2` | Future Expansion | T201–T205 (P2) | Post-M6 | M6 complete + lab evidence + owner approval |

---

## 2. Task Count by Milestone

| Milestone | P0 Tasks | P1 Tasks | P2 Tasks | Total |
|---|---|---|---|---|
| M0 | 14 | 0 | 0 | 14 |
| M1 | 0 | 5 | 0 | 5 |
| M2 | 6 | 0 | 0 | 6 |
| M3 | 4 | 0 | 0 | 4 |
| M4 | 0 | 5 | 0 | 5 |
| M5 | 0 | 4 | 0 | 4 |
| M6 | 0 | 5 | 0 | 5 |
| P2 | 0 | 0 | 5 | 5 |
| **Total** | **24** | **19** | **5** | **48** |

---

## 3. Critical Path (Minimum Sequential Time)

```
M0: T001→T003→T005→T007→T011→T012→T013→T014 (8 sequential)
M1: T102 (1 sequential, but blocks all M2)
M2: T201→T206 (2 sequential) + T203→T204→T205 (3 sequential)
M3: T301→T302/T303/T304 (2 sequential)
M4: T401→T403→T404→T405 (4 sequential)
M5: T501→T502→T503→T504 (4 sequential)
M6: T601→T603/T604→T605 (3 sequential)
```

**Estimated minimum calendar time:** ~26–32 weeks (assuming full parallelization within milestones)

---

## 4. Owner Decision Dependencies

| Decision | Milestone Blocked | Default |
|---|---|---|
| OD-01 Canonical engine | M0 start | Go daemon only |
| OD-02 Workbench scope | M0 T011 | Read-only mirror + sandbox |
| OD-03 Desktop shell | M0 T014 | Wails around Go core |
| OD-04 API versioning | M0 T009 | `/api/v1/` stable |
| OD-05 Session model | M0 T007 | Secure cookies + CSRF |
| OD-06 Router cred encryption | M0 T006 | Age/AEAD versioned keys |
| OD-07 Password migration | M0 T004 | Lazy rehash on login |
| OD-08 Read-only tests | M0 T010 | Denylist + allowlist |
| OD-09 Provenance envelope | M0 T009 | Required on every response |
| OD-10 Freshness vocab | M0 T009 | LIVE/STALE/UNAVAILABLE/DEMO |
| OD-11 Sensitive categories | M1 T103 | Aggregate-by-network only |
| OD-12 DNS opt-in UX | M1 T102 | Explicit onboarding toggle |
| OD-13 Pilot router matrix | M1 T102 | Block pilot until provided |
| OD-14 Pilot participants | M1 T104 | Internal only |
| OD-15 Data export for revert | M1 T104 | Both JSON + SQLite |
| OD-16 PostgreSQL gate | P2 T203 | Owner-approved per deployment |
| OD-17 Edge collector transport | P2 T204 | WireGuard or site-to-site |
| OD-18 Multi-site RBAC | P2 T204 | Single daemon, site-scoped |
| OD-19 Marketing separation | M6 T603 | Separate deployable |
| OD-20 Pilot version | M6 T601 | Owner choice |
| OD-21 Compat claims | M6 T603 | "Tested on X" with matrix |
| OD-22 RADAR milestone | Pre-work | Create `RADAR MVP` |
| OD-23 `product:radar` label | Pre-work | Create label |
| OD-24 Master issue | Pre-work | New tracker with cross-links |
| OD-25 Issue creation policy | Pre-work | Create missing before work |

---

## 5. Parallelization Summary

| Milestone | Max Parallel Workers | Independent Groups |
|---|---|---|
| M0 | 4 | A(T001,T002), C(T004,T006), E(T008,T009), F(T010,T011) |
| M1 | 5 | J(T101–T105) all independent |
| M2 | 3 | A(T201,T206), B(T202), C(T203), D(T204), E(T205) |
| M3 | 3 | B(T302,T303,T304) after T301 |
| M4 | 2 | A(T401,T402), then B(T403), C(T404), D(T405) |
| M5 | 1 | Mostly sequential (T501→T502→T503→T504) |
| M6 | 3 | A(T601,T602), B(T603), C(T604), D(T605) |
| P2 | 5 | K(T201–T205) all independent after T102 |

---

## 6. Release Blockers (From IMPLEMENTATION-ROADMAP.md)

| Blocker | Origin | Resolution Task | Milestone |
|---|---|---|---|
| JSON persistence vs SQLite | F-01 | T001–T003 | M0 |
| PBKDF2 vs Argon2id | F-02 | T004 | M0 |
| localStorage bearer vs secure cookies | F-03 | T007 | M0 |
| Synthetic bootstrap identity | F-04 | T005 | M0 |
| Workbench privileged proxy | F-05 | T011 | M0 |
| Router secret lifecycle | F-06 | T006 | M0 |
| Generated DNS write command | F-07 | T010 + D-R06 | M0 |
| Fabricated DNS bytes | F-08 | T008 | M0 |
| Engine parity/drift | F-09 | T105 | M1 |
| Unvalidated compatibility | F-10 | T102 | M1 |

---

## 7. Verification Checklist

- [x] All 7 milestones defined with targets and durations
- [x] 48 tasks total mapped across milestones
- [x] Critical path identified (8+1+3+2+4+4+3 = 25 sequential minimum)
- [x] All 25 owner decisions mapped to milestones
- [x] Parallelization groups documented
- [x] All 10 release blockers mapped to resolution tasks

---

*This summary consolidates M0–M6 and P2 milestone specs. No implementation changes were made.*
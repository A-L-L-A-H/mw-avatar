# RADAR Architecture Decisions Proposal

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed decisions awaiting owner resolution. **All status: PROPOSED**.

---

## 1. Accepted Decisions (Not Re-Proposed)

| ID | Decision | Status | Source |
|---|---|---|---|
| D-001 | RADAR is MikroTik-first, offline-first, laptop/local-install first | ACCEPTED | PRD |
| D-002 | Router integration is read-only in MVP | ACCEPTED | PRD |
| D-003 | No DPI, TLS interception, or private-message inspection | ACCEPTED | PRD |
| D-004 | No automatic firewall/NAT/DNS/queue/router config changes in MVP | ACCEPTED | PRD |
| D-005 | Default product remains read-only | ACCEPTED | PRD |
| D-006 | Go modular monolith with embedded UI | ACCEPTED | ADR-001 |
| D-007 | TypeScript parity engine for browser sandbox | ACCEPTED | ADR-001 |
| D-008 | Wails desktop shell around Go core | ACCEPTED | ADR-001 |
| D-009 | SQLite WAL + versioned migrations | ACCEPTED | ADR-001 |
| D-010 | Argon2id password hashing | ACCEPTED | ADR-001 |
| D-011 | Secure cookie sessions + CSRF + server-side RBAC | ACCEPTED | ADR-001 |
| D-012 | AEAD router credential encryption, key outside DB | ACCEPTED | ADR-001 |
| D-013 | No fabricated telemetry values | ACCEPTED | PRD/SECURITY-PRIVACY |
| D-014 | Interface totals stay interface totals | ACCEPTED | TELEMETRY-MATRIX |
| D-015 | DNS metadata opt-in, not default | ACCEPTED | PRD |
| D-016 | MAC/IP is never a verified human identity | ACCEPTED | PRD |
| D-017 | No claim of full HTTPS visibility | ACCEPTED | PRD |
| D-018 | DNS/domain ≠ page access or content consumption | ACCEPTED | PRD |
| D-019 | Marketing site and RADAR app are separate deployables | ACCEPTED | DECISIONS.md D-020 |
| D-020 | Exact-SHA CI with pinned toolchains | ACCEPTED | PRD |
| D-021 | Versioned artifacts, checksums, SBOM | ACCEPTED | PRD |

---

## 2. Proposed Decisions (Owner Gates)

### D-R01 — Canonical Engine
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Go daemon only (matches D-006) — **RECOMMENDED**<br>B) Go + TypeScript live dual engines with parity |
| **Required by** | M0 start |
| **Impact** | Determines whether TS engine is sandbox-only or co-equal runtime |
| **Owner decision gate** | OD-01 |

### D-R02 — Provenance Envelope
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Required on every response — **RECOMMENDED**<br>B) Required on live responses only<br>C) Optional header |
| **Required by** | M0 T009 |
| **Impact** | API contract for all consumers |
| **Owner decision gate** | OD-09 |

### D-R03 — Workbench Boundary
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Read-only mirror + labeled sandbox — **RECOMMENDED**<br>B) Remove from pilot<br>C) Full privileged proxy with user auth |
| **Required by** | M0 T011 |
| **Impact** | Whether Next.js bridge can forward privileged ops |
| **Owner decision gate** | OD-02 |

### D-R04 — Server-Side RBAC
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Enforce 5 roles on every protected route — **RECOMMENDED**<br>B) Role checks only on admin routes<br>C) Delegate to Next.js bridge |
| **Required by** | M0 T005 |
| **Impact** | Authorization model |
| **Owner decision gate** | OD-04 (implied) |

### D-R05 — Secret Lifecycle
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Age/AEAD with versioned keys — **RECOMMENDED**<br>B) libsodium secretbox<br>C) OS keychain (pilot only) |
| **Required by** | M0 T006 |
| **Impact** | Router credential protection |
| **Owner decision gate** | OD-06 |

### D-R06 — Read-Only Enforcement
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Denylist of forbidden verbs/commands<br>B) Positive allowlist only<br>C) Both — **RECOMMENDED** |
| **Required by** | M0 T010 |
| **Impact** | Router adapter verification |
| **Owner decision gate** | OD-08 |

### D-R07 — No Synthetic Truth
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) All fabricated values removed, nullable fields — **RECOMMENDED**<br>B) Allow defaults with explicit labeling |
| **Required by** | M0 T008 |
| **Impact** | DNS byte fabrication, interface-total allocation |
| **Owner decision gate** | OD-07 (implied) |

### D-R08 — Migration Path
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Legacy JSON preserved, SQLite migration at startup — **RECOMMENDED**<br>B) CLI-only migration with receipt<br>C) Both |
| **Required by** | M0 T001–T003 |
| **Impact** | Data preservation, rollback |
| **Owner decision gate** | OD-08 (implied) |

### D-R09 — Lab Matrix
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) One specific RouterOS version + OS<br>B) Two versions for variance — **RECOMMENDED**<br>C) Owner provides matrix |
| **Required by** | M1 T102 |
| **Impact** | Compatibility claims |
| **Owner decision gate** | OD-13 |

### D-R10 — Single Core
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Go daemon is canonical; TS sandbox only — **RECOMMENDED**<br>B) Dual-core with parity tests |
| **Required by** | M0 throughout |
| **Impact** | Architecture consistency |
| **Owner decision gate** | OD-01, OD-10 |

### D-R11 — API Versioning
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) `/api/v1/` stable, `/api/v2/` for breaking — **RECOMMENDED**<br>B) Semantic versioning with deprecation headers |
| **Required by** | M0 T009 |
| **Impact** | API stability contract |
| **Owner decision gate** | OD-04 |

### D-R12 — CI/Artifact Gates
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Exact-SHA CI, pinned toolchains, race detector, artifact metadata — **RECOMMENDED**<br>B) Standard CI only |
| **Required by** | M0 T013 |
| **Impact** | Release hygiene |
| **Owner decision gate** | OD-12 (implied) |

### D-R13 — Expansion Discipline
| Field | Value |
|---|---|
| **Status** | **PROPOSED** |
| **Options** | A) Each M2 item requires lab evidence + owner approval — **RECOMMENDED**<br>B) Auto-promote at thresholds |
| **Required by** | M2 gate |
| **Impact** | PostgreSQL, VPS, Edge Collector gates |
| **Owner decision gate** | OD-16, OD-17, OD-18 |

---

## 3. Verification of Acceptance Criteria

- [x] **Proposals are status PROPOSED** — All D-R01 through D-R13 marked PROPOSED
- [x] **Each proposal has an owner decision gate** — Cross-referenced to OD-01 through OD-18 in OPEN-OWNER-DECISIONS.md
- [x] **Accepted decisions are not overruled** — D-001 through D-021 listed separately as ACCEPTED

---

*This proposal is derived from read-only audit findings. No implementation changes were made.*
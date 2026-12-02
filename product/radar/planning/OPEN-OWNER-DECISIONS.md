# RADAR — Open Owner Decisions

- **Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
- **Status:** decisions required before implementation or pilot gate. No decision is made here.

## 1. Architecture and engine

| ID | Decision | Options | Recommendation | Required by |
|---|---|---|---|---|
| OD-01 | Canonical live engine | A) Go daemon only (D-006)  B) Go + TypeScript live dual engines with parity | A | M0 start |
| OD-02 | Workbench scope for pilot | A) Read-only mirror + labeled sandbox  B) Remove from pilot  C) Full privileged proxy with user auth | A | M0 T011 |
| OD-03 | Desktop shell | A) Wails around Go core (D-008)  B) Electron around workbench  C) No desktop for pilot | A | M0 T014 |
| OD-04 | API versioning policy | A) `/api/v1/` stable, `/api/v2/` for breaking  B) Semantic versioning with deprecation headers | A | M0 T009 |

## 2. Security and privacy

| ID | Decision | Options | Recommendation | Required by |
|---|---|---|---|---|
| OD-05 | Session model | A) Secure/HttpOnly/SameSite cookies + CSRF  B) Bearer tokens with rotation + Wails exception | A | M0 T007 |
| OD-06 | Router credential encryption | A) Age/AEAD with versioned keys  B) libsodium secretbox  C) OS keychain (pilot only) | A | M0 T006 |
| OD-07 | Password migration strategy | A) Rehash on next login (lazy)  B) Forced reset at pilot start  C) Background batch rehash | A | M0 T004 |
| OD-08 | Read-only enforcement tests | A) Denylist of forbidden verbs/commands  B) Positive allowlist only  C) Both | C | M0 T010 |

## 3. Telemetry and evidence

| ID | Decision | Options | Recommendation | Required by |
|---|---|---|---|---|
| OD-09 | Provenance envelope schema | A) Required on every response  B) Required on live responses only  C) Optional header | A | M0 T009 |
| OD-10 | Freshness vocabulary | A) LIVE/STALE/UNAVAILABLE/DEMO  B) Add SUSPECTED/ESTIMATED  C) Custom per-source | A | M0 T009 |
| OD-11 | Sensitive category defaults | A) Aggregate-by-network only  B) Operator can expand per-category  C) Per-user opt-in | A | P1 T103 |
| OD-12 | DNS metadata opt-in UX | A) Explicit toggle in onboarding  B) Per-router settings  C) Admin API only | A | P1 T102 |

## 4. Pilot scope and validation

| ID | Decision | Options | Recommendation | Required by |
|---|---|---|---|---|
| OD-13 | Pilot router/OS matrix | A) One specific RouterOS version + OS  B) Two versions for variance  C) Owner provides matrix | C | M1 T102 |
| OD-14 | Pilot participant set | A) Internal only  B) External testers with NDA  C) Public beta | A | M0 T014 |
| OD-15 | Data export for pilot revert | A) JSON export + legacy file  B) SQLite dump  C) Both | C | M0 T014 |

## 5. Expansion discipline

| ID | Decision | Options | Recommendation | Required by |
|---|---|---|---|---|
| OD-16 | PostgreSQL gate | A) Auto at scale threshold  B) Owner-approved per deployment  C) Never in this product | B | P2 T203 |
| OD-17 | Edge collector transport | A) WireGuard only  B) WireGuard or site-to-site  C) Any mutually authenticated tunnel | B | P2 T204 |
| OD-18 | Multi-site RBAC | A) Single daemon, site-scoped roles  B) Separate daemon per site  C) Central daemon, federated | A | P2 T204 |

## 6. Product identity and communications

| ID | Decision | Options | Recommendation | Required by |
|---|---|---|---|---|
| OD-19 | Marketing site separation | A) Separate deployable (D-020)  B) Same Next.js app, different routes | A | Pre-pilot |
| OD-20 | Version for pilot release | A) v0.3.0  B) v1.0.0  C) v0.2.x-pilot | Owner choice | M0 T014 |
| OD-21 | Public compatibility claims | A) None until lab matrix  B) "Tested on X" with matrix  C) "Compatible with RouterOS v7" generic | B | M1 T102 |

## 7. GitHub and project governance

| ID | Decision | Options | Recommendation | Required by |
|---|---|---|---|---|
| OD-22 | RADAR milestone | A) Create `RADAR MVP`  B) Use existing E-ISP milestones  C) No milestone, use issue labels | A | Pre-work |
| OD-23 | `product:radar` label | A) Create and apply to AV issues  B) Reuse `component:radar` only | A | Pre-work |
| OD-24 | Master issue | A) New implementation-reconciliation tracker cross-linking #1/#4/#5/#6/#8/#29  B) Use #1 only  C) No master issue | A | Pre-work |
| OD-25 | Issue creation policy | A) Create missing AV-023–030 issues  B) Keep as drafts in planning docs  C) Create only when implementation starts | A or C | Pre-work |

## 8. Decision log template

When an owner decides, record:

```
Decision: OD-XX
Date: YYYY-MM-DD
Choice: A/B/C (or custom)
Rationale: ...
Impacted tasks: TXXX, TYYY
Document updated: YES/NO
```

## 9. Safe defaults (if no decision before gate)

| Decision | Default if owner silent |
|---|---|
| OD-01 | Go daemon only (matches D-006) |
| OD-02 | Read-only mirror + sandbox |
| OD-03 | Wails around Go core |
| OD-05 | Secure cookies + CSRF |
| OD-06 | Age/AEAD versioned keys |
| OD-07 | Lazy rehash on login |
| OD-08 | Denylist + allowlist |
| OD-09 | Required on every response |
| OD-10 | LIVE/STALE/UNAVAILABLE/DEMO |
| OD-11 | Aggregate-by-network only |
| OD-12 | Explicit onboarding toggle |
| OD-13 | Block pilot until provided |
| OD-14 | Internal only |
| OD-15 | Both JSON + SQLite |
| OD-16 | Owner-approved per deployment |
| OD-17 | WireGuard or site-to-site |
| OD-18 | Single daemon, site-scoped |
| OD-19 | Separate deployable |
| OD-21 | "Tested on X" with matrix only |
| OD-22 | Create `RADAR MVP` |
| OD-23 | Create `product:radar` |
| OD-24 | New tracker with cross-links |
| OD-25 | Create missing issues before work |

These defaults implement the stop conditions, product boundaries, and telemetry constraints without requiring new owner input. The owner may override any default by recording a decision above.
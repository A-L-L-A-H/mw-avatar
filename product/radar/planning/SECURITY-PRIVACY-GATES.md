# RADAR — Security & Privacy Gates

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed gates. No implementation authorized.

---

## 1. Privacy Principles (Non-Negotiable)

| Principle | Source | Enforcement |
|---|---|---|
| Never infer per-device traffic from aggregate counters | PRD, D-014 | Aggregation API returns network-level only unless opted in |
| Never equate MAC/IP with person | PRD, D-016 | Identity model: NetworkIdentity ≠ PersonIdentity |
| Never claim DNS proves content consumption | PRD, D-018 | DNS provenance includes limitation: "Domain ≠ page access" |
| Never promise full HTTPS visibility | PRD, D-017 | Classification confidence caps at 0.7; UNKNOWN default |
| Default product remains read-only | PRD, D-005 | Default deny; explicit opt-in for any write |
| DNS metadata opt-in, not default | PRD, D-015 | Explicit toggle in onboarding/router settings |
| Data minimization | PRD | TTL-based expiry, no persistent history without consent |

---

## 2. Security Gates (Must Pass Before Each Milestone)

### Gate 0: Pre-Work (Before Any Implementation)
- [ ] Owner decisions OD-01 through OD-13 resolved or defaults accepted
- [ ] Threat model reviewed and accepted
- [ ] `SECURITY-GAP-ANALYSIS.md` P0 gaps acknowledged

### Gate M0: Foundation Freeze (Before M1)
| Check | Tasks | Evidence |
|---|---|---|
| Argon2id hashing active | T004 | Timing-safe compare; PBKDF2 lazy migration |
| Secure cookies + CSRF + rate limiting | T007 | No `localStorage` bearer; CSRF tests pass |
| 5-role RBAC enforced server-side | T005 | 403 on all mutating routes without valid role |
| AEAD encryption for router creds | T006 | Encrypted at rest; key outside DB; rotation CLI |
| Read-only router adapter verified | T010 | Denylist+allowlist; parser rejects writes; lab test |
| Workbench boundary enforced | T011 | `X-Data-Source` header; no privileged forwarding |
| No fabricated telemetry | T008 | DNS responses never contain byte totals |
| Provenance envelope on every response | T009 | Golden tests verify envelope presence/validity |
| Exact-SHA CI with race detector | T013 | Green on exact commit; artifact metadata |
| Signed binaries + Wails smoke test | T014 | Install → launch → health on pilot OS |

### Gate M1: Pilot Quality (Before Pilot Participants)
| Check | Tasks | Evidence |
|---|---|---|
| Collector health semantics | T101 | LIVE/STALE/UNAVAILABLE/DEMO with evidence |
| Lab validation matrix (2+ versions) | T102 | Attached artifact with raw API responses |
| Member My Usage scope enforced | T103 | Integration test: Member cannot see other scopes |
| Desktop packaging per OS | T104 | Smoke test passes on each pilot OS |
| Engine boundary finalized | T105 | Documented decision; enforced in code |

### Gate M2: Auth & Sessions (Before External Access)
| Check | Tasks | Evidence |
|---|---|---|
| Audit logging with PII redaction | T203 | All mutating actions logged; MAC/IP redacted |
| Router diagnostics read-only | T204 | No write operations in test connection |
| Capability discovery graceful | T205 | Missing capabilities → degraded, not failure |

### Gate M3: Router Integration (Before Multi-Router)
| Check | Tasks | Evidence |
|---|---|---|
| DNS opt-in working | T304 | Disabled by default; no collection when off |
| Device identity provenance | T303 | Every identity has source/confidence/time |
| No person-identity claims | T303, T501 | Verified in code review |

### Gate M4: Telemetry Fidelity (Before Reports)
| Check | Tasks | Evidence |
|---|---|---|
| Classification confidence caps | T402 | Max 0.7 enforced; UNKNOWN for HTTPS |
| Provenance on every telemetry entry | T403 | Adversarial tests verify |
| Member scope in telemetry/reports | T404 | My Usage isolation tested |
| CSV export includes provenance | T404 | Exported columns: source, freshness, confidence |

### Gate M5: Identity & Attribution (Before Attribution Features)
| Check | Tasks | Evidence |
|---|---|---|
| NetworkIdentity model correct | T501 | Merge logic; no person claims |
| Attribution confidence calculated | T502 | Source + freshness weighting |
| Member scope in identity API | T503 | My Devices/My Sessions isolation |

### Gate M6: Release Readiness (Before Public Release)
| Check | Tasks | Evidence |
|---|---|---|
| Versioned binary + checksums + SBOM | T601 | CycloneDX SBOM; SHA256 for each artifact |
| Diagnostics bundle no PII | T602 | MAC/IP redacted unless consent |
| Honest state communication | T603 | No fake greens; DEMO/FALLBACK explicit |
| Compatibility claims from lab matrix | T603 | "Tested on X" with matrix attached |
| Release acceptance tests pass | T605 | Exact release SHA; install/upgrade tests |

---

## 3. Privacy Review Checklist (Per Feature)

For each new telemetry/identity feature, verify:

- [ ] **Data minimization:** Only collects what's necessary for the feature
- [ ] **Source-kind labeled:** Every data point has `source` in provenance
- [ ] **Confidence capped:** Per FEATURE-CAPABILITY-MATRIX.md limits
- [ ] **Limitations declared:** Provenance includes `limitations` array
- [ ] **Opt-in by default:** No collection without explicit consent (especially DNS)
- [ ] **No person-identity:** MAC/IP never equated with person
- [ ] **Retention bounded:** TTL-based expiry; purge job (M2 T205)
- [ ] **Export/delete:** User can export or delete their data (OD-15)

---

## 4. Security Review Checklist (Per Change)

For each code change touching auth/router/telemetry:

- [ ] **No plaintext secrets:** Credentials encrypted at rest
- [ ] **RBAC enforced:** Server-side check on mutating routes
- [ ] **CSRF protected:** Double-submit on state-changing endpoints
- [ ] **Rate limited:** Auth endpoints have limits
- [ ] **Audit logged:** Action recorded with provenance
- [ ] **Read-only verified:** Router adapter parser rejects writes
- [ ] **Provenance preserved:** Envelope not stripped/modified
- [ ] **No fabrication:** Nullable fields used; zero ≠ fabricated
- [ ] **Transport secure:** HTTPS in production; certs managed

---

## 5. Exception Process (D-R13 / OD-16–OD-18)

If a gate cannot be met:

1. Document the gap in `SECURITY-GAP-ANALYSIS.md`
2. Create GitHub issue with `security:exception` label
3. Owner records decision in `OPEN-OWNER-DECISIONS.md` with:
   - Decision ID (OD-XX)
   - Rationale
   - Residual risk
   - Compensating controls
   - Expiry date / review trigger
4. **No exception for P0 gates** — these block pilot/release

---

## 6. Verification Checklist

- [x] All privacy principles from PRD mapped to gates
- [x] Security gates defined for each milestone
- [x] P0 gates block pilot/release (no exceptions)
- [x] Privacy review checklist per feature
- [x] Security review checklist per change
- [x] Exception process documented with `security:exception` label
- [x] No fabricated values in gates

---

*These gates are derived from read-only audit of PRD constraints, SECURITY-GAP-ANALYSIS.md, and OPEN-OWNER-DECISIONS.md. No implementation changes were made.*
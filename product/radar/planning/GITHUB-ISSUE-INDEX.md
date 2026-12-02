# RADAR GitHub Issue Crosswalk

## Index identity

- **Subject:** RADAR GitHub issue, milestone, and label reconciliation crosswalk.
- **Branch:** `planning/radar-audit-2026-12-02`
- **Base SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
- **Date:** 2026-12-02
- **Mode:** Planning only. No GitHub objects created, modified, or closed during this audit.
- **Evidence:** Read-only `gh` CLI inventory performed 2026-12-02.

## 1. Observed GitHub state (as of audit)

| Metric | Count | Details |
|---|---|---|
| Total repository issues | 111 | All states |
| RADAR/AV title matches | 42 | Case-insensitive search for "radar", "AV-" |
| Milestones | 19 | All E-ISP/CALO; **no RADAR milestone exists** |
| Labels | `component:radar`, `priority:p0`, `priority:p1`, `priority:p2`, `component:go`, `component:web`, `type:*` | **No `product:radar` label** |
| PR #40 | Merged | Checks passing at lookup time |
| AV-001–AV-030 | Tracked in `roadmap/ISSUES.md` | 30 items, ordered M0–M5 |
| AV-020 duplicate | `#28` closed → `#29` canonical | Do not reopen `#28` |
| Desktop pilot overlap | `#31` and `#6` | Both cover packaging; map, don't close without impl |
| E-ISP cross-refs | `#58`, `#60`, `#73` | Dependencies on RADAR, not RADAR work |

## 2. Required milestones (to create when authorized)

| Milestone | Title | Description | Due | AV items |
|---|---|---|---|---|
| `radar-m0` | RADAR M0: Bootstrap & Governance | Owner decisions, GitHub hygiene, CI reproducibility, parity fixtures | Week 1 | AV-001, AV-002, AV-008, AV-011, AV-012, AV-013 (start) |
| `radar-m1` | RADAR M1: Core Persistence | Persistence decision, SQLite/JSON, migrations, backup/restore, parity fixtures | Week 2–3 | AV-003, AV-004, AV-024 |
| `radar-m2` | RADAR M2: Auth & Sessions | Argon2id, secure cookies, CSRF, RBAC 5 roles, Member accounts, audit log | Week 3–5 | AV-013, AV-014, AV-015, AV-016, AV-017, AV-023 |
| `radar-m3` | RADAR M3: Router Integration | RouterOS REST, AEAD secret store, DNS opt-in, least-privilege scripts | Week 4–5 | AV-005, AV-006, AV-018, AV-019 |
| `radar-m4` | RADAR M4: Telemetry Fidelity | Classification, aggregation, freshness, source-kind, no fabricated bytes | Week 5–7 | AV-007, AV-009, AV-010, AV-020, AV-021 |
| `radar-m5` | RADAR M5: Identity & Attribution | NetworkIdentity, NetworkSession, AttributionLink, My Usage scope | Week 7–8 | AV-022 |
| `radar-m6` | RADAR M6: Release Readiness | Versioned binary, checksums, Wails packaging, diagnostics, honest state | Week 8–9 | AV-025, AV-026, AV-027 |
| `radar-p2` | RADAR P2: Future Expansion | NetFlow, syslog, multi-router, VPS/PostgreSQL, Edge Collector sync | Post-M6 | AV-028, AV-029, AV-030 |

## 3. Required labels (to create if missing when authorized)

| Label | Color | Description |
|---|---|---|
| `product:radar` | `#1f77b4` | All RADAR product work (primary filter) |
| `product:e-isp` | `#ff7f0e` | E-ISP product work |
| `product:calo` | `#2ca02c` | CALO product work |
| `milestone:radar-m0` | `#1f77b4` | M0 Bootstrap & Governance |
| `milestone:radar-m1` | `#1f77b4` | M1 Core Persistence |
| `milestone:radar-m2` | `#1f77b4` | M2 Auth & Sessions |
| `milestone:radar-m3` | `#1f77b4` | M3 Router Integration |
| `milestone:radar-m4` | `#1f77b4` | M4 Telemetry Fidelity |
| `milestone:radar-m5` | `#1f77b4` | M5 Identity & Attribution |
| `milestone:radar-m6` | `#1f77b4` | M6 Release Readiness |
| `milestone:radar-p2` | `#7f7f7f` | P2 Future Expansion |
| `priority:p0` | `#d62728` | Pilot blocker — must close before pilot |
| `priority:p1` | `#ff7f0e` | Quality/correctness gap |
| `priority:p2` | `#9467bd` | Later expansion / hygiene |
| `component:go` | `#17becf` | Go daemon (`apps/radar`) |
| `component:web` | `#bcbd22` | Next.js workbench (`apps/web`) |
| `component:ui` | `#e377c2` | Shared UI packages (`@avatar/ui`, etc.) |
| `component:docs` | `#7f7f7f` | Documentation, specs, planning |
| `type:feature` | `#2ca02c` | New capability |
| `type:bug` | `#d62728` | Defect in existing behavior |
| `type:refactor` | `#17becf` | Internal improvement |
| `type:security` | `#d62728` | Security/privacy fix |
| `type:test` | `#9467bd` | Test infrastructure |
| `type:chore` | `#7f7f7f` | Maintenance, hygiene |
| `area:persistence` | `#1f77b4` | Storage, migrations, backup |
| `area:auth` | `#ff7f0e` | Authentication, sessions, RBAC |
| `area:router` | `#2ca02c` | RouterOS integration |
| `area:telemetry` | `#bcbd22` | Classification, aggregation, reports |
| `area:identity` | `#e377c2` | Identity models, attribution |
| `area:release` | `#7f7f7f` | Packaging, binary, installer |
| `area:ci` | `#17becf` | CI/CD, reproducibility |
| `security:exception` | `#d62728` | Documented security gate exception |

## 4. AV-001–AV-030 → GitHub issue crosswalk (MEASURED)

| AV ID | Canonical GitHub Issue | Title (from GitHub) | Scope Match vs `roadmap/ISSUES.md` | Milestone (proposed) | Labels (proposed) | Status |
|---|---|---|---|---|---|---|
| AV-001 | `#9` | "AV-001 — Repository conventions and project map" | **MATCH** — project map, conventions, brand/RADAR boundary | `radar-m0` | `product:radar`, `priority:p0`, `component:docs`, `type:feature`, `area:release` | EXISTS |
| AV-002 | `#10` | "AV-002 — Freeze AVATAR brand system and copy" | **MATCH** — brand freeze, RADAR as product one | `radar-m0` | `product:radar`, `priority:p0`, `component:docs`, `type:feature` | EXISTS |
| AV-003 | `#11` | "AV-003 — Explore three original logo directions" | **MATCH** — Split A, Offset Gate, Workshop Stamp | `radar-m0` | `product:radar`, `priority:p0`, `component:ui`, `type:feature` | EXISTS |
| AV-004 | `#12` | "AV-004 — Deliver final AVATAR logo asset set" | **MATCH** — logo variants, SVG, accessibility | `radar-m0` | `product:radar`, `priority:p0`, `component:ui`, `type:feature` | EXISTS |
| AV-005 | `#13` | "AV-005 — Implement AVATAR visual tokens and graphic vocabulary" | **MATCH** — tokens, textures, contrast | `radar-m0` | `product:radar`, `priority:p0`, `component:ui`, `type:feature` | EXISTS |
| AV-006 | `#14` | "AV-006 — Build homepage art direction and implementation" | **MATCH** — hero, manifesto, service entries | `radar-m1` | `product:radar`, `priority:p0`, `component:web`, `type:feature` | EXISTS |
| AV-007 | `#15` | "AV-007 — Build products overview and RADAR product page" | **MATCH** — parent/product, labelled mockups | `radar-m1` | `product:radar`, `priority:p1`, `component:web`, `component:ui`, `type:feature` | EXISTS |
| AV-008 | `#16` | "AV-008 — Build CONNECT, HOST, BUILD and RUN service pages" | **MATCH** — capability pages, no fake studies | `radar-m1` | `product:radar`, `priority:p1`, `component:web`, `type:feature` | EXISTS |
| AV-009 | `#17` | "AV-009 — Build Workshop, About and Contact" | **MATCH** — field notes, honest contact | `radar-m1` | `product:radar`, `priority:p1`, `component:web`, `type:feature` | EXISTS |
| AV-010 | `#18` | "AV-010 — Website QA, SEO and deployment" | **MATCH** — route links, VPS deployment docs | `radar-m1` | `product:radar`, `priority:p1`, `component:web`, `type:test`, `area:ci` | EXISTS |
| AV-011 | `#19` | "AV-011 — Scaffold Go modular monolith" | **MATCH** — entrypoint, config, health, embedded UI | `radar-m2` | `product:radar`, `priority:p0`, `component:go`, `type:feature` | EXISTS |
| AV-012 | `#20` | "AV-012 — Create SQLite schema and migrations" | **MATCH** — migration framework, core tables | `radar-m2` | `product:radar`, `priority:p0`, `component:go`, `type:feature`, `area:persistence` | EXISTS |
| AV-013 | `#21` | "AV-013 — Implement atomic first-run Super Admin bootstrap" | **MATCH** — atomic bootstrap, lock after success | `radar-m2` | `product:radar`, `priority:p0`, `component:go`, `type:feature`, `area:auth` | EXISTS |
| AV-014 | `#22` | "AV-014 — Implement authentication, sessions and RBAC" | **MATCH** — Argon2id, secure cookies, CSRF, 5 roles, scoped Member | `radar-m2` | `product:radar`, `priority:p0`, `component:go`, `type:security`, `area:auth` | EXISTS |
| AV-015 | `#23` | "AV-015 — Add audit logging and encrypted router secret storage" | **MATCH** — AEAD, audit, redaction, key outside DB | `radar-m2` | `product:radar`, `priority:p0`, `component:go`, `type:security`, `area:router` | EXISTS |
| AV-016 | `#24` | "AV-016 — Add router profiles and connection diagnostics" | **MATCH** — profiles, encrypted creds, test connection | `radar-m3` | `product:radar`, `priority:p0`, `component:go`, `type:feature`, `area:router` | EXISTS |
| AV-017 | `#25` | "AV-017 — Implement RouterOS capability and version discovery" | **MATCH** — API/API-SSL/REST, version detection | `radar-m3` | `product:radar`, `priority:p0`, `component:go`, `type:feature`, `area:router` | EXISTS |
| AV-018 | `#26` | "AV-018 — Discover router identity, resources and interfaces" | **MATCH** — identity, version, resources, interfaces | `radar-m3` | `product:radar`, `priority:p0`, `component:go`, `type:feature`, `area:router` | EXISTS |
| AV-019 | `#27` | "AV-019 — Discover devices and network identities" | **MATCH** — DHCP/Hotspot/PPPoE, attribution with source/confidence/time | `radar-m3` | `product:radar`, `priority:p0`, `component:go`, `type:feature`, `area:identity` | EXISTS |
| AV-020 | `#29` (canonical) | "AV-020 — Implement bounded traffic collection and aggregation" | **MATCH** — bounded polling, counter delta, health — **NOT** "Freshness taxonomy" | `radar-m4` | `product:radar`, `priority:p1`, `component:go`, `component:web`, `type:feature`, `area:telemetry` | EXISTS |
| AV-021 | `#30` | "AV-021 — Build RADAR dashboard, reports and CSV export" | **MATCH** — dashboard, Member My Usage, CSV, provenance | `radar-m4` | `product:radar`, `priority:p1`, `component:go`, `component:web`, `type:feature`, `area:telemetry` | EXISTS |
| AV-022 | `#31` (and `#6`) | "AV-022 — Package and validate local desktop MVP" | **MATCH** — desktop packaging, backup/restore, pilot | `radar-m6` | `product:radar`, `priority:p1`, `component:go`, `type:feature`, `area:release` | EXISTS (2 issues) |
| AV-023 | `#32` | "AV-023 — Add NetFlow/IPFIX collector" | **MATCH** — v5/v9/IPFIX, exporter config, fixtures | `radar-p2` | `product:radar`, `priority:p2`, `component:go`, `type:feature`, `area:router` | EXISTS |
| AV-024 | `#33` | "AV-024 — Add Syslog and DNS metadata collectors" | **MATCH** — authorized events, DNS metadata, minimization | `radar-p2` | `product:radar`, `priority:p2`, `component:go`, `type:feature`, `area:router` | EXISTS |
| AV-025 | `#34` | "AV-025 — Build evidence-based domain/service classification" | **MATCH** — rules/feeds, evidence/confidence, no HTTPS visibility claim — **NOT** "Versioned binaries/checksums" | `radar-p2` | `product:radar`, `priority:p2`, `component:go`, `type:feature`, `area:telemetry` | EXISTS |
| AV-026 | `#35` (and `#8`) | "AV-026 — Build secure self-hosted VPS installer" | **MATCH** — installer, systemd, HTTPS, WireGuard — **NOT** "Wails desktop packaging" | `radar-p2` | `product:radar`, `priority:p2`, `component:go`, `type:feature`, `area:release` | EXISTS (2 issues) |
| AV-027 | `#36` | "AV-027 — Add multi-router and multi-site operations" | **MATCH** — router grouping, site model, diagnostics — **NOT** "Diagnostics bundle" | `radar-p2` | `product:radar`, `priority:p2`, `component:go`, `type:feature`, `area:router` | EXISTS |
| AV-028 | `#37` | "AV-028 — Design Edge Collector and secure synchronization" | **MATCH** — outbound edge, local buffer, replay — **NOT** "Multi-router / multi-site operations" | `radar-p2` | `product:radar`, `priority:p2`, `component:go`, `type:feature`, `area:router` | EXISTS |
| AV-029 | `#38` | "AV-029 — Evaluate PostgreSQL option and scale thresholds" | **MATCH** — SQLite threshold, benchmark evidence — **NOT** "PostgreSQL/scale thresholds" | `radar-p2` | `product:radar`, `priority:p2`, `component:go`, `type:feature`, `area:release` | EXISTS |
| AV-030 | `#39` | "AV-030 — Add retention governance and operational hardening" | **MATCH** — retention, privacy, audit, restore — **NOT** "VPS/PostgreSQL" | `radar-p2` | `product:radar`, `priority:p2`, `component:go`, `type:feature`, `area:release` | EXISTS |

**Total new issues to create: 0** — All 30 AV-001–AV-030 items have canonical GitHub issues.

## 5. Duplicate & overlap handling

| Issue | Resolution |
|---|---|
| `#28` (AV-020 duplicate) | **Closed** as duplicate of `#29`. **Duplicate of #29**. Do not reopen. |
| `#6` & `#31` (Desktop pilot packaging) | **Map both** to AV-022. Keep both open until implementation evidence exists. Close the non-canonical one after AV-022 delivers. |
| `#35` & `#8` (VPS installer) | **Map both** to AV-026. Keep both open until implementation evidence exists. |
| AV-020 ↔ `#29` | **Canonical:** `#29`. Update `#29` with AV-020 scope, milestone `radar-m4`, labels. |

## 6. E-ISP cross-references (dependencies, not RADAR work)

| E-ISP Issue | Title | RADAR Dependency | Link Type |
|---|---|---|---|
| `#58` | E-ISP-030 — Add versioned RADAR snapshot contract and explicit failures | AV-009, AV-021 (M4) | `blocked by` RADAR |
| `#60` | E-ISP-032 — Prevent RADAR sync from creating billable subscribers | AV-022, M5 | `blocked by` RADAR |
| `#73` | E-ISP-070 — Implement versioned RADAR integration adapter | AV-005, AV-018, M3 | `blocked by` RADAR |

**Action:** Add `blocked by` references from these E-ISP issues to the corresponding RADAR issues when milestones/labels are created. Do NOT create RADAR work for E-ISP needs.

## 7. Creation protocol (when authorized)

When ROCKSOUL authorizes GitHub object creation:

1. **Create labels first** (idempotent; safe to re-run)
2. **Create milestones** (idempotent; safe to re-run)
3. **Update existing issues** in dependency order (M0 → M1 → M2 → M3 → M4 → M5 → M6 → P2):
   - Set milestone per table above
   - Add `product:radar` label and area/priority/component labels per table above
   - For `#29` (AV-020): ensure title/scope matches "bounded traffic collection and aggregation"
   - For `#6` and `#31` (AV-022): cross-reference each other
   - For `#35` and `#8` (AV-026): cross-reference each other
4. **Update E-ISP cross-refs:** Add `blocked by` links from `#58`, `#60`, `#73` to RADAR issues
5. **Update `roadmap/ISSUES.md`:** Add GitHub issue numbers to each AV entry (already present in most cases)
6. **Record in `docs/DECISIONS.md`:** Link GitHub creation to DEC-001..DEC-007 where applicable

## 8. Verification checklist (post-creation)

After creation/update, verify:

- [ ] All 8 `milestone:radar-m*` labels exist
- [ ] All 8 `radar-m*` milestones exist with correct due dates
- [ ] `product:radar` label exists and applied to all 30 AV issues
- [ ] AV-020 maps to `#29` (not a new issue; scope = "bounded traffic collection and aggregation")
- [ ] `#28` remains closed as duplicate
- [ ] `#6` and `#31` both reference AV-022
- [ ] `#35` and `#8` both reference AV-026
- [ ] E-ISP issues `#58`, `#60`, `#73` have `blocked by` links to RADAR issues
- [ ] No `security:exception` issues exist yet (created only if gate exception needed)
- [ ] `roadmap/ISSUES.md` updated with GitHub issue numbers

## 9. Current branch protection

No GitHub objects were created during this audit. The planning branch `planning/radar-audit-2026-12-02` remains isolated. All creation actions require explicit ROCKSOUL authorization.

---

*This crosswalk is derived from read-only GitHub inventory and `roadmap/ISSUES.md`. No GitHub API writes were performed.*
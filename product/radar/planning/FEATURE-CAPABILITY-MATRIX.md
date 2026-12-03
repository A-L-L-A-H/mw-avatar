# RADAR — Feature Capability Matrix

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed. No implementation authorized.

---

## 1. Product Boundary Constraints (Non-Negotiable)

| Constraint | Enforcement |
|---|---|
| MikroTik-first | All router adapters target RouterOS |
| Offline/local-first | No cloud dependency for core operation |
| Laptop/local-install first | Desktop binary is primary deliverable |
| Router integration read-only in MVP | No write verbs in RouterOS adapter output |
| No DPI, TLS interception, private-message inspection | Hard-coded in adapter deny-list |
| No automatic firewall/NAT/DNS/queue/router config changes | D-R06 enforcement |
| Default product remains read-only | Default deny; explicit opt-in for any write |
| Never infer per-device traffic from aggregate counters | Telemetry contract |
| Never equate MAC/IP with person | Identity model |
| Never claim DNS proves content consumption | DNS metadata opt-in, labeled |
| Never promise full HTTPS visibility | Classification confidence caps |

---

## 2. Capability vs Feature Matrix

### M0 — Foundation Freeze (Pilot Gate)

| Capability | Feature | Owner | Evidence Required | Gate |
|---|---|---|---|---|
| **Persistence** | SQLite WAL with versioned migrations | Build | Schema, up/down migrations, version table, legacy JSON→SQLite loader, migration receipt | T001–T003 |
| **Auth Crypto** | Argon2id password hashing | Build | Argon2id params, PBKDF2 lazy rehash, timing-safe compare | T004 |
| **Bootstrap** | Atomic Super Admin creation (one-time, audited) | Build | Idempotent bootstrap, lock after success, audit log entry | T005 |
| **RBAC** | 5 roles enforced server-side: Super Admin, Admin, Analyst, Viewer, Member (scoped) | Build | Every mutating route 403 without valid role/scope; integration tests | T005 |
| **Secret Lifecycle** | AEAD encryption for router credentials, versioned keys, key outside DB | Build | Age/AEAD, key rotation, separate backup, read-only least-privilege router account | T006 |
| **Session Model** | Secure HttpOnly SameSite cookies, CSRF, rotation, rate limiting | Build | No `localStorage` bearer; synthetic `local-unclaimed` removed | T007 |
| **Telemetry Honesty** | No fabricated DNS bytes; nullable fields for unknown values | Build | DNS cache observations never produce traffic totals; zero/unset != fabricated | T008 |
| **Provenance** | Envelope on every API response: `source`, `freshness`, `confidence`, `limitations` | Build | Required on every response (D-R02); golden tests | T009 |
| **Router Read-Only** | Verified adapter: no write verbs in output; parser rejects write commands | Build | Denylist + allowlist (D-R08); parser tests for forbidden verbs | T010 |
| **Workbench Boundary** | Read-only mirror + labeled sandbox; no privileged proxy without user auth | Build | Next.js bridge (`apps/web/app/api/radar/route.ts`) returns `X-Data-Source: fallback`; cannot forward admin ops | T011 |
| **Adversarial Tests** | Telemetry correctness, identity boundaries, fabricated traffic detection, provenance presence | Quality | Independent test suite; runs in CI; must pass for T013 | T012 |
| **CI Reproducibility** | Exact-SHA CI, pinned toolchains, race detector clean, artifact metadata (checksum, SBOM) | Ops | Green on exact commit SHA; artifact metadata published | T013 |
| **Desktop Packaging** | Signed OS binaries, checksums, Wails desktop smoke test | Ops | Installs and launches local daemon on pilot OS | T014 |

### M1 — Pilot Quality

| Capability | Feature | Owner | Evidence Required | Gate |
|---|---|---|---|---|
| **Collector Health** | Semantics: LIVE/STALE/UNAVAILABLE/DEMO; offline, stale, counter reset, dedup | Build | Collector reports state with evidence; golden tests | T101 |
| **Lab Matrix** | Router model, OS, RouterOS version, permissions, protocol/TLS mode, collector interval, evidence artifact | Research | Attached artifact, not a claim; two versions for variance (D-R09) | T102 |
| **Member Gating** | My Usage scope enforced; Member cannot see Super Admin or other Member scopes | Build | Integration test demonstrating scope isolation | T103 |
| **Desktop Packaging** | Per-target OS installer, shortcuts, auto-update awareness | Ops | Smoke test passes on each pilot OS | T104 |
| **Engine Boundary** | Go daemon = canonical; TS sandbox/demo only; parity tests or documented boundary | Build | Decision D-R01, D-R10 enforced; documented | T105 |

### M2 — Telemetry Expansion (Each Requires T102 Lab Evidence + Owner Approval)

| Capability | Feature | Owner | Evidence Required | Gate |
|---|---|---|---|---|
| **Flow/Syslog/DNS** | NetFlow v5/v9/IPFIX, syslog, opt-in DNS metadata, category rules/feeds | Build | Lab evidence per source type; evidence/confidence scores; no HTTPS visibility claim | T201 |
| **VPS Installer** | Systemd service, reverse proxy (Caddy/Traefik), secret injection, HTTPS, WireGuard | Ops | Installed VPS passes smoke test; secret injection verified | T202 |
| **PostgreSQL Option** | Migration from SQLite, scale threshold documentation, benchmark evidence | Build | Threshold documented with lab benchmarks; owner approval (OD-16) | T203 |
| **Edge Collector** | Outbound edge, local buffer, replay, WireGuard/site-to-site, config template | Build | Sync verified in lab; transport per OD-17 | T204 |
| **Retention Governance** | Policy, purge job, audit log, privacy compliance | Ops | Automated purge verified; audit trail intact | T205 |

---

## 3. Role Capability Matrix (Server-Side Enforcement)

| Route Pattern | Super Admin | Admin | Analyst | Viewer | Member (Scoped) |
|---|---|---|---|---|---|
| `POST /api/v1/bootstrap` | ✓ (once) | ✗ | ✗ | ✗ | ✗ |
| `GET /api/v1/health` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `GET /api/v1/status` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `POST /api/v1/auth/*` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `GET /api/v1/users` | ✓ | ✓ | ✗ | ✗ | ✗ |
| `POST /api/v1/users` | ✓ | ✓ | ✗ | ✗ | ✗ |
| `PATCH /api/v1/users/:id` | ✓ | ✓ | ✗ | ✗ | Self only |
| `GET /api/v1/routers` | ✓ | ✓ | ✓ | ✓ | Scoped |
| `POST /api/v1/routers` | ✓ | ✓ | ✗ | ✗ | ✗ |
| `PATCH /api/v1/routers/:id` | ✓ | ✓ | ✗ | ✗ | Scoped |
| `POST /api/v1/routers/:id/test` | ✓ | ✓ | ✓ | ✗ | Scoped |
| `GET /api/v1/telemetry/*` | ✓ | ✓ | ✓ | ✓ | My Usage only |
| `GET /api/v1/reports/*` | ✓ | ✓ | ✓ | ✓ | My Usage only |
| `POST /api/v1/reports/export` | ✓ | ✓ | ✓ | ✓ | My Usage only |
| `GET /api/v1/identity/*` | ✓ | ✓ | ✓ | ✓ | My Usage only |
| `GET /api/v1/admin/*` | ✓ | ✓ | ✗ | ✗ | ✗ |
| `GET /api/v1/provenance/*` | ✓ | ✓ | ✓ | ✓ | My Usage only |

---

## 4. Telemetry Source-Kind Taxonomy (Required for Provenance Envelope)

| Source Kind | Description | Freshness Values | Confidence Range | Example |
|---|---|---|---|---|
| `interface-counter` | `/interface print stats` | LIVE/STALE | 0.9–1.0 | Rx/Tx bytes, packets, errors |
| `ip-accounting` | `/ip accounting` | LIVE/STALE | 0.7–0.9 | Per-IP traffic (if enabled) |
| `dns-cache` | `/ip dns cache print` | LIVE/STALE | 0.3–0.5 | Domain, TTL, **no byte totals** |
| `dhcp-lease` | `/ip dhcp-server lease print` | LIVE/STALE | 0.8–1.0 | MAC, IP, hostname, expires |
| `hotspot-active` | `/ip hotspot active print` | LIVE/STALE | 0.8–1.0 | User, MAC, IP, uptime |
| `pppoe-active` | `/interface pppoe-client print` | LIVE/STALE | 0.9–1.0 | Interface, user, uptime |
| `system-resource` | `/system resource print` | LIVE/STALE | 0.9–1.0 | CPU, RAM, uptime |
| `netflow` | NetFlow/IPFIX export | LIVE/STALE | 0.6–0.8 | Flow records (M2) |
| `syslog` | Syslog authorized events | LIVE/STALE | 0.5–0.7 | Auth, link up/down (M2) |
| `demo-seeded` | Workbench fallback state | DEMO | 0.0 | Marketing/demo only |

---

## 5. Classification Confidence Caps (No HTTPS Visibility Promise)

| Category | Max Confidence | Evidence Required |
|---|---|---|
| Streaming (video/audio) | 0.6 | Domain + port pattern only |
| Social Media | 0.6 | Domain only |
| Gaming | 0.5 | Port + domain pattern |
| Productivity/Work | 0.5 | Domain only |
| Software Updates | 0.7 | Known update domains |
| Malware/Suspicious | 0.4 | Threat feed match only |
| Unknown/Encrypted | 0.0 | Explicitly labeled UNKNOWN |

**Rule:** No category exceeds 0.7 confidence. All HTTPS traffic defaults to UNKNOWN unless domain-based heuristic applies with explicit labeling.

---

## 6. Verification Checklist

- [x] All M0 capabilities map to T001–T014
- [x] All M1 capabilities map to T101–T105
- [x] All M2 capabilities map to T201–T205
- [x] Product boundary constraints listed and non-negotiable
- [x] RBAC matrix covers all route patterns
- [x] Telemetry source-kind taxonomy includes all current sources
- [x] Classification confidence caps explicitly cap at 0.7
- [x] No fabricated values in any capability description

---

*This matrix is derived from read-only audit of ADR-001, IMPLEMENTATION-ROADMAP.md, and OPEN-OWNER-DECISIONS.md. No implementation changes were made.*
# RADAR M3 — Router Integration

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed milestone specification. No work authorized.

---

## 1. Milestone Scope

| Item | Value |
|---|---|
| **Milestone ID** | `radar-m3` |
| **Name** | Router Integration |
| **Target** | AV-005, AV-006, AV-018, AV-019 complete |
| **Exit Gate** | RouterOS REST adapter verified, AEAD secret store, DNS opt-in, least-privilege scripts, device/network identity discovery |
| **Duration** | 4–5 weeks after M2 |
| **Team** | Build, Security, Research, Quality |

---

## 2. Required Owner Decisions

| Decision | ID | Required By | Default if Silent |
|---|---|---|---|
| Read-only enforcement tests | OD-08 / D-R06 | All tasks | Denylist + allowlist |
| DNS metadata opt-in UX | OD-12 | T304 | Explicit onboarding toggle |
| Freshness vocabulary | OD-10 | T301–T304 | LIVE/STALE/UNAVAILABLE/DEMO |

---

## 3. Task Specifications

### T301 — RouterOS REST/Adapter Verification
- **Maps to:** AV-005, AV-006
- **Owner:** Build
- **Depends On:** M2 complete
- **Files:** `apps/radar/internal/router/client.go`, `apps/radar/internal/router/parser.go`, `apps/radar/internal/router/capabilities.go`
- **Acceptance:**
  - Verified API / API-SSL / REST endpoints per capability discovery (M2 T205)
  - Read-only enforcement: denylist + allowlist (D-R06)
  - Counter delta math: handles 32/64-bit wrap, reset detection
  - Error handling: auth failure, network timeout, router busy, capability missing
  - Provenance envelope on every response
  - Integration test against lab matrix (M1 T102)

### T302 — Router Identity, Resources & Interfaces Discovery
- **Maps to:** AV-018
- **Owner:** Build
- **Depends On:** T301
- **Files:** `apps/radar/internal/router/discovery.go`, `apps/radar/internal/router/identity.go`
- **Acceptance:**
  - Identity: router name, board, model, serial, RouterOS version, firmware, architecture
  - Resources: CPU count, RAM total/used, disk total/used, uptime
  - Interfaces: name, type, MAC, MTU, Rx/Tx bytes/packets/errors, running state
  - All with provenance envelope (`source: "interface-counter"`, `source: "system-resource"`)
  - Cached with TTL; freshness reported

### T303 — Device & Network Identity Discovery
- **Maps to:** AV-019
- **Owner:** Build
- **Depends On:** T301
- **Files:** `apps/radar/internal/router/device.go`, `apps/radar/internal/identity/*`
- **Acceptance:**
  - DHCP leases: MAC, IP, hostname, expires, server, `source: "dhcp-lease"`, confidence 0.8–1.0
  - Hotspot active: user, MAC, IP, uptime, bytes, `source: "hotspot-active"`, confidence 0.8–1.0
  - PPPoE active: interface, user, MAC, IP, uptime, `source: "pppoe-active"`, confidence 0.9–1.0
  - Attribution model: `NetworkIdentity` (MAC, IPs, hostnames, sources, confidence, first_seen, last_seen)
  - **Never** equates MAC/IP with person (product boundary)
  - Source-kind and confidence per FEATURE-CAPABILITY-MATRIX.md

### T304 — DNS Metadata Opt-In Collection
- **Maps to:** AV-005 (DNS opt-in)
- **Owner:** Build
- **Depends On:** T301, OD-12
- **Files:** `apps/radar/internal/router/dns.go`, `apps/radar/internal/observation/dns.go`
- **Acceptance:**
  - Opt-in toggle in onboarding/router settings (OD-12 default)
  - When enabled: collects domain, TTL, type, timestamp from `/ip dns cache print`
  - **Never** produces byte totals from DNS cache
  - Provenance: `source: "dns-cache"`, `confidence: 0.3–0.5`, `limitations: ["DNS cache does not contain byte counts", "Domain ≠ page access or content consumption"]`
  - When disabled: no DNS collection; gracefully returns empty with `UNAVAILABLE`
  - Data minimization: TTL-based expiry, no persistent domain history without consent

---

## 4. M3 Exit Gate (All Required)

- [ ] RouterOS REST adapter verified read-only with provenance
- [ ] Router identity, resources, interfaces discovered with evidence
- [ ] Device/network identities discovered with source/confidence/time
- [ ] DNS metadata opt-in working; never fabricates bytes; labeled correctly
- [ ] All responses include provenance envelope

---

## 5. Parallelization

| Group | Tasks | Can Start After |
|---|---|---|
| A | T301 | M2 complete |
| B | T302, T303, T304 | T301 complete (T304 also needs OD-12) |

---

*This milestone spec is derived from read-only audit. No implementation changes were made.*
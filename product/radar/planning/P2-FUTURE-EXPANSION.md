# RADAR P2 — Future Expansion

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed expansion items. Each requires lab evidence + owner approval. No work authorized.

---

## 1. Expansion Discipline (D-R13 / OD-16–OD-18)

**Rule:** No P2 item enters release candidate pipeline without:
1. Lab evidence artifact attached
2. Owner approval recorded in OPEN-OWNER-DECISIONS.md
3. Security/privacy gates passed (SECURITY-PRIVACY-GATES.md)

---

## 2. P2 Items

### T201 — Flow (NetFlow/IPFIX), Syslog, Opt-in DNS Metadata, Category Rules
- **Maps to:** AV-023, AV-024, AV-025 (partial)
- **Owner:** Build + Research
- **Depends On:** M6 complete, T102 lab matrix
- **Prerequisites:** OD-16, OD-17, OD-18 resolved
- **Scope:**
  - NetFlow v5/v9/IPFIX collector with exporter config
  - Syslog listener for authorized events (auth, link, DHCP)
  - Opt-in DNS metadata (already M3 T304; enrichment here)
  - Classification rule feeds: versioned, signed, updateable
  - Evidence/confidence per classification (max 0.7)
- **Lab Evidence Required:**
  - NetFlow collector validated against RouterOS export
  - Syslog events correlated with interface counters
  - Classification confidence measured on real traffic
- **Security/Privacy:**
  - NetFlow/IPFIX: no payload; flow records only
  - Syslog: authorized events only; PII redaction
  - DNS: opt-in maintained; minimization

### T202 — VPS Installer with Systemd, Reverse Proxy, Secret Injection
- **Maps to:** AV-026 (VPS installer)
- **Owner:** Ops
- **Depends On:** M6 complete, T102 lab matrix
- **Prerequisites:** OD-17 resolved
- **Scope:**
  - Installer script: deps, user, directories, systemd unit
  - Reverse proxy: Caddy/Traefik with auto-HTTPS (Let's Encrypt)
  - Secret injection: Age/AEAD key injection at install time
  - WireGuard config template for edge collector sync
  - Backup/restore integration
- **Lab Evidence Required:**
  - Clean VPS install → daemon running → HTTPS accessible
  - Secret injection verified (key not in installer logs)
  - WireGuard tunnel established to local daemon

### T203 — PostgreSQL Option with Migration and Scale Threshold Documentation
- **Maps to:** AV-029
- **Owner:** Build
- **Depends On:** M6 complete, T102 lab matrix
- **Prerequisites:** OD-16 resolved (owner-approved per deployment)
- **Scope:**
  - SQLite → PostgreSQL migration tool
  - Scale threshold documentation: observations/sec, devices, routers
  - Benchmark evidence: SQLite vs PostgreSQL at thresholds
  - Dual-dialect support (SQLite for local, PostgreSQL for VPS)
- **Lab Evidence Required:**
  - Benchmark at 10k, 100k, 1M observations/sec
  - Migration tool tested on production-like dataset
  - Threshold documented with numbers (not estimates)

### T204 — Edge Collector (Outbound, WireGuard/Site-to-Site, Config Template)
- **Maps to:** AV-028
- **Owner:** Build
- **Depends On:** M6 complete, T102 lab matrix, T202
- **Prerequisites:** OD-17, OD-18 resolved
- **Scope:**
  - Lightweight Go binary for edge deployment
  - Local buffer (SQLite) with replay on reconnect
  - WireGuard or site-to-site tunnel (OD-17)
  - Config template: router list, intervals, buffer size
  - Multi-site RBAC (OD-18): single daemon, site-scoped roles
- **Lab Evidence Required:**
  - Edge collector buffers during disconnect, replays on reconnect
  - Tunnel established and verified
  - Site-scoped RBAC enforced

### T205 — Retention Governance (Policy, Purge, Audit)
- **Maps to:** AV-030
- **Owner:** Ops
- **Depends On:** M6 complete
- **Scope:**
  - Retention policy: per-source-kind TTL (configurable)
  - Purge job: scheduled, audited, idempotent
  - Audit log: purge actions logged with provenance
  - Privacy compliance: export/delete per OD-15
- **Lab Evidence Required:**
  - Purge job removes data older than TTL
  - Audit log entries for each purge
  - Export/delete verified for Member data

---

## 3. Expansion Gates (Per Item)

| Item | Lab Evidence | Owner Approval | Security Gate | Privacy Gate |
|---|---|---|---|---|
| T201 | NetFlow/syslog validated, classification measured | OD-16, OD-17, OD-18 | SECURITY-GAP-ANALYSIS.md P1 gates | DNS opt-in, classification caps |
| T202 | VPS install → HTTPS → WireGuard verified | OD-17 | Signed installer, secret injection audit | No telemetry changes |
| T203 | Benchmarks at thresholds, migration tested | OD-16 | Migration preserves encryption | Data stays in PostgreSQL |
| T204 | Buffer/replay, tunnel, site-RBAC verified | OD-17, OD-18 | Edge binary signed, tunnel auth | Site-scoped data isolation |
| T205 | Purge + audit + export/delete verified | — | Purge logged, no data leakage | OD-15 export/delete works |

---

## 4. Anti-Expansion Guardrails

| Guardrail | Enforcement |
|---|---|
| No auto-promote at thresholds | OD-16 default: owner-approved per deployment |
| No WireGuard alternative without approval | OD-17 default: WireGuard or site-to-site |
| No federated RBAC without approval | OD-18 default: single daemon, site-scoped |
| No P2 work before M6 complete | TaskOS dependency: T102 → all P2 |
| Lab evidence required as artifact | Not inline claim; attached file |

---

## 5. Verification Checklist

- [x] All 5 P2 items defined with scope and prerequisites
- [x] Each requires lab evidence + owner approval
- [x] Expansion gates table maps evidence/approval/gates
- [x] Anti-expansion guardrails documented
- [x] Dependencies on M6 and T102 explicit
- [x] No fabricated values in scope descriptions

---

*This expansion plan is derived from read-only audit of IMPLEMENTATION-ROADMAP.md, OPEN-OWNER-DECISIONS.md, and SECURITY-PRIVACY-GATES.md. No implementation changes were made.*
# RADAR — Product Requirements Document

**Parent:** AVATAR — Independent Systems Workshop  
**Product:** RADAR  
**Category:** Network Activity & Usage Analytics  
**Positioning:** MikroTik-first, offline-first, desktop-first, self-hostable  
**Tagline:** YOUR INTERNET IS NOT THAT INNOCENT.  
**Status:** MVP specification

## 1. Problem and product promise

Network owners often have router screens, logs and graphs but no coherent view of devices, available user sessions, bandwidth consumption, usage patterns and observable service categories. RADAR turns available network telemetry into understandable operational information without requiring a cloud subscription or complex deployment.

RADAR does not promise omniscience. It shows what the configured router and telemetry sources actually reveal, when they were observed, and where attribution is uncertain.

## 2. MVP user and journey

Primary user: a network owner/operator or administrator managing a MikroTik network and wanting to run analytics on a laptop first, then on a customer-owned VPS.

Journey:
1. Download and launch RADAR.
2. First-run bootstrap creates the first Super Admin.
3. Sign in and add a MikroTik connection profile.
4. Test connection using a dedicated read-only account.
5. Discover router identity, RouterOS version, resources, interfaces and available session/device data.
6. Register/map discovered devices and network identities.
7. Enable supported telemetry collection.
8. View collector health, devices, sessions and traffic.
9. Review time-series and category summaries only where evidence exists.
10. Export reports and back up local data.

## 3. Identity model

Keep four entities separate:

- **Application account:** person allowed to sign in to RADAR; has role and permissions.
- **Network identity:** account/session observed from Hotspot, PPPoE, RADIUS or another supported source.
- **Device:** network endpoint identified by MAC, IP, DHCP lease, hostname or other available attributes.
- **Attribution:** time-bounded relationship between an identity and a device, with source and confidence.

DHCP/MAC identifies a device, not conclusively the human using it.

Initial roles:
- Super Admin: initial bootstrap owner; full administration.
- Admin: manage routers, identities, users and reports as granted.
- Analyst: view analytics and export permitted reports.
- Viewer: read-only views within assigned scope.
- Member: self-service access to only an explicitly linked network identity/device and approved usage summary; no global network access or sensitive-category details. Member accounts are created by an administrator.

RBAC must be enforced by the server/API, not just the frontend.

## 4. Functional requirements

### P0 — pilot gate

- Single Go executable for local runtime.
- Embedded web UI, bound to loopback by default.
- One-time first-run setup creating exactly one initial Super Admin.
- Argon2id password hashing and secure session management.
- SQLite with versioned migrations.
- Router connection profiles with credentials encrypted at rest.
- MikroTik RouterOS API connector for verified supported v6/v7 workflows; capability/version detection and test connection.
- Prefer read-only router credentials; no configuration-changing operations in initial MVP.
- Router inventory: identity, RouterOS version, uptime/resources where available, interfaces and collector status.
- Device/session discovery from supported sources (DHCP, Hotspot, PPPoE) where available.
- Manual identity/device mapping with source and timestamp.
- Administrator-created Member accounts with a gated My Usage view after explicit, evidence-backed network identity mapping.
- Basic traffic collection from supported counters and/or configured flow telemetry.
- Data freshness and collector health.
- Dashboard: router status, known devices, sessions, upload/download and recent collection state.
- Time filters and daily usage summaries.
- CSV export.
- Structured logs, graceful shutdown and restart-safe collection.
- Backup/restore with documented encryption-key handling.
- Desktop packaging for the agreed pilot OS.

### P1 — after reliable core telemetry

- NetFlow v5/v9 and IPFIX ingestion.
- Syslog ingestion.
- DNS metadata ingestion and configurable domain categorization.
- Categories: VPN indicators, gambling-related domains, adult-content domains, gaming, film/streaming, social media and Google services.
- Per-user/device attribution only where evidence supports it.
- Scheduled reports and multi-router support.
- Expanded RouterOS capabilities and diagnostics.

### P2 — expansion

- VPS installer, HTTPS and domain configuration.
- PostgreSQL option for higher scale/concurrency.
- Edge collector for remote/segmented networks.
- Authenticated synchronization to central self-hosted server.
- Multi-site overview and optional organization model if validated.
- Additional vendors, alerts, retention and configurable dashboards.

## 5. Category analytics — evidence, not accusations

RADAR classifies available metadata; it does not inspect private messages or reveal the full content of HTTPS sessions.

Every observation should retain category, matched indicator, source (DNS/flow/router metadata/rule feed), observed time window, evidence/confidence, rule/feed version and ambiguity.

Limitations:
- Encrypted DNS, VPNs, QUIC/ECH, NAT, shared devices and incomplete flow visibility reduce attribution.
- A domain lookup does not prove a person opened a page or consumed content.
- Categories overlap and require maintained classification sources.
- Hardware offload or unsupported traffic paths may bypass collection.
- VPN detection is an indicator, not guaranteed tunnel identification.
- MAC/IP does not identify a human.

Use “observed domain/category indicator” rather than “person accessed content” unless evidence supports the stronger statement. Monitoring must be authorized, proportionate and disclosed as required.

## 6. Non-functional requirements

- Core UI, authentication, configuration and historical reports work without external cloud access.
- Collectors still need an active network path to retrieve new data; offline-first does not mean collecting while disconnected.
- Mark unreachable sources stale/offline; never show stale values as live or convert missing samples into zero.
- No automatic destructive router configuration.
- Encrypt credentials at rest and use encrypted transport.
- Secure, HttpOnly, SameSite cookies; CSRF protection for cookie-based mutations.
- Rate-limit authentication; audit administrative changes and exports.
- Configurable retention, backup and restore.
- Stable migrations, graceful shutdown, bounded polling and timeouts.
- Laptop-friendly resource use.

## 7. MVP acceptance criteria

A pilot is accepted when:
1. Clean install launches without Docker or external DB services.
2. First-run setup creates the initial Super Admin and cannot be replayed.
3. Login/logout and RBAC work server-side.
4. Router profile can be added and tested; failures are understandable.
5. Supported router/interface/device/session facts show source and timestamp.
6. Traffic uses correct units and aggregation windows with freshness metadata.
7. Disconnected router appears stale/offline, not live.
8. Data survives restart.
9. CSV matches selected range and timezone.
10. Backup can be restored from documented steps.
11. Tests cover bootstrap, auth, RBAC, encryption, migrations and collector failures.
12. UI distinguishes observed facts, inferred categories and unavailable data.

## 8. Out of scope for initial pilot

Private-message inspection, HTTPS decryption, privacy bypass, automatic blocking/firewall changes, full ISP billing, SaaS billing, AI judgments about individuals, and guaranteed identification of every person behind shared devices, NAT or VPN.

## 9. Identity, accounts and access scope

Application accounts are separate from network identities, devices and sessions. See [ACCESS-MATRIX.md](ACCESS-MATRIX.md) and [DATA-MODEL.md](DATA-MODEL.md).

Initial roles: Super Admin, Admin, Analyst, Viewer and Member. Member accounts are administrator-created and receive an explicit identity scope. A Member dashboard is enabled only after an evidence-backed account/device mapping is confirmed. Every permission is enforced server-side.

Do not create an application account automatically from a DHCP lease. A Member account can only see an explicitly linked network identity and approved usage summary. Shared/ambiguous devices are not assigned as personal facts.

Sensitive category results remain network-level aggregates by default; the default product does not expose a named person's sensitive category history.

## 10. Pilot telemetry truth

The first pilot's capabilities depend on actual router configuration:
- API polling can discover supported router resources and records, but is not a universal per-device traffic source.
- DHCP leases are device evidence, not human identity.
- HotSpot and PPP active sessions can provide account/address/session evidence when those services are used.
- Per-session byte counters must be verified for the selected RouterOS setup.
- Interface counters provide interface totals only.
- Per-user/device historical traffic requires a verified per-session source or a separate flow/accounting source.
- Traffic Flow is P1 because it requires configuration and has hardware-offload coverage limits.
- DNS metadata is optional P1 and must come from a source that demonstrably preserves relevant client/query information.

If a source does not provide a metric, show “not available” or “not configured”; do not estimate per-user values from interface totals.

## 11. Role and member access

See [ACCESS-MATRIX.md](ACCESS-MATRIX.md). P0 supports operator roles and administrator-created Member accounts. A gated My Usage view is enabled only after explicit, evidence-backed identity mapping. A Member sees only their linked network identity/device and approved usage summary. If mapping is unavailable, the account remains unlinked and the UI says so. Sensitive categories remain aggregate-only.

## 12. Data lifecycle and source quality

Use [DATA-MODEL.md](DATA-MODEL.md) for canonical entities, timestamps, identity history, attribution confidence, raw/aggregate retention and idempotency. Use [TELEMETRY-MATRIX.md](TELEMETRY-MATRIX.md) for source-specific capability and caveats. Use [SECURITY-PRIVACY.md](SECURITY-PRIVACY.md) for collection boundaries and [INSTALL-OPERATIONS.md](INSTALL-OPERATIONS.md) for deployment lifecycle.

## 13. Required pre-pilot evidence

Record exact router model/board, RouterOS version/packages, transport and certificate, read-only permissions, DHCP/HotSpot/PPP/RADIUS configuration, bridge/VLAN/NAT/offload topology, DNS path, available counters and sample traffic comparison. Do not claim a supported integration from a successful TCP connection alone.

See [docs/OPEN-DECISIONS.md](../../docs/OPEN-DECISIONS.md) and [docs/REFERENCE-SOURCES.md](../../docs/REFERENCE-SOURCES.md).

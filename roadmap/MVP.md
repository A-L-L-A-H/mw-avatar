# AVATAR & RADAR — MVP Delivery Plan

## Definition of MVP

There are two related but separately deployable deliverables:

1. **AVATAR public brand website** — parent brand, original logo/design system, Products, Services and Workshop, with RADAR as the first product.
2. **RADAR application MVP** — local all-in-one Go application that completes a useful MikroTik monitoring journey on a laptop.

VPS deployment is the next deployment target using the same RADAR engine. Do not couple the marketing website to the Go application runtime.

## Track A — AVATAR brand and website

### A0: Foundation
- Finalize brand system and voice.
- Produce Split-A logo studies and select final vector mark.
- Produce wordmark, lockups, monochrome/reversed/acid variants and favicon.
- Establish type, color, spacing, graphic and motion tokens.

### A1: Website
- Homepage: manifesto and parent-brand positioning.
- Products overview and RADAR landing page.
- Services overview and CONNECT/HOST/BUILD/RUN detail pages.
- Workshop, About and Contact.
- Functional navigation, metadata, responsive design and honest contact flow.
- No fake customers, metrics, capabilities or case studies.

### A2: Release
- Verify all routes, keyboard navigation, mobile breakpoints, reduced motion, performance and SEO.
- Configure avatar.net.id.
- Deploy independently to customer-owned hosting/VPS.
- Document build, deploy and rollback.

**Brand website acceptance:** AVATAR reads as an independent systems workshop; RADAR reads as first product only; Products/Services/Workshop are distinct; SVG logo variants exist; no generic AI/SaaS template remains; all routes work and claims are truthful.

## Track B — RADAR local application

### B0: Core foundation
- Go application lifecycle and config.
- SQLite migrations.
- Embedded frontend served by Go.
- Structured logging and graceful shutdown.
- Local bind to loopback by default.

### B1: Onboarding and access
- First-run detection.
- One-time atomic Super Admin bootstrap.
- Argon2id password hashing.
- Login/logout and secure sessions.
- Server-enforced RBAC: Super Admin, Admin, Analyst, Viewer and scoped Member.
- Administrator-created Member accounts with a gated My Usage view after evidence-backed identity mapping.
- Audit events for privileged actions.

### B2: MikroTik
- Router profiles and encrypted credentials.
- Read-only connection test.
- Version/capability discovery.
- Router identity, resources and interfaces.
- Device/session discovery for supported DHCP, Hotspot or PPPoE sources.
- Clear errors and collection freshness.

### B3: Analytics
- Polling lifecycle with timeout/backoff/jitter.
- Traffic counters with correct delta/reset handling.
- Device/identity mapping with evidence.
- Dashboard, time filters and daily summary.
- Scoped Member My Usage view only for verified identity mappings; sensitive category results remain network-aggregate.
- CSV export.
- Stale/offline state and telemetry-source details.

### B4: Local pilot
- Install/run on agreed laptop OS.
- Data persistence after restart.
- Backup/restore tested.
- End-to-end test with lab/authorized MikroTik.
- Pilot documentation and known-limitations page.
- Desktop wrapper/package when core browser-local runtime is stable.

## Track C — Telemetry expansion

After core MVP collection is dependable:
- NetFlow/IPFIX.
- Syslog.
- DNS metadata.
- Configurable classification feeds/rules.
- VPN indicators and domain/service categories.
- Evidence, confidence, source and observed-time display.
- Retention and privacy controls.

Do not claim category coverage until validated against actual telemetry. Encrypted DNS, VPNs, HTTPS, NAT, shared IPs and hardware offload limit visibility.

## Track D — VPS deployment

- Linux service and dedicated unprivileged account.
- systemd unit and persistent data directory.
- TLS/reverse proxy setup.
- Verified install artifact and checksum/signature.
- Safe upgrade, backup and rollback.
- Explicit remote-router connectivity design: WireGuard or future Edge Collector.
- Never expose RouterOS management ports to the public internet by default.

## Release gates

**Gate 1 — Brand public preview:** brand/logo and responsive site complete; content truthful.

**Gate 2 — Local technical alpha:** bootstrap, auth, SQLite and router connection work.

**Gate 3 — Local pilot:** discovery, traffic, analytics, export, backup and restart persistence work on an authorized lab/client router.

**Gate 4 — Desktop MVP:** packaged desktop app can be installed and launched without Docker or separate DB.

**Gate 5 — Self-hosted VPS:** repeatable installer, HTTPS, secure private-router path, backup and upgrade validated.

## MVP definition of done

A feature is not complete because a screen exists. It is done when implementation, tests, failure behavior, docs and acceptance evidence exist. Record unsupported router variants and missing telemetry explicitly.

## Documentation baseline and coding handoff

The planning set now includes:
- Master brand/business blueprint and approved copy.
- Visual identity and logo specification.
- Route-by-route website specification and canonical v0 build prompt.
- Service playbook and engagement shape.
- RADAR PRD, architecture, conceptual data model and telemetry matrix.
- App roles/access scopes and security/privacy threat model.
- Installation/operations, QA test plan and glossary.
- Decision register, open owner/pilot decisions and Definition of Ready/Done.

See [docs/READY-TO-CODE.md](../docs/READY-TO-CODE.md). The documentation baseline is ready for implementation slicing. It does not mean the site, logo or RADAR app has been implemented.

## Remaining owner inputs

See [docs/OPEN-DECISIONS.md](../docs/OPEN-DECISIONS.md). The first implementation can begin with brand/website work and RADAR foundation. Before RouterOS compatibility is declared or per-user metrics accepted, capture the actual router model, firmware, permissions, configuration, topology and counter evidence. Before desktop release, select and test the first operating system. Before public launch, confirm contact/legal details and domain/name clearance.

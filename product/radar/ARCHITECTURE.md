# RADAR — Technical Architecture

## 1. Architecture principle

Build a **modular monolith in Go** with one product runtime and multiple deployment modes. Do not create microservices for the first MVP.

One codebase supports:
1. **Local/browser mode:** Go HTTP server + embedded frontend, loopback-only, SQLite.
2. **Desktop mode:** same Go runtime and UI packaged in a Wails shell when desktop packaging is ready.
3. **Self-hosted VPS mode:** same application binary as a Linux systemd service behind a reverse proxy and HTTPS.
4. **Future edge mode:** a separate lightweight collector/forwarder with local buffering and authenticated outbound sync.

Offline-first means the application and historical data work locally. New telemetry still requires a working path to the monitored router.

## 2. Suggested stack

| Area | Choice |
|---|---|
| Core | Go |
| HTTP | net/http plus small maintained router if needed |
| UI | TypeScript/React build embedded into Go |
| Desktop wrapper | Wails; same Go packages |
| Local DB | SQLite with WAL and versioned migrations |
| Query layer | sqlc or small explicit repository layer |
| Password hashing | Argon2id |
| Secrets at rest | AEAD encryption; key protected separately from DB |
| MikroTik | RouterOS API adapter; REST adapter for supported RouterOS v7 deployments |
| Flow telemetry | NetFlow/IPFIX in a later milestone |
| Events | Syslog in a later milestone |
| VPS process | systemd, unprivileged service account |
| TLS | Caddy or another maintained reverse proxy |
| Packaging | checksummed/signed release artifacts |

Pin dependency versions, review licenses and generate an SBOM for releases.

## 3. Suggested repository layout

    cmd/radar/main.go
    internal/app/
    internal/bootstrap/
    internal/auth/
    internal/authorization/
    internal/audit/
    internal/users/
    internal/identities/
    internal/devices/
    internal/routers/mikrotik/api/
    internal/routers/mikrotik/rest/
    internal/routers/mikrotik/capabilities/
    internal/collectors/polling/
    internal/collectors/flow/
    internal/collectors/syslog/
    internal/collectors/dns/
    internal/analytics/
    internal/reports/
    internal/database/
    internal/secrets/
    internal/web/
    internal/config/
    migrations/
    web/
    packaging/desktop/
    packaging/linux/
    packaging/scripts/

## 4. Domain model

Initial entities:
- app_users: login identity, password hash, status, timestamps.
- roles, permissions, user_roles: server-enforced access.
- router_connections: address, port, protocol, label, encrypted credential reference, enabled state.
- router_snapshots: identity, version, resource/interface observations and timestamps.
- devices: MAC/IP/hostname/vendor, first/last seen, source and confidence.
- network_identities: Hotspot/PPPoE/RADIUS identity, source and external identifier.
- sessions: identity/device/router, start/end, observed IP and source/quality.
- device_identity_links: time-bounded attribution and evidence.
- traffic_samples: router/interface/device/flow key, direction, bytes/packets, interval and source.
- flow_records (later): source/destination, protocol, ports, counters, times, exporter and sampling metadata.
- domain_observations (later): domain, source/resolver, client identity if supportable, time and classification evidence.
- category_rules: source/version/category/pattern/expiry.
- category_observations: category, source observation, confidence/evidence and time.
- audit_events: actor, action, target, time, outcome and safe metadata.
- app_settings: non-secret settings.

Use UTC internally, display in configured timezone. Preserve observation provenance and units.

## 5. Collector lifecycle

Each collector uses context cancellation, bounded timeouts, jittered polling and bounded queues. Record success, failure, last success and freshness per source. Back off on failure and expose diagnostics. Never treat failed polling as zero traffic. Handle router reboot/counter reset without negative deltas. Record source and observed time for session/device facts. Make collection interval configurable and appropriate for router capacity.

## 6. MikroTik connector

Use a connector interface instead of coupling the app to one API method:
- RouterOS API/API-SSL for verified supported workflows across v6/v7.
- REST adapter for supported RouterOS v7 environments.
- Capability discovery before presenting features.
- Clear DNS, network, TLS, authentication, protocol and permission errors.
- Dedicated read-only RouterOS account.
- No automatic firewall, NAT, DNS or queue changes in MVP.
- Document least-privilege permissions and prerequisites.
- Never expose router management ports directly to the public internet as the default.

## 7. VPS-to-private-router connectivity

A VPS generally cannot reach a router behind a private LAN. Prefer:
1. WireGuard/site-to-site tunnel between customer network and VPS; or
2. future local Edge Collector making an outbound authenticated connection to the VPS.

Document firewall restrictions, tunnel health, key rotation and source allowlists. Do not instruct users to expose management API ports publicly.

## 8. Security model

- Bootstrap Super Admin only when no app account exists; lock atomically in a DB transaction.
- Argon2id password hashing; never store plaintext or reversible passwords.
- Secure cookie sessions; CSRF protection on cookie-authenticated mutations.
- Server-side RBAC on every protected endpoint.
- Encrypt router credentials with authenticated encryption; keep key separate from DB backups and document restore.
- Local mode binds to 127.0.0.1 by default; LAN exposure requires explicit opt-in.
- VPS mode requires HTTPS and secure cookies.
- Rate limit login; audit admin changes, credential updates, exports and role changes.
- Redact secrets and sensitive identifiers from logs.
- Validate inputs, bound router calls and support backup/restore, retention and secure deletion.

## 9. Deployment

### Local
One executable, local data directory, SQLite, embedded frontend, loopback bind, no cloud login and no external DB service. Wails shell can provide native desktop UX.

### VPS
Linux binary, systemd, dedicated unprivileged service user, restrictive data directory, reverse proxy/HTTPS, first-run admin bootstrap, firewall guidance and secure tunnel for private router access.

### Installer requirements
- Test and document supported Linux distributions.
- Verify release checksum/signature.
- Refuse unsupported OS/architecture rather than guessing.
- Create service user/directories with least privilege.
- Back up before migration; preserve data on upgrade.
- Document rollback and uninstall.
- Never ask users to pipe unverified remote content directly into a root shell.
- Provide dry-run or confirmation for destructive actions.

## 10. Testing

Unit tests: bootstrap lock, password hashing, policy checks, secret encryption, traffic delta math, counter resets, time aggregation and evidence classification.

Integration: SQLite migrations, repositories, HTTP auth/RBAC, collector lifecycle.

Adapter tests: sanitized RouterOS fixtures/mocks; verify against lab MikroTik before claiming compatibility.

Failure tests: timeout, auth failure, router offline, stale data, disk full, corrupt backup, restart.

E2E: first-run, add router, collect, dashboard, export, restart persistence.

Release tests: install/upgrade/uninstall and desktop packaging for supported OS.

## 11. Guardrails

- Modular monolith first.
- No PostgreSQL requirement for laptop MVP.
- No Docker requirement for end users.
- Keep UI and Go runtime testable but package together.
- No AI inference about sensitive personal behavior.
- No claim of complete HTTPS visibility.
- Device identity is not human identity.
- Stale telemetry is not live telemetry.

## 12. Verified RouterOS reference constraints

Use [docs/REFERENCE-SOURCES.md](../../docs/REFERENCE-SOURCES.md) as the reference index. The current official MikroTik documentation trail establishes these implementation constraints:

- RouterOS API uses TCP 8728 and secure API on 8729; API-SSL certificate behavior must be reviewed and validated. Do not silently disable TLS verification.
- RouterOS REST is a RouterOS v7 feature and is exposed through the web service. Use HTTPS with a trusted certificate for production; do not use plain HTTP for production credentials.
- RouterOS Traffic Flow supports NetFlow v1/v5/v9 and IPFIX. MikroTik documents that Traffic Flow sees CPU-processed traffic and does not see hardware-offloaded traffic such as hardware-offloaded bridged traffic.
- HotSpot active-session information can expose username, address, MAC and session attributes when HotSpot is in use.
- PPP active information and RADIUS accounting depend on the configured PPP/AAA path.
- DHCP leases provide endpoint/address mapping, not verified human identity.
- RouterOS DNS can serve remote clients when configured as a resolver; if remote DNS requests are enabled, access to port 53 must be restricted to known hosts. RADAR must not enable or reconfigure this automatically.

These are source-level constraints, not a promise that every field is available on every RouterOS release. Exact endpoint names, permissions, object properties, TLS behavior and supported commands must be verified against the chosen router firmware and lab fixtures.

## 13. Per-user traffic feasibility gate

Do not implement the UI as though API inventory automatically means per-user analytics.

For the pilot:
1. Identify which session/account models are active (HotSpot, PPP/PPPoE, RADIUS or none).
2. Verify whether the source exposes per-session counters in the actual configuration.
3. If only interface counters exist, show interface-level totals only.
4. If a flow collector is required, validate topology, hardware offload, exporter fields and identity correlation before promising per-device visibility.
5. Leave unmatched flow records unattributed.

## 14. Frontend and desktop boundary

The domain services and collector lifecycle must be independent of Wails. Wails is a desktop presentation shell, not the product's application architecture. The same application services and embedded frontend should be usable in a native desktop mode and a headless HTTP server mode. Avoid making core behavior depend on desktop-only bindings.

## 15. Detailed companion specifications

- [Data model](DATA-MODEL.md)
- [Telemetry matrix](TELEMETRY-MATRIX.md)
- [Role/access matrix](ACCESS-MATRIX.md)
- [Security and privacy](SECURITY-PRIVACY.md)
- [Installation and operations](INSTALL-OPERATIONS.md)
- [QA test plan](../../roadmap/QA-TEST-PLAN.md)
- [Decision register](../../docs/DECISIONS.md)

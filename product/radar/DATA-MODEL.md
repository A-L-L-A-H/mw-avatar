# RADAR — Conceptual Data Model

This is a logical model, not a mandate to create every table in the first migration. Begin with entities required by P0 and add advanced telemetry tables when their collectors are implemented.

## 1. Core separation

RADAR must distinguish:

1. **Application user** — account permitted to sign in to RADAR.
2. **Network identity** — username or accounting identity observed on a router/network (HotSpot, PPPoE, RADIUS, etc.).
3. **Device** — endpoint with a MAC/IP/hostname or stable identifier.
4. **Network session** — time-bounded connection/accounting session.
5. **Observation** — fact collected from a source at a particular time.
6. **Attribution link** — a time-bounded, evidence-backed relationship between network identity, device and address.

Never assume one app account equals one network identity, or one IP/MAC equals one human.

## 2. Logical entities

### Workspace / installation
MVP is a single-owner installation (one customer/network environment), not a multi-tenant SaaS platform. Model a local installation/workspace ID if useful for future export/import, but do not build tenant billing or cross-tenant isolation into P0.

### AppUser
- id (stable UUID)
- username (normalized unique)
- display_name
- password_hash (Argon2id)
- status (active/disabled/locked)
- created_at, updated_at, last_login_at
- must_change_password / recovery state as needed

No plaintext password. Do not store password reset secrets in ordinary logs.

### Role / Permission / UserRole
Initial roles: Super Admin, Admin, Analyst, Viewer. Server-side permissions cover user management, router management, configuration, analytics read, report export, audit read and backup operations. Super Admin bootstrap is one-time and transactional.

### Router
- id
- display_name
- management_address (private/local address or approved tunnel address)
- protocol (api-ssl/api/rest-https)
- port
- router_identity
- routeros_version
- model/board/architecture where available
- enabled
- credential_secret_id
- created_at, updated_at, last_seen_at

Do not store secrets directly in ordinary router rows.

### Secret
- id, encrypted_value, nonce, key_version, created_at, rotated_at
- encryption key source is outside the database file and backed up separately with controlled access.

### RouterCapability
- router_id
- capability key and supported/unsupported/unknown state
- detection source and time
- reason or minimum prerequisite
- verified adapter/version

UI must not show unverified capabilities as available.

### Interface
- router_id, external_id, name, type, enabled, role (LAN/WAN/unknown), observed_at
- direction mapping is a site/router configuration, not guessed from interface name.

### Device
- id
- network scope (router/site/segment/VLAN where known)
- MAC address (normalized, nullable)
- hostname (nullable, source-backed)
- vendor hint (nullable and explicitly best-effort)
- first_seen_at, last_seen_at
- status and source

MAC randomization, cloning and shared devices mean the record may represent a changing endpoint.

### NetworkIdentity
- id
- source type (hotspot, ppp, radius, dhcp-associated, manual, unknown)
- external username/account identifier (protect according to policy)
- display label
- source router / NAS
- first_seen_at, last_seen_at

Do not copy router administrative accounts into network identities.

### NetworkSession
- id
- router_id
- network_identity_id nullable
- device_id nullable
- external_session_id nullable
- assigned_ip
- mac_address nullable
- started_at / last_observed_at / ended_at nullable
- source and evidence
- upload_bytes / download_bytes only if directly supported by that source
- status: active, ended, unknown, stale

Use timestamps, not just current IP, to handle address reuse.

### AttributionLink
- id, network_identity_id nullable, device_id nullable, IP address
- valid_from, valid_to
- evidence_source
- evidence_description (safe, concise)
- confidence class (direct, strong, inferred, unknown)
- created_at

Never silently upgrade an inferred link into verified identity. Preserve history.

### TrafficSample
- id
- router_id
- interface_id nullable
- device_id nullable
- network_session_id nullable
- source_type
- interval_start, interval_end
- bytes_in, bytes_out (raw direction)
- packet counters optional
- network perspective / direction mapping ID
- is_sampled, sampling_ratio nullable
- freshness/quality flags

Only set device/session foreign keys when the collector provides evidence. Interface samples remain interface-level.

### FlowRecord (later)
Exporter ID, template ID/version, flow start/end, source/destination addresses and ports, protocol, counters, sampling metadata, observation time, sequence/quality flags and source. Minimize raw retention.

### DNSObservation (later, opt-in)
Resolver/source, client endpoint if known, query name, query type, response metadata if allowed, observed_at, TTL if available, source quality and retention expiry. Query record does not mean page view.

### CategoryRule / CategoryObservation (later)
Rules have source, version, scope, effective dates, expiry and category. Observations retain matched indicator, source observation ID, category, confidence, evidence, time and ambiguity. Avoid storing per-person sensitive categories by default; aggregate by network.

### SourceHealth
Router/source, status, last_attempt_at, last_success_at, last_error_code (no secret), expected interval, freshness threshold, missed sequence/template gaps and health metadata.

### AuditEvent
Actor app user, action, target, timestamp, outcome, request/session context and redacted metadata. Audit credential changes, user/role changes, router changes, export and backup actions.

## 3. Relationship rules

- One router has many interfaces, devices, sessions and samples.
- A device can be associated with multiple network identities over time.
- A network identity can use multiple devices over time.
- A session can reference one or more observed endpoint attributes, but unknowns remain nullable.
- Traffic can be linked to a device/session only when evidence supports the mapping.
- A flow can correlate to an IP/device only within a valid time window and network scope.
- Shared NAT and address reuse can make attribution impossible; preserve unattributed flow.

## 4. Data quality conventions

- Store time in UTC; show the configured local timezone in UI and exports.
- Store bytes as integer values; convert to human-readable units only for display.
- Normalize MAC addresses and IP addresses.
- Keep external router IDs as opaque values with router scope.
- Every observation records source and observed time.
- Missing, null, unsupported and zero are separate states.
- Handle counter reset/reboot without negative usage.
- Use idempotency keys or uniqueness constraints to prevent duplicate samples on retry.
- Preserve sampling ratio and exporter sequence gaps for flow data.

## 5. Retention starting proposal

Defaults require client/operator review before production:
- Device/session observations: 30 days.
- Raw flow/DNS observations, when enabled: 7 days maximum by default.
- Hourly/daily aggregates: 90 days to 12 months, configurable.
- Audit events: 12 months or customer policy.
- Sensitive category results: network-level aggregates only by default, with shorter raw retention and role restrictions.

Do not retain raw query/flow details forever. Provide purge jobs, export/deletion behavior and backup retention documentation. Retention changes must be auditable.

## 6. P0 schema subset

Start with app_users, roles/permissions, router_connections, secrets, router_snapshots, interfaces, devices, network_identities, sessions, attribution_links, traffic_samples, source_health, app_settings and audit_events. Add flow/DNS/category tables only with their collector implementation.
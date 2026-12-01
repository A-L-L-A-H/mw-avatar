# RADAR — Telemetry Source & Capability Matrix

This matrix prevents the product and sales copy from promising data a router cannot provide. Source behavior must be validated against target router model, RouterOS version, packages, configuration and topology.

## 1. Sources and expected capability

| Source | What it can provide | Attribution quality | MVP sequence | Important limitation |
|---|---|---|---|---|
| RouterOS API / API-SSL | Router identity, version/resources, interfaces, supported DHCP/session records and counters | Depends on object | P0 | Requires enabled service and least-privilege permissions. Not a universal per-device traffic source. |
| RouterOS REST (supported v7) | Similar resource access through HTTPS REST endpoints | Depends on object | P0 adapter only if needed | RouterOS v7 feature. HTTPS required for production. Feature parity and command behavior need validation. |
| DHCP leases | Lease IP, MAC and available hostname/status | Device association, not human | P0 | Address and lease can change; MAC randomization and shared devices complicate identity. |
| HotSpot active sessions | Active username, address, MAC and session attributes available on that RouterOS version | Stronger network-account link | P0 where configured | Only when HotSpot is used; username is not proof of the person operating the device. |
| PPP active sessions | Active PPP account and assigned address/session attributes available | Stronger network-account link | P0 where configured | Only when PPP/PPPoE is used; verify fields and counters for target version. |
| RouterOS local interface counters | Aggregate byte/packet counters by interface | Network/interface level | P0 | Cannot fairly allocate interface total to individual devices without additional telemetry. |
| RouterOS per-session/user counters | Bytes/packets for specific HotSpot/PPP/User Manager records if exposed by supported configuration | Account/session | P0 only after lab verification | Do not assume every RouterOS setup exposes the same counters or historical accounting. |
| RADIUS accounting source | Start/interim/stop accounting records with username, session ID, NAS, addresses and counters when configured | Account/session | P1 | Requires an existing or explicitly deployed RADIUS accounting path; not automatically present. |
| Traffic Flow / NetFlow v5/v9 / IPFIX | Flow metadata such as source/destination IP, ports, protocol, counters and times depending on template | IP/time correlated to device/session | P1 | Router exports only CPU-processed traffic; hardware-offloaded traffic may be missing. Not payload/content. |
| Syslog | Router events/logs useful for diagnostics and selected session/system events | Event-dependent | P1 | Depends on configured topics and remote target; logs are not a complete packet/accounting history. |
| DNS metadata source | Queried domain, time and client/resolver data if source exposes it | Querying endpoint if preserved | P1 / opt-in | RouterOS DNS cache alone must not be assumed to provide complete per-client query history. May require an approved resolver/log export. |
| External resolver/RADIUS/flow collector | More complete supported telemetry if the client already operates it | Depends on identifiers | P1/P2 | Separate integration, access and retention decisions required. |

## 2. What the first pilot can honestly show

The pilot starts with what is available:
- Router health and resources.
- Interfaces and aggregate interface traffic.
- DHCP device inventory.
- Current HotSpot/PPP sessions when those services are in use.
- Direct per-session counters only if confirmed for the selected configuration.
- Historical counters from polling only for the entity actually measured.

**Critical rule:** interface totals must remain interface totals. Do not divide, estimate or allocate them among devices to create a fake per-user graph.

If the pilot does not expose per-device/session counters, the UI should state: “Per-device traffic is not available from the current router telemetry. Add a supported flow/accounting source to enable it.”

## 3. Identity and correlation ladder

Use evidence in this order, while preserving source and time:

1. RADIUS accounting session ID/account + NAS and session timestamps, if present.
2. HotSpot authenticated username and active session address/MAC at observed time.
3. PPP active username/account and assigned address at observed time.
4. DHCP lease mapping from IP to MAC/hostname at observed time.
5. Device-only observations based on MAC/IP.
6. Unknown/unattributed.

This is not a certainty ladder about a human. It is a network-account/device correlation ladder.

A device may be shared. MAC address can be randomized. An IP address can be reassigned. NAT can merge many endpoints behind one public address. Keep time-bounded observations and never permanently attach an IP to a person.

## 4. Traffic direction and units

Store raw counters/flows first. Derive upload/download only relative to an explicitly configured network perspective (for example subscriber LAN versus WAN). The same source/destination pair can be upload from one perspective and download from another.

- Store bytes as integer quantities where possible.
- Keep raw and normalized directions separate.
- Preserve sample interval and source.
- Handle counter wrap/reset and router reboot.
- Never sum overlapping sources twice.
- Do not merge interface counters and flow counters without source-aware aggregation rules.
- Label estimates, sampled data and missing periods.

## 5. Flow telemetry details

Traffic Flow is a later source, not a guaranteed MVP feature. Parser must handle template-based records for v9/IPFIX, exporter identity, sequence gaps, sampling metadata, active/idle timeouts and malformed packets. Record exporter and template metadata.

Flow records are network metadata. They do not disclose HTTP paths, private messages or encrypted payload content. Source/destination IP may map to shared CDNs or infrastructure, so domain/service classification by IP alone is low confidence.

## 6. DNS and domain classification

DNS metadata is optional and requires an explicitly configured, approved source. Do not silently alter router DNS, force clients to use a resolver, install certificates or enable traffic interception.

A DNS query means a hostname was resolved or requested; it does not prove a user opened or consumed content. Attribution must preserve endpoint, query time, resolver, source and correlation evidence. Encrypted DNS or alternate resolvers can result in missing observations.

Classifications must be:
- Rule/source versioned.
- Dated and expirable.
- Explainable (matched indicator and source recorded).
- Marked as exact, inferred, ambiguous or unknown.
- Aggregated by network by default for sensitive content classes.
- Never shown as proof of a person's intent.

## 7. Coverage states in the UI

Every data view must use one of:
- **Live / Fresh:** source has reported within its configured freshness window.
- **Delayed:** source reports, but newer data is expected.
- **Stale:** last observation is older than the configured threshold.
- **Unavailable:** source failed or feature is unsupported.
- **Not configured:** source is not enabled.
- **Partial:** only a subset of relevant traffic/devices is observed.
- **Estimated / Inferred:** derived from imperfect correlation.

Zero is a real measured value, not a synonym for missing telemetry.

## 8. Pilot discovery worksheet

For each customer router record:
- Model/board/architecture.
- RouterOS exact version and installed packages.
- API/REST services enabled and certificate status.
- Relevant read-only user permissions.
- Bridge, VLAN, NAT, queues and hardware-offload topology.
- DHCP server layout.
- HotSpot and/or PPPoE usage.
- RADIUS accounting availability.
- DNS resolver design.
- Expected device count and traffic volume.
- Which metrics are truly available and verified.

## 9. Official references

See [docs/REFERENCE-SOURCES.md](../../docs/REFERENCE-SOURCES.md). Most important:
- RouterOS API: TCP 8728/8729; API-SSL and certificate handling.
- REST: RouterOS v7 feature and HTTPS guidance.
- Traffic Flow: NetFlow v1/v5/v9 and IPFIX; CPU-processed traffic caveat.
- HotSpot/PPP: active session and accounting fields vary by setup.
- DHCP: lease evidence maps addresses to devices, not people.
- DNS: remote resolver exposure must be restricted to known hosts.
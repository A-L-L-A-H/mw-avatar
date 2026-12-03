# RouterOS Capability & Lab Verification Matrix

**Item:** AV-017 — verified lab matrix documented
**Applies to:** `apps/radar` (collector, `internal/mikrotik`, `internal/router`)
**Status:** Matrix and detection rules verified against code and unit tests. **Hardware lab run: NOT PERFORMED.** No RouterOS device was reachable from the build environment, so no version below may be advertised as supported (see D-022 in `docs/DECISIONS.md`).

---

## 1. Transport facts (what RADAR actually speaks)

- **REST API only** (`http`/`https`, RouterOS v7 `www`/`www-ssl` services). The binary API (`8728`/`8729`) is **not implemented** and is never reported as supported.
- RADAR performs **read-only** calls (`GET`). It does not create, modify or remove router configuration.
- Recommended router setup for a lab run: enable `www-ssl` with a valid certificate, create a dedicated user in a group whose policy is `read,api,rest-api,test` only.
- Version floor: REST exists on RouterOS v7 only. **v6 is out of scope** until a separate decision changes the transport.

## 2. Endpoint matrix

| Feature | REST path | Code | Detection |
|---|---|---|---|
| Identity / version | `/rest/system/resource` | `mikrotik/capabilities.go` `DiscoverIdentity` | direct read; error → feature unavailable |
| REST reachability | `/rest/system/identity` | `capabilities.go` `DiscoverCapabilities` (`SupportsREST`) | probe returns 2xx |
| DHCP leases (devices) | `/rest/ip/dhcp-server/lease` | `client.go` `FetchDHCPLeases` | menu probe `/rest/ip/dhcp-server` (`SupportsDHCP`) |
| DNS cache (query signals) | `/rest/ip/dns/cache` | `client.go` `FetchDNSCache` | menu probe `/rest/ip/dns` (`SupportsDNS`) |
| Hotspot active sessions | `/rest/ip/hotspot/active` | `capabilities.go` `DiscoverHotspotSessions` | menu probe `/rest/ip/hotspot` (`SupportsHotspot`) |
| PPP active sessions | `/rest/ppp/active` | `capabilities.go` `DiscoverPPPSessions` | menu probe `/rest/ppp` (`SupportsPPP`) |
| Interfaces | `/rest/interface` | `capabilities.go` `DiscoverInterfaces` | reported with other resources |
| Traffic-flow config | `/rest/ip/traffic-flow` | `capabilities.go` | read; `version` 9 / `ipfix` → NetFlow+IPFIX flags |
| Installed packages | `/rest/system/package` | `capabilities.go` | recorded as package names only |
| Advertised endpoints | `/rest` | `capabilities.go` | **only** endpoints the router itself lists |
| CPU / memory / uptime | `/rest/system/resource` | `capabilities.go` `DiscoverResources` | direct read |

Rules enforced by `capabilities_test.go`:

1. A feature is reported supported only when its probe succeeds. A 404 router claims nothing.
2. `SupportsREST` reflects an actual successful read, not a constant.
3. `RESTEndpoints` is never padded with a hard-coded "common" list.
4. Traffic-flow **configuration** detection does not imply flow **collection**; flow ingestion is not implemented, so NetFlow/IPFIX must not be advertised as collected data.

## 3. Version matrix

Record one row per router model/firmware tested. Until a row is executed and signed off it stays `NOT VERIFIED`.

| Model | RouterOS | Packages | Transport | Probe result | Collection 24 h | Notes |
|---|---|---|---|---|---|---|
| _any v7 device_ | v7.x (exact build TBD) | routeros (+hotspot/ppp as applicable) | REST over `www-ssl` | NOT VERIFIED | NOT VERIFIED | First lab target |
| v6 devices | v6.x | — | none | **Unsupported by design** | — | No REST |

## 4. Lab procedure (execute before advertising support)

Nothing in this section has been executed. These are the steps a lab run must follow and the results it must record; they are not observations.

1. Record: model, architecture, exact RouterOS version (`/system/resource`), package list, enabled services, user group policy, LAN topology.
2. Run `radar` discovery against the router; save the capability output. Confirm every `true` flag corresponds to a menu that exists on the device and every `false` flag to one that does not.
3. Confirm that an unsupported menu (e.g. hotspot not installed) yields `SupportsHotspot=false` and that no hotspot collection is attempted.
4. Collect for at least 24 hours across an hourly boundary.
5. Verify session counters: a client reconnect should produce a new session row, and a router reboot during collection should produce a reset-marked row rather than a negative or absurd total. The delta/reset logic is unit-tested in `internal/router/counters_test.go`; end-to-end behavior on a device is what this step establishes.
6. Verify DNS observations carry **zero bytes** (a cache entry is a query signal; RouterOS reports no per-entry bytes).
7. Verify report range/timezone handling against the router clock and the operator timezone (`/api/v1/report?from=&to=&tz=`).
8. Record failures, timeouts, missing data and the resulting `data_sources` health state. Missing data must appear as missing, never as zero traffic.

## 5. Known limitations (must not be hidden in marketing)

- **DNS byte counts are unavailable.** Cache entries only contribute query/category signals with zero bytes. Dashboard traffic totals exclude them by construction.
- **Traffic-flow ingestion is not implemented.** The collector can detect a traffic-flow configuration but does not consume NetFlow/IPFIX exports.
- **Binary API is not implemented.** Routers with REST disabled cannot be collected.
- **Hotspot/PPP identity mapping depends on active sessions**; a session that has ended disappears from the active list, and RADAR deliberately does not force-close session rows when a poll returns nothing (a failed fetch is indistinguishable from zero sessions).
- **Uptime parsing** supports RouterOS forms `1w2d3h4m5s`, `1w2d03:04:05`, `03:04:05`, `12:34` (`ParseUptime`, covered by `uptime_test.go`).

## 6. Evidence

| Check | Test |
|---|---|
| Honest capability flags, no fabricated endpoints | `internal/mikrotik/capabilities_test.go` |
| Unreachable router claims nothing | `internal/mikrotik/capabilities_test.go` |
| DNS cache produces zero bytes, correct category | `internal/mikrotik/client_test.go` |
| Uptime formats incl. multi-unit | `internal/mikrotik/uptime_test.go` |
| Counter wrap/reset/reboot/first sample | `internal/router/counters_test.go` |
| Missing data ≠ zero traffic | `cmd/radar/main.go` `runTrafficAggregation` (`packetCount == 0 → continue`) |

## 7. Acceptance status

- Matrix, detection rules and code-level evidence: **DONE**.
- Hardware verification: **NOT PERFORMED**. AV-017 remains open until at least one v7 device completes section 4 and its row is filled in above.

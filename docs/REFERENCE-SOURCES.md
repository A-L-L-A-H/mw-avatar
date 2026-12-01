# Technical Reference Sources

This document records the official references used for RADAR's MikroTik integration plan. Re-check the current MikroTik manual before implementing adapters or claiming device/version compatibility; commands, permissions and behavior must be verified against the exact RouterOS build used in the lab.

The legacy MikroTik Help documentation pages below state that the documentation site is frozen and point to the new manual at https://manual.mikrotik.com/docs/introduction/. Treat these pages as a reference trail, not a substitute for version-specific lab validation.

## Official MikroTik references

1. **RouterOS API** — https://help.mikrotik.com/docs/spaces/ROS/pages/47579160/API  
   Documents the RouterOS API service and default TCP ports 8728 and 8729 (secure API). API-SSL certificate behavior must be reviewed; validate server certificates and avoid insecure transport for production credentials.

2. **RouterOS REST API** — https://help.mikrotik.com/docs/spaces/ROS/pages/47579162/REST%20API  
   Describes the REST interface as a JSON wrapper around console API functionality, available starting from RouterOS v7.1beta4. It uses the RouterOS web service; HTTPS via www-ssl is the production path. The documentation explicitly warns against HTTP in production because credentials can be observed. Verify exact behavior against target v7 releases.

3. **Traffic Flow** — https://help.mikrotik.com/docs/spaces/ROS/pages/21102653/Traffic%2BFlow  
   Describes statistical flow telemetry and support for NetFlow v1/v5/v9 and IPFIX. It explicitly notes that only traffic processed by the router CPU is seen; hardware-offloaded traffic may not appear. This is a critical limitation for feature design and pilot acceptance.

4. **HotSpot / captive portal** — https://help.mikrotik.com/docs/spaces/ROS/pages/56459266/HotSpot%2B-%2BCaptive%2Bportal  
   Documents local or RADIUS authentication/accounting and active HotSpot sessions including username, address, MAC address, login method and uptime. Access is read-only for observation; avoid disconnect/logoff actions.

5. **PPP AAA** — https://help.mikrotik.com/docs/spaces/ROS/pages/132350049/PPP%2BAAA  
   Documents PPP local/remote AAA and RADIUS accounting, plus active connected users. Availability and fields must be verified for the target RouterOS version and service.

6. **DHCP** — https://help.mikrotik.com/docs/spaces/ROS/pages/24805500/DHCP  
   Documents DHCP leases and address assignment to clients, including MAC-associated lease details. A DHCP lease is device/network evidence, not proof of a human identity.

7. **DNS** — https://help.mikrotik.com/docs/spaces/ROS/pages/37748767/DNS  
   Explains RouterOS DNS caching and remote requests. If a router is configured to accept remote DNS queries, access to TCP/UDP port 53 must be restricted to known hosts. RADAR must not silently enable DNS remote requests or change client DNS settings.

## Product implications

- Router API/REST is used for inventory, device/session snapshots and supported counters; exact per-client byte counters vary by service and must be proved in lab.
- HotSpot active and PPP active information can strengthen network identity mapping, but it is time-bound and does not prove the person operating a device.
- DHCP supports endpoint mapping but not user attribution.
- Traffic Flow is a later source and has hardware-offload limitations.
- DNS metadata is optional and may be absent or incomplete.
- Flow destination IP to domain mapping is heuristic and may be ambiguous due to CDNs, shared hosting, NAT and changing addresses.
- Service categories are metadata-derived indicators, not page-content inspection or evidence of personal intent.

## Validation checklist before implementation

- [ ] Identify target MikroTik model/architecture.
- [ ] Record exact RouterOS version and packages.
- [ ] Verify API or REST service availability and certificate setup.
- [ ] Determine safe read-only permission policy for required resources.
- [ ] Determine if HotSpot, PPPoE, RADIUS, DHCP and DNS are actually configured.
- [ ] Determine hardware offload/bridge/VLAN path and what telemetry sees.
- [ ] Capture sanitized examples from the test router.
- [ ] Record unsupported fields and failure behavior.
- [ ] Update compatibility matrix before making public support claims.
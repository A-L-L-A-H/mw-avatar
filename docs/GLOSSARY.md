# AVATAR / RADAR — Glossary

| Term | Meaning in this project |
|---|---|
| AVATAR | Parent brand: Independent Systems Workshop. |
| Product | A repeatable tool or application built/owned by AVATAR. |
| Service | Client-specific implementation or operational work. |
| Workshop | Research, experiments, prototypes, field notes and open-source utilities. |
| RADAR | AVATAR's first product: Network Activity & Usage Analytics. |
| Application user | Person authorized to sign in to RADAR. |
| Network identity | Account/user identifier observed from HotSpot, PPPoE, RADIUS or another supported network source. |
| Device | Network endpoint represented by available MAC/IP/hostname and observation history. |
| Session | Time-bounded network connection or accounting session. |
| Attribution | Evidence-backed correlation of an identity/device/address during a time window. It is not proof of a human's intent. |
| DHCP lease | Assignment of a network address to a client identifier/MAC and related lease data. |
| HotSpot | RouterOS captive portal/authentication feature for network clients. |
| PPP/PPPoE | Point-to-point authentication/session mechanism; PPPoE is one service type. |
| RADIUS | Authentication, authorization and accounting protocol/service. |
| NAS | Network Access Server; the router/access device participating in AAA. |
| API-SSL | RouterOS API over a secure transport. |
| REST API | RouterOS resource/command interface exposed over HTTP(S); verify RouterOS version and HTTPS configuration. |
| Traffic Flow | RouterOS export of flow statistics using supported NetFlow/IPFIX formats. |
| NetFlow/IPFIX | Flow telemetry formats describing network conversations, not their encrypted content. |
| Syslog | Standard message transport/format used for event logging. |
| DNS metadata | Evidence about hostname resolution requests; not proof a page was opened. |
| Flow | A set of packets summarized by endpoint/protocol/counters over a time interval. |
| Hardware offload | Processing performed by networking hardware rather than the router CPU; may not be visible to CPU-based telemetry sources. |
| Collector | Component that retrieves or receives telemetry from a router or external source. |
| Freshness | How recently a source successfully reported. |
| Stale | Data older than its configured expected observation threshold. |
| Partial coverage | Only some of the relevant traffic/devices are observable. |
| Inferred | Derived using a heuristic or correlation, not directly measured. |
| Offline-first | Core application and stored history work locally without cloud dependency; new data still needs a connection to the source. |
| Self-hosted | Deployed and operated on infrastructure controlled by the customer. |
| Edge Collector | Future local network component that buffers telemetry and securely forwards it to an owned server. |
| Modular monolith | One deployable application internally separated into testable modules, avoiding premature microservices.
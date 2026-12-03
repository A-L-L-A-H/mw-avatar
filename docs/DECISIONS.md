# AVATAR / RADAR — Decision Register

This file records decisions that should not be casually reopened during implementation. A decision can change only when new evidence is recorded with rationale and migration impact.

| ID | Decision | Status | Rationale |
|---|---|---|---|
| D-001 | AVATAR is the parent brand: Independent Systems Workshop. | Locked | Broad enough for products, services and experiments. |
| D-002 | Parent areas are Products, Services and Workshop. | Locked | Avoids mixing repeatable owned products with client work and research. |
| D-003 | Service families are CONNECT, HOST, BUILD and RUN. | Locked | Clear categories without limiting future capability. |
| D-004 | RADAR is the first AVATAR product, not the parent brand. | Locked | Allows unrelated future products. |
| D-005 | RADAR is Network Activity & Usage Analytics, initially MikroTik-first. | Locked | Narrow practical first market/integration while preserving broader architecture. |
| D-006 | RADAR is a Go modular monolith for MVP. | Locked | Simplest operational shape for all-in-one local install. No premature microservices. |
| D-007 | One core application supports local browser, desktop shell and self-hosted server modes. | Locked | Avoid separate codebases and divergent behavior. |
| D-008 | Wails is the preferred desktop shell, but core use cases must remain independent of the shell. | Preferred | Enables desktop window while keeping a local browser option and server deployment. Validate target OS/runtime before choosing exact Wails major version. |
| D-009 | SQLite is the initial local database. | Locked for local MVP | Minimal dependencies and portable local data. Evaluate PostgreSQL only with measured concurrency/scale needs. |
| D-010 | First-run bootstrap creates exactly one initial Super Admin atomically. | Locked | No default credentials and no repeatable public setup endpoint. |
| D-011 | RouterOS integration is read-only in initial MVP. | Locked | Analytics does not need to change network config; reduce operational risk. |
| D-012 | Dedicated least-privilege RouterOS account is required/recommended. | Locked | Do not use router's main administrator account for routine collection. Verify exact policy against supported commands during lab testing. |
| D-013 | Local mode binds to loopback by default. | Locked | Avoid accidental LAN exposure. Network sharing must be an explicit secured configuration. |
| D-014 | Remote VPS-to-private-router access uses WireGuard/site-to-site path or future outbound Edge Collector. | Locked | Do not expose router management API ports publicly by default. |
| D-015 | Category analytics use available metadata and maintain provenance/uncertainty. | Locked | Flow data and DNS are indicators, not proof of intent or content viewed. |
| D-016 | Sensitive category observations are aggregate-by-network by default, not presented as an individual user's behavior profile. | Locked | Reduce privacy harm and avoid over-attribution. |
| D-017 | No packet payload capture, private-message inspection or HTTPS interception. | Locked | Outside product purpose and privacy boundary. |
| D-018 | Traffic Flow is a later telemetry source after API polling and identity are reliable. | Locked for sequencing | Flow ingestion requires exporter setup, template handling, time-series and scale testing. |
| D-019 | DNS metadata is opt-in and must not silently change router/client DNS settings. | Locked | DNS visibility can be partial and configuration changes affect client traffic. |
| D-020 | Marketing site and RADAR app are separate deployables sharing brand tokens/assets. | Locked | Independent release and security lifecycles. |
| D-021 | Do not invent customers, metrics, testimonials, certifications, service guarantees or product capabilities. | Locked | Credibility depends on verifiable claims. |
| D-022 | Exact OS packaging, first pilot router model/RouterOS version and collector intervals are validated in lab before being advertised. | Open validation | Hardware, version, topology and workload materially affect support. |
| D-023 | Administrator-created Member accounts and a gated My Usage view are part of local MVP; sensitive categories remain network-aggregate only. | Locked | Satisfies registered-user access without exposing global network or sensitive personal-category data. |
| D-024 | Visual identity uses the Sang Saka Merah / Perak Kapur palette (Merah `#CE1126` light / `#E51932` dark, Perak `#E6E2D8` / `#ECE8DF`, ink/paper/surface as in `packages/ui/tokens.json`) with the 22° Split-A shear and a ~10% accent budget; signature voice is "A LITTLE ROGUE. A LOT OF ENGINEERING." | Locked | Approved direction. Replaces the earlier Asphalt/Paper/Acid palette and "A LITTLE CHAOS" signature, which no longer match the implemented token source. Tokens are generated from `packages/ui/tokens.json`; CSS must not be hand-edited. |

## Change process

For any proposed reversal:
1. State the new evidence or requirement.
2. Describe affected docs, schema, compatibility and deployment.
3. Record migration and rollback impact.
4. Update this register before implementation changes.
5. Reflect the change in PRD, architecture, roadmap and issue acceptance criteria.

## Coding gate

D-001 through D-024 are the current product/architecture baseline. D-022 must be validated during the first technical discovery/lab step, not guessed in marketing copy.
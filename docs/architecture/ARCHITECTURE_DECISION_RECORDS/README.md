# AVATAR — ARCHITECTURE DECISION RECORDS (ADR)

This directory captures durable architectural decisions governing AVATAR's cloud platform, database engineering, public MoE gateway (`CALO`), and local-first edge daemons (`RADAR`, `E-ISP`).

| ADR | Title | Status | Scope |
| :---: | :--- | :---: | :--- |
| **[ADR-001](./ADR-001-hybrid-modular-monolith-plus-local-go-daemons.md)** | Hybrid Modular Monolith (`apps/web`) + Independent Local Go Edge Daemons (`RADAR`, `E-ISP`) | Accepted | Topology |
| **[ADR-002](./ADR-002-firestore-client-sdk-plus-hardened-rules-vs-admin-sdk.md)** | Firestore Client SDK + Eight-Pillar Rules + Server Webhook Proxy (Zero Mandatory Admin SDK IAM) | Accepted | Database & Auth |
| **[ADR-003](./ADR-003-session-isolated-client-sandboxes-for-public-workbenches.md)** | Session-Isolated Browser Sandboxes for Public `RADAR` & `E-ISP` Workbenches (`PROP-02`) | Accepted | Web State Isolation |
| **[ADR-004](./ADR-004-calo-hosted-public-moe-gateway-no-local-binary.md)** | `CALO` Strictly Hosted Public MoE AI Gateway — Retire Local Binary & Hardened Quota/Streaming (`PROP-03`) | Accepted | Gateway & Policy |
| **[ADR-005](./ADR-005-offline-first-atomic-json-persistence-for-edge-daemons.md)** | Offline-First Atomic JSON Persistence (`0600` + `.bak`) for Local `RADAR` & `E-ISP` Daemons | Accepted | Edge Storage |
| **[ADR-006](./ADR-006-single-source-of-truth-db-package-consolidation.md)** | Consolidate Operations Domain & Repositories Exclusively Into `@avatar/db` (`F-12`) | Accepted | Maintainability |

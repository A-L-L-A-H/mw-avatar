# ADR-001: Hybrid Modular Monolith (`apps/web`) + Independent Local Go Edge Daemons (`RADAR`, `E-ISP`)

- **Status**: Accepted
- **Date**: 2026-12-01
- **Drivers**: Lean workshop team capacity, Indonesian RT/RW Net CGNAT reality, strict local privacy covenant, low cloud hosting cost.

## Context
AVATAR serves two fundamentally different runtime environments:
1. **Cloud Public & Operations Surface**: Marketing site, unified `/about` handbook & PNG kit, `/contact` intake, `/admin` dashboard, and the hosted public `CALO` MoE AI gateway.
2. **Private Operator LAN Products (`RADAR` & `E-ISP`)**: Network log collectors and RT/RW Net billing ledgers operating directly alongside MikroTik routers behind ISP CGNAT with strict privacy expectations.

## Options Considered
1. **Cloud Microservices + Cloud RADIUS SaaS**: Split web, inquiry, project, CALO, RADAR, and E-ISP into 6+ cloud services behind an API gateway + VPN/CHR tunnels into operator routers.
2. **Pure Single Monolith**: Force everything (including router collection) into Node.js cloud servers.
3. **Hybrid Modular Monolith + Independent Static Go Edge Daemons (Chosen)**: Keep all cloud capabilities in one modular Next.js App Router monolith (`apps/web` + shared `@avatar/ui`, `@avatar/db`) while shipping `RADAR` and `E-ISP` as zero-dependency static Go binaries on the operator's LAN.

## Decision
Adopt **Option 3 (Hybrid Modular Monolith + Local Go Edge Daemons)**.

## Rationale
- **Eliminates Cloud-to-Router CGNAT Failures**: Indonesian community ISPs rarely have dedicated public IPs; running `RADAR` and `E-ISP` inside the LAN makes them 100% CGNAT-immune and `Rp 0 / bulan` in cloud VPS cost.
- **Matches Lean Team Capacity**: One cloud deployment (`apps/web`) avoids distributed tracing, service meshes, inter-service auth, and cross-service schema orchestration.
- **Hard Privacy Boundary**: LAN traffic metadata and subscriber phone numbers physically never leave the operator's hardware.

## Trade-Offs & Consequences
- **Trade-Off**: Requires maintaining deterministic TypeScript parity engines (`radar-engine.ts`, `eisp-engine.ts`) for interactive browser sandboxes alongside the canonical Go engines.
- **Positive**: Failure in cloud hosting never disrupts an operator's live ISP billing or local MikroTik monitoring; cloud deployments remain fast and cheap.

## Revisit Conditions
- Revisit cloud modular monolith split ONLY if `CALO` traffic exceeds `50,000+` daily completions and requires independent autoscaling/edge worker isolation from marketing pages.

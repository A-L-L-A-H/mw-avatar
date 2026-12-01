# ADR-003: Session-Isolated Client Sandboxes for Public `RADAR` & `E-ISP` Workbenches

- **Status**: Accepted
- **Date**: 2026-12-01
- **Drivers**: Verified cross-visitor state collision bug (`globalThis`), zero-privacy-leak promise, serverless compute cost reduction.

## Context
Currently, `apps/web/app/api/radar/route.ts` and `apps/web/app/api/eisp/route.ts` fall back to process-wide singletons (`globalThis.__avatarRadarState`, `globalThis.__avatarEispState`) whenever local Go daemon env vars (`RADAR_API_URL`, `EISP_API_URL`) are unset. On the public website, two concurrent visitors mutate each other's presets, pasted MikroTik logs, and QRIS settlements in real time.

## Options Considered
1. **Per-Session Server Storage (Redis/Firestore per Demo Visitor)**: Adds paid storage, TTL cleanup jobs, and transmits pasted user MikroTik logs to cloud servers (contradicting RADAR's privacy promise).
2. **Sticky Server Memory Map by Cookie**: Breaks under serverless multi-instance scaling and leaks RAM under traffic bursts.
3. **Client-Side Session-Isolated Sandboxes + Conditional Live Daemon Proxy (Chosen)**: Execute existing unit-tested pure TypeScript engines (`radar-engine.ts`, `eisp-engine.ts`) directly inside each visitor's browser session (`React state` / `sessionStorage`) when no live Go daemon is connected; reserve `/api/radar` and `/api/eisp` strictly for authenticated proxying to local Go daemons.

## Decision
Adopt **Option 3 (`PROP-02`)**.

## Rationale
- **Zero Cross-Visitor Leakage**: Concurrent visitors never see or overwrite each other's test data.
- **Stronger Privacy Guarantee**: Pasted MikroTik logs in public demo mode generate **zero outbound network requests**—logs never leave the visitor's browser.
- **Zero Marginal Server Cost**: Scales infinitely with visitor traffic at `$0` compute cost and `< 50ms` UI response time.

## Trade-Offs & Consequences
- **Trade-Off**: Demo state does not survive across different browsers/devices (intentional for ephemeral sandboxes; optional JSON export/import covers sharing).
- **Consequence**: UI must clearly display `MODE: LOCAL SANDBOX` vs `MODE: LIVE GO DAEMON` so evaluators always know which runtime they are interacting with.

## Revisit Conditions
- None anticipated for public demos; only revisit if AVATAR ever introduces hosted paid team sandboxes.

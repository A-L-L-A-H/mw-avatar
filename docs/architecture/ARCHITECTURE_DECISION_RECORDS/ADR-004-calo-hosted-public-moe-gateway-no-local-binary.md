# ADR-004: `CALO` Strictly Hosted Public MoE AI Gateway (Retire Local Binary & Harden Quota/Streaming)

- **Status**: Accepted
- **Date**: 2026-12-01
- **Drivers**: Product policy consolidation, critical `reset-key` quota exploit (`api/calo/route.ts:113`), OpenAI SDK streaming ergonomics (`PROP-03`), zero external AI vendor disclosure covenant.

## Context
AVATAR's product policy establishes that **CALO is strictly a hosted public Mixture-of-Experts (MoE) AI service**—not a downloadable local binary—and never discloses underlying external AI vendors/models. However, the repository still contains a legacy `apps/calo` Go directory, `CALO_API_URL` local proxy code, a public unauthenticated `reset-key` endpoint, shared `promptPreview` trace leakage, and no SSE `stream: true` support.

## Options Considered
1. **Maintain Dual Local Go Binary (`apps/calo`) + Cloud Next.js Gateway**: Violates product policy, doubles maintenance cost, and confuses users.
2. **Keep Current Non-Streaming JSON-Only Cloud Route**: Fails drop-in OpenAI SDK streaming expectations and leaves `reset-key` / retry-storm vulnerabilities open.
3. **Single Hosted Cloud MoE Gateway in `apps/web/app/api/calo/*` with Hardened Quotas, SSE Streaming & 45s Circuit Breaker (Chosen)**: Deprecate/archive `apps/calo`, remove `reset-key`, IP-cap `mint-key` (`3/hr/IP`), drop `promptPreview` from public traces, support OpenAI SSE `stream: true`, enforce RPM+TPM+Daily quotas, and add a 45-second upstream lane cooldown circuit breaker + strict zero-vendor sanitizer.

## Decision
Adopt **Option 3 (`PROP-03a` P0 + `PROP-03b` P1)**.

## Rationale
- **Closes Active Spend Exploit Immediately**: Deleting `reset-key` and IP-capping `mint-key` protects hosted inference budgets.
- **Real OpenAI SDK Compatibility**: Supporting `stream: true` with `text/event-stream` (`data: [DONE]`) makes CALO genuinely usable in indie developer scripts and editor tools.
- **Brand & Abstraction Discipline**: Zero external vendor names ever surface in JSON, SSE chunks, headers, or `502` errors; users interact cleanly with AVATAR's 6 MoE specialist aliases.

## Trade-Offs & Consequences
- **Trade-Off**: In-memory quota counters (`globalThis`) remain approximate across multiple serverless instances until a lightweight KV store (`CALO_KV_URL`) is attached at scale.
- **Consequence**: `apps/calo/` will be formally marked deprecated/archived and removed from `package.json` distribution scripts in the implementation phase.

## Revisit Conditions
- Attach persistent serverless KV (`CALO_KV_URL`) once daily active guest keys exceed `500/day` or multi-instance quota skew is observed in production telemetry.

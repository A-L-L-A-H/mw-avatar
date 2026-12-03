# AVATAR Web — Product Publishing Matrix

**Audited commit:** `09496ba4d6232e404281719dbe1c9a01c8c71062`  
**Question:** Can RADAR, E-ISP, or CALO be presented publicly as available/released products?

## Verdict

No. Evidence supports describing all three as **interactive previews, prototypes, or local demos**, not production releases. RADAR is closest to a defensible product story but still lacks the pilot/deployment gates required by repository docs. E-ISP has material safety and truthfulness defects. CALO works as a preview but has external-service and policy dependencies.

## Matrix

| Product | Engineering status | Public launch status | Public wording that is defensible | Blockers |
|---|---|---|---|---|
| RADAR | PARTIAL | NOT READY | “RADAR — Network Activity & Usage Analytics. Interactive preview / local prototype. MikroTik-first, offline-first.” | No verified pilot router model/RouterOS version; docs require SQLite/desktop packaging but implementation uses JSON; VPS installer/rollback/HTTPS gates absent; public workbench can show seeded/mirror data but is labelled “LIVE WORKBENCH.” |
| E-ISP | PARTIAL / BROKEN | DO NOT MARKET AS BILLING | “E-ISP — portable billing concept / simulator preview riding on RADAR data.” Not a billing product. | Caller-supplied `PAID` can settle invoices; `EXECUTED` is a local flag with no router acknowledgement; daemon auth optional; QRIS simulator-only; web bridge silently falls back to simulator; no real router execution. |
| CALO | PARTIAL / CONDITIONAL | PREVIEW ONLY | “CALO — public MoE AI gateway preview with transparent simulated/live modes.” | Live mode depends on `GEMINI_API_KEY`; Go daemon is standalone and not the web implementation; preview mode is deterministic simulation; no public terms/abuse policy/SLA evidence; avoid “five live models” claim. |

## Evidence

### RADAR

- Go CLI/daemon exists: `apps/radar/cmd/radar/main.go:65-126`.
- HTTP API exists: `apps/radar/internal/server/http.go:49-70`, `:303-331`.
- Local default loopback: `apps/radar/cmd/radar/main.go:67-74`.
- JSON persistence, not SQLite: `apps/radar/internal/store/memory.go:24-26`, `:53-76`.
- Web bridge and local mirror: `apps/web/app/api/radar/route.ts:99-117`, `:132-188`.
- Duplicate TypeScript engine exists alongside Go engine: `apps/web/lib/radar-engine.ts` vs `apps/radar/internal/engine/analytics.go`.
- Required validation gate missing: `docs/READY-TO-CODE.md:65-77`.
- Required desktop/VPS gates missing: `product/radar/INSTALL-OPERATIONS.md:9-12`, `:63-91`.
- Product boundary requires no fake live telemetry: `PRODUCT-BOUNDARIES.md`.

### E-ISP

- Go ledger/API exists: `apps/e-isp/internal/eisp/ledger.go`, `apps/e-isp/internal/server/http.go`.
- Web bridge/session simulator exists: `apps/web/app/api/eisp/route.ts`, `apps/web/lib/eisp-daemon-bridge.ts`.
- Caller-supplied outcome can settle as `PAID`: `apps/e-isp/internal/eisp/ledger.go:599-637`.
- Local `EXECUTED` flag does not prove router execution: `apps/e-isp/internal/eisp/ledger.go:909-934`, `:983-992`.
- Mutating daemon endpoints are unauthenticated unless token configured: `apps/e-isp/internal/server/http.go:54-70`.
- QRIS is simulator-only: `docs/implementation/INTEGRATION_STATUS.md:13`.
- Existing untracked audit reports prototype/BROKEN state; it was not modified during this audit.
- Current UI status bug: E-ISP workbench labels active daemon as `LIVE GO DAEMON · 127.0.0.1:8787` (`apps/web/components/eisp-workbench.tsx:572-578`), while E-ISP daemon port is `8788`.

### CALO

- Web API routes exist: `apps/web/app/api/calo/route.ts`, `apps/web/app/api/calo/v1/chat/completions/route.ts`, `apps/web/app/api/calo/v1/models/route.ts`.
- TypeScript engine/server handles mode and guest keys: `apps/web/lib/calo-engine.ts`, `apps/web/lib/calo-server.ts`.
- Go daemon exists separately: `apps/calo/internal/server/http.go`, `apps/calo/internal/router/router.go`, `apps/calo/cmd/calo/main.go`.
- No `CALO_API_URL` bridge from web to Go daemon was found.
- Live mode requires `GEMINI_API_KEY`: `apps/web/lib/calo-server.ts:45-59`, `:83-88`.
- UI labels preview/live: `apps/web/components/calo-playground.tsx:427-442`.

## Website/product boundary

`docs/WEBSITE-SPEC.md:16` is explicit:

> It is a public brand and lead-generation surface, not the RADAR application. Do not add login, monitoring data, billing, product onboarding or a fake live dashboard to the marketing site.

Current implementation violates this by embedding:

- `RadarWorkbench` at `apps/web/app/[locale]/[...slug]/page.tsx:186`.
- `EispWorkbench` at `:257`.
- `CaloPlayground` at `:310`.

Locked decision D-020 says marketing site and RADAR app are separate deployables sharing brand tokens/assets (`docs/DECISIONS.md:26`). The same principle should apply to E-ISP and CALO.

## Required owner decisions

1. Is each product public, preview-only, internal, or not-yet-named?
2. Which URL, if any, is the real product app deployable?
3. What exact public status label is permitted on the marketing site?
4. Which compatibility, pricing, availability, and capability claims are approved?
5. Are public workbenches acceptable at all, or must they move to separate app origins?
6. For E-ISP, are QRIS/settlement/execution claims frozen until safety gates pass?
7. For CALO, are public terms, abuse controls, and external AI provider disclosures ready?

## Release blockers

- No fabricated or premature product status in sitemap, JSON-LD, navigation, homepage, or product pages.
- No product business logic duplicated in the marketing frontend.
- No product workbench/API bridge exposed on the public marketing site until boundary decision is made.
- No unsupported OS, pricing, SLA, certification, or compatibility claim.
- Product app and marketing site must be independently deployable.

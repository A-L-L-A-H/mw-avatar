# AVATAR Web — Current State Audit

**Status:** planning evidence, no implementation performed  
**Audited branch:** `planning/avatar-web-audit-2026-12-02`  
**Audited commit:** `09496ba4d6232e404281719dbe1c9a01c8c71062`  
**Audit date:** 2026-12-02  
**Repository:** `A-L-L-A-H/mw-avatar`  
**Application:** `apps/web`

## Verdict

AVATAR already has a substantial public website implementation, but it is **not aligned** with the approved source-of-truth documents. The site is best classified as **PARTIAL / OVER-BUILT**: the brand shell, bilingual content, routing, metadata, contact intake, and visual system exist; however the public experience has expanded into product workbenches and live/playground surfaces that conflict with the website specification, and major copy/token decisions diverge from the approved blueprint.

No evidence supports calling any of RADAR, E-ISP, or CALO production-released. Public copy currently overstates or prematurely promotes at least E-ISP and CALO.

## Method and boundaries

- Repository and git state were inspected before any planning work.
- `main` was not modified. The dedicated planning branch was used for documents only.
- Pre-existing untracked `product/e-isp/` was preserved and not staged or modified.
- Read-only inspection covered docs, routes, components, tokens, assets, APIs, CI, Docker, and GitHub state.
- No pages, components, assets, backends, or GitHub issues were changed as part of this audit document itself.

## Source-of-truth hierarchy

The following documents are authoritative for the redesign plan:

1. `docs/BLUEPRINT.md` — approved parent brand, business architecture, visual DNA, IA, homepage narrative.
2. `docs/WEBSITE-SPEC.md` — public website job, route behavior, no-application boundary.
3. `brand/IDENTITY.md` — logo and token requirements.
4. `brand/VOICE-AND-WEBSITE.md` — approved copy.
5. `docs/DECISIONS.md` — locked decisions D-001–D-023.
6. `docs/OPEN-DECISIONS.md` — owner inputs still required before public launch.
7. `PRODUCT-BOUNDARIES.md` — parent/product separation and truthful product claims.
8. `roadmap/ISSUES.md` — existing ordered backlog and milestone groupings.

Implementation evidence was read from `apps/web`, `packages/ui`, `apps/radar`, `apps/e-isp`, `apps/calo`, workflows, Docker files, and Firestore rules.

## Status by area

| Area | Status | Evidence and finding |
|---|---|---|
| Public route shell | IMPLEMENTED | `apps/web/app/[locale]/page.tsx:27-265`; `apps/web/app/[locale]/[...slug]/page.tsx:17-57` serves the main content routes. |
| Root locale behavior | PARTIAL | `apps/web/app/page.tsx:1-5` hard-redirects `/` to `/en`; `apps/web/proxy.ts:5-26` negotiates locale only for unprefixed non-root paths. |
| Approved homepage narrative | PARTIAL / DIVERGENT | Approved headline is “WE BUILD THE STUFF THAT MAKES THE STUFF WORK.” (`docs/BLUEPRINT.md:6`, `docs/WEBSITE-SPEC.md:5`); implementation uses “A LITTLE ROGUE…” / “AGAK NAKAL…” (`apps/web/app/[locale]/page.tsx:15-18`, `apps/web/lib/i18n.ts`). |
| Parent brand positioning | PARTIAL | Footer/header describe workshop identity, but homepage promotes E-ISP and CALO alongside RADAR (`apps/web/app/[locale]/page.tsx:129-201`). `docs/BLUEPRINT.md:11-15` says AVATAR is broader than one product or discipline. |
| Products area | PARTIAL | `/products` shows RADAR plus newly promoted E-ISP/CALO (`apps/web/app/[locale]/[...slug]/page.tsx:80-155`). Approved IA lists `/products/radar`; `docs/WEBSITE-SPEC.md:60` says do not fabricate extra product cards. |
| Services area | IMPLEMENTED | `/services` and four detail routes exist in the catch-all dispatcher (`apps/web/app/[locale]/[...slug]/page.tsx:17`, `:323-372`). Content model roughly follows `docs/WEBSITE-SPEC.md:67-90`. |
| Workshop / About / Contact | IMPLEMENTED | Dispatcher at `apps/web/app/[locale]/[...slug]/page.tsx:48`, `:374-442`; About includes a handbook and asset pack. |
| Marketing/product boundary | BROKEN | `docs/WEBSITE-SPEC.md:16` says no login, monitoring data, billing, onboarding, or fake live dashboard on the marketing site; product pages embed `RadarWorkbench`, `EispWorkbench`, and `CaloPlayground` at `apps/web/app/[locale]/[...slug]/page.tsx:186`, `:257`, `:310`. |
| Product publishing readiness | PARTIAL / NOT READY | See `PRODUCT-PUBLISHING-MATRIX.md`. No product has evidence-backed public release status. |
| Visual system | IMPLEMENTED / DIVERGENT | Typed tokens and generated CSS exist (`packages/ui/src/tokens.ts`, `packages/ui/tokens.css`), but the canonical palette is Sang Saka Merah/Perak/Obsidian/Paper, diverging from approved Asphalt/Paper/Acid/Signal Orange/Dust (`brand/IDENTITY.md:36-46`). |
| Logo system | IMPLEMENTED | SVG assets exist in `apps/web/public/brand/`; reusable React mark/logo components exist (`apps/web/components/brand/avatar-logo.tsx`). One required filename differs: `avatar-stacked.svg` rather than `avatar-icon.svg` is present, though an `avatar-icon.svg` also exists. |
| Motion | IMPLEMENTED | Split-A shutter/preloader, route slash, headline animation (`apps/web/components/brand/avatar-motion.tsx`); reduced-motion handling exists (`apps/web/app/globals.css:8022`). Needs restrained-motion review against `docs/WEBSITE-SPEC.md:129-131`. |
| Metadata and SEO | PARTIAL | Per-route metadata, canonical/hreflang, OG/Twitter images, sitemap, robots exist (`apps/web/app/[locale]/page.tsx:12-25`, `[...slug]/page.tsx:22-41`, `layout.tsx:33-56`, `sitemap.ts`, `robots.ts`). However structured data contains unsupported price/OS/availability claims (`layout.tsx:66-105`). |
| EN/ID | PARTIAL | Typed catalog and locale routes exist (`apps/web/lib/i18n.ts`, `proxy.ts`). Locale source-of-truth is split between server header and client pathname (`layout.tsx:113-120`, `site-shell.tsx:29-41`). |
| Accessibility | PARTIAL | Skip link, mobile menu semantics, current route, labelled palette, focus ring, form roles exist (`site-shell.tsx:136-284`, `globals.css:33-37`). Duplicate focus rules with different colors (`globals.css:2703-2711`) and no focus trap/restore in palette. |
| Contact intake | IMPLEMENTED / TRUST GAP | Validation, idempotency, lookup token/hash, Firestore persistence, webhook fallback exist (`app/api/inquiries/route.ts`, `site-shell.tsx:456-547`, `lib/inquiry-webhook.ts`). Client marks inquiry “recorded” after client-side save and treats owner webhook as best-effort; delivery assurance needs owner review. |
| Admin boundary | PARTIAL | `/{locale}/admin` noindex/no follow (`apps/web/app/[locale]/admin/page.tsx:6-20`), but authorization is client-side (`components/admin/admin-shell.tsx`). Public quick palette exposes admin (`site-shell.tsx:81`). |
| CI and build | IMPLEMENTED | `.github/workflows/ci.yml` runs Bun tests/lint/build, Go tests, and Docker image build. `Dockerfile` uses multi-stage non-root standalone runtime. |
| Release/rollback docs | PARTIAL | Repository README and docs claim implementation state; `docs/implementation/*` and `docs/READY-TO-CODE.md` contain contradictory readiness claims. Release gate evidence is missing. |

## Key contradictions found

1. **Approved brand line vs implementation.** `docs/BLUEPRINT.md:6` and `brand/VOICE-AND-WEBSITE.md:13` lock “WE BUILD THE STUFF THAT MAKES THE STUFF WORK.” The live homepage uses “A LITTLE ROGUE…” / “AGAK NAKAL…”.
2. **Approved visual palette vs token palette.** `brand/IDENTITY.md:36-46` specifies Asphalt/Paper/Acid/Signal Orange/Dust. `packages/ui/tokens.ts:17-33` uses Merah/Perak/Obsidian/Paper and declares `--acid` as a legacy alias to `--merah` (`packages/ui/tokens.css:42-44`).
3. **Website is not an app vs embedded workbenches.** `docs/WEBSITE-SPEC.md:16` explicitly forbids monitoring data, billing, product onboarding, and fake dashboards on the marketing surface. Product routes embed operational workbenches and API bridges.
4. **RADAR-first vs three promoted products.** `docs/BLUEPRINT.md:47` and `docs/WEBSITE-SPEC.md:60` position RADAR as the first product. Current homepage and catalog prominently promote E-ISP and CALO.
5. **Implementation status docs conflict.** `docs/implementation/IMPLEMENTATION_STATUS.md:11-27` marks features complete/verified; `docs/READY-TO-CODE.md:5-7` says no implementation exists; untracked `product/e-isp/CURRENT-STATE-Audit.md` reports prototypes and BROKEN behavior.
6. **Locale defaults conflict.** Root redirect uses `/en` (`app/page.tsx:4`) while manifest uses `/id` (`app/manifest.ts:9`) and proxy negotiates.
7. **Contact success semantics.** UI says “Inquiry recorded” after client-side persistence, while owner notification is explicitly best-effort (`site-shell.tsx:514-530`). This must not be presented as confirmed delivery to AVATAR.

## Evidence-based product status

- **RADAR:** PARTIAL. Go daemon and CLI exist, but pilot-router evidence, required SQLite/desktop packaging, and deployment gates are absent. Product audit classification: not ready for production claims.
- **E-ISP:** PARTIAL / BROKEN. Go ledger and web bridge exist, but caller-supplied `PAID`, local `EXECUTED` flags, optional auth, simulator QRIS, and silent fallback make it unsafe to market as billing. Product audit classification: do not market as billing.
- **CALO:** PARTIAL / CONDITIONAL. Functional TypeScript gateway and playground with honest preview/live labels exist. Go daemon is standalone and not bridged. Live mode depends on `GEMINI_API_KEY`; no public SLA/abuse terms found.

See `PRODUCT-PUBLISHING-MATRIX.md` for full evidence.

## GitHub backlog state

- Milestones: none configured at audit time.
- Labels available: `accessibility`, `bug`, `documentation`, `duplicate`, `enhancement`, `good first issue`, `help wanted`, `invalid`, `question`, `wontfix`.
- Existing relevant issues: #1 META, #2–#8 umbrella issues, #9–#38 AV-001–AV-030.
- Duplicate AV-020 issues exist: #28 closed and #29 open.
- New planning must reuse #9–#38 and avoid creating duplicate AV-numbered issues.

## What is actually working

- All specified public content routes resolve under `/en` and `/id`.
- Unknown content slugs return 404.
- Metadata, canonical URLs, hreflang, OG/Twitter images, sitemap, and robots are present.
- Contact form validation, rate limiting, idempotency, and one-time lookup-token flow are implemented.
- Design tokens are generated from a single `tokens.json` source.
- Original SVG logo assets and reusable logo components exist.
- CI builds and tests web, UI, DB, and Go packages and validates the Docker image.

## What must not be claimed yet

- Released/production-ready status for any product.
- Verified RouterOS compatibility or exact OS support.
- Real QRIS settlement or execution against routers from E-ISP.
- Five live upstream AI models for CALO in preview mode.
- Customers, case studies, certifications, SLAs, prices, social accounts, or response-time guarantees.
- Delivery confirmation to the owner when only client-side inquiry persistence succeeded.

## Next decision

The first owner decision is brand governance: either restore the approved blueprint/voice/tokens or formally approve the current Merah/Perak/Rogue direction as a new source of truth. Implementation planning should not proceed until that decision is recorded.

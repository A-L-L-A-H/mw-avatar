# AVATAR — Prioritized Transformation Roadmap

**Date:** 2026-12-01  
**Governance:** Every task traces directly to concrete findings in [`AUDIT_REPORT.md`](./AUDIT_REPORT.md), [`VISUAL_DNA.md`](./VISUAL_DNA.md), [`DESIGN_SYSTEM.md`](./DESIGN_SYSTEM.md), and [`TECHNICAL_BLUEPRINT.md`](./TECHNICAL_BLUEPRINT.md). Zero duplicate tasks; clear dependency graph across `P0`–`P5`.

---

## P0 — Critical Foundation (Policy, Security, Hygiene & CI)

### `AVT-P0-01` — Sanitize & Retire Local `apps/calo` Policy Drift
- **Description:** Align the Go `apps/calo` package and root `package.json` with AVATAR's strict policy: CALO is a hosted public MoE AI service with zero external vendor disclosure and zero local app distribution.
- **Current Problem:** `apps/calo/internal/registry/registry.go:36-37`, `router.go:40,162,228-242,356-358`, and `http.go:53,80-81,148` still emit `gemini-3.1-flash-lite`, `gemini-4-hydrogen`, and `live-gemini`; `package.json:23-25` still exposes `calo:build`/`calo:serve`.
- **Proposed Solution:** Remove local `calo:*` scripts from root `package.json` and sanitize/archive `apps/calo` so no code path or documentation in the repo exposes external AI vendor names or local CALO binaries.
- **Implementation Scope:** `/package.json`, `/apps/calo/*`, `/README.md`.
- **Dependencies:** None.
- **Acceptance Criteria:** `grep -riE "live-gemini|gemini-3\.1|gemini-4" apps/calo apps/web/app/api/calo` returns 0 public-facing matches; `package.json` only builds local binaries for `radar` and `e-isp`.
- **Verification Method:** Static grep scan + `npm run test:web` + live `curl` check on `/api/calo` and `/api/calo/v1/models`.
- **Priority:** `P0` | **Complexity:** `S`
- **Definition of Done:** Zero vendor leakage across repo; tests and build pass.

### `AVT-P0-02` — Close Inquiry Intake Rate-Limit Bypass Gap
- **Description:** Prevent direct unauthenticated Firestore writes from bypassing `/api/inquiries` validation and sliding-window rate limits.
- **Current Problem:** `ContactForm` validates via `POST /api/inquiries` then writes directly to Firestore from the browser; `firestore.rules:188` permits public `create` without Firebase App Check.
- **Proposed Solution:** Either enforce Firebase App Check / Turnstile token verification or persist public inquiries server-side inside `POST /api/inquiries` (with verified Firestore rules update) while retaining `mailto:` and clipboard offline fallbacks.
- **Implementation Scope:** `apps/web/app/api/inquiries/route.ts`, `apps/web/components/site-shell.tsx`, `firestore.rules`, `docs/security_spec.md`.
- **Dependencies:** Decision `DEC-01` in `PRODUCTION_READINESS.md`.
- **Acceptance Criteria:** Automated spam attempts exceeding 6 req / 10 min return `429` + `Retry-After` and cannot persist unthrottled records.
- **Verification Method:** Unit test + live HTTP burst test + `npm run rules:lint`.
- **Priority:** `P0` | **Complexity:** `M`
- **Definition of Done:** Single enforced intake gate verified end-to-end; rules pass lint.

### `AVT-P0-03` — Environment Documentation, Test Runner Fix & Workspace Cleanup
- **Description:** Add `.env.example`, include `about-handbook.test.ts` in `test:web`, prune dead template dependencies/files, fix brittle relative `@avatar/db` import, and clean `.playwright-cli/` artifacts.
- **Current Problem:** Missing `.env.example`; `package.json:16` omits `about-handbook.test.ts`; unused `@base-ui/react`, `class-variance-authority`, `shadcn`, `components.json`, empty `components/ui/`; relative `../../../../packages/db/...` in `apps/web/lib/domain/operations.ts:1`; 30+ `.playwright-cli/` files in repo root.
- **Proposed Solution:** Author `.env.example`, add `about-handbook.test.ts` to `test:web`, remove unused deps & `components.json`, switch `operations.ts` to `@avatar/db`, add `.playwright-cli/` to `.gitignore`.
- **Implementation Scope:** `.env.example`, `.gitignore`, `package.json`, `apps/web/package.json`, `apps/web/components.json`, `apps/web/lib/domain/operations.ts`.
- **Dependencies:** None.
- **Acceptance Criteria:** All 6 web test suites run via `npm run test:web`; zero unused template packages remain; `npm run build` & `npm run lint` pass cleanly.
- **Verification Method:** `npm run test:web && npm run test:db && npm run lint && npm run build`.
- **Priority:** `P0` | **Complexity:** `S`
- **Definition of Done:** Clean git workspace, complete `.env.example`, 100% test suite coverage in scripts.

### `AVT-P0-04` — Automated CI/CD Quality Gate (`.github/workflows/ci.yml`)
- **Description:** Establish automated CI validating Web TypeScript, Next.js build, Firestore rules lint, DB/Web unit tests, and Go tests (`apps/radar`, `apps/e-isp`).
- **Current Problem:** Zero CI workflow exists in `.github/`.
- **Proposed Solution:** Create `.github/workflows/ci.yml` with parallel jobs for Node (`lint`, `rules:lint`, `test:db`, `test:web`, `build`) and Go (`apps/radar` & `apps/e-isp` `go test -race ./...`).
- **Implementation Scope:** `.github/workflows/ci.yml`.
- **Dependencies:** `AVT-P0-03`.
- **Acceptance Criteria:** Workflow validates syntax and mirrors exact local commands with zero undocumented env assumptions.
- **Verification Method:** Run all workflow steps locally and verify 0 failures.
- **Priority:** `P0` | **Complexity:** `S`
- **Definition of Done:** Reproducible CI pipeline committed and verified.

---

## P1 — Brand & Design System Foundation

### `AVT-P1-01` — Automated W3C DTCG Token Compiler (`tokens.json` → `tokens.css` & `tokens.ts`)
- **Description:** Promote `packages/ui/tokens.json` (W3C DTCG `2025.10`) to single source of truth including color, typography, spacing, breakpoint, and motion tokens, and retire legacy `--acid`/`--orange`/`.orange-dot`/`.button-acid`.
- **Current Problem:** `tokens.json` and `tokens.css` are manually duplicated; spacing/type tokens are missing; legacy orange/acid aliases persist; `avatar-logo.tsx:14` uses `#D8D3C8` instead of `#E6E2D8`.
- **Proposed Solution:** Build `scripts/build-tokens.mjs` + `npm run tokens:build` / `tokens:check`; unify `avatar-logo.tsx` and `split-a-graphics.tsx` to canonical tokens; rename `.orange-dot` → `.merah-dot` and `.button-acid` → `.button-merah`.
- **Implementation Scope:** `packages/ui/tokens.json`, `packages/ui/tokens.css`, `packages/ui/src/tokens.ts`, `scripts/build-tokens.mjs`, `apps/web/components/brand/*`.
- **Dependencies:** `AVT-P0-03`.
- **Acceptance Criteria:** Zero `#D8D3C8` drift, zero `--acid`/`--orange` references, `tokens:check` passes.
- **Verification Method:** `npm run tokens:check`, grep verification, Playwright visual diff light & dark.
- **Priority:** `P1` | **Complexity:** `M`
- **Definition of Done:** Single-source token pipeline operational across CSS, TS, and SVG components.

### `AVT-P1-02` — Modularize 6,993-Line `globals.css` & Eliminate 362 Hardcoded Hexes
- **Description:** Split `apps/web/app/globals.css` into 7 maintainable CSS layers under `apps/web/app/styles/` and replace hardcoded hex literals with semantic tokens.
- **Current Problem:** 6,993-line single file with 362 raw hexes impedes maintenance and creates dark-mode contrast drift.
- **Proposed Solution:** Extract `base.css`, `chrome.css`, `editorial.css`, `workbenches.css`, `handbook.css`, and `admin.css`; import them in `globals.css`; audit and tokenize raw color hexes.
- **Implementation Scope:** `apps/web/app/globals.css`, `apps/web/app/styles/*.css`.
- **Dependencies:** `AVT-P1-01`.
- **Acceptance Criteria:** `globals.css` acts as clean manifest (<100 lines); raw hex count across `app/styles/*` reduced to `<10` (strictly documented exceptions); zero visual regressions.
- **Verification Method:** `npm run build` + Playwright full-route light/dark screenshot comparison (`1440×900` & `390×844`).
- **Priority:** `P1` | **Complexity:** `L`
- **Definition of Done:** Modular, tokenized CSS architecture verified across all routes and themes.

### `AVT-P1-03` — Adopt & Expand `@avatar/ui` Primitives Across `apps/web`
- **Description:** Build out the documented `@avatar/ui` primitive library (`AvatarSectionKicker`, `AvatarButton`, `AvatarStatusLabel`, `AvatarMetricCell`, `AvatarInstrumentBay`, `AvatarSpecimenPlate`, `AvatarEmptyState`) and wire them into `apps/web`.
- **Current Problem:** `packages/ui/src/primitives.tsx` has 0 imports in `apps/web`; kickers and empty states are duplicated with punctuation drift (`/` vs `·` in `[...slug]/page.tsx:62-63,171`).
- **Proposed Solution:** Expand `packages/ui/src/primitives.tsx`, replace local ad-hoc markup in `apps/web`, and standardize all editorial delimiters to `·`.
- **Implementation Scope:** `packages/ui/src/*`, `apps/web/app/[locale]/*`, `apps/web/components/*`.
- **Dependencies:** `AVT-P1-01`, `AVT-P1-02`.
- **Acceptance Criteria:** Every section kicker, status badge, KPI cell, and empty state renders through `@avatar/ui`; zero `/` kicker drift remains.
- **Verification Method:** `tsc --noEmit`, grep import check, Playwright DOM audit.
- **Priority:** `P1` | **Complexity:** `M`
- **Definition of Done:** `@avatar/ui` actively powers all editorial and operational views.

### `AVT-P1-04` — Portable Brand PNG Generator with Real Web Font Parity
- **Description:** Fix `scripts/build-brand-pack.mjs` so exported PNG lockups, app icons, and OG cards use actual `Barlow Condensed` + `IBM Plex` fonts and work on any OS without Next.js private internals.
- **Current Problem:** Lines 7 and 15–19 hardcode `next/dist/compiled/@vercel/og/index.node.js` and Debian `/usr/share/fonts/truetype/liberation/*`.
- **Proposed Solution:** Vendor open-licensed `Barlow Condensed` + `IBM Plex` `.ttf` files in `scripts/fonts/`, read colors from `packages/ui/src/tokens.ts`, regenerate all 19 PNGs, and verify crisp alignment.
- **Implementation Scope:** `scripts/build-brand-pack.mjs`, `scripts/fonts/*`, `apps/web/public/brand/pack/*.png`.
- **Dependencies:** `AVT-P1-01`.
- **Acceptance Criteria:** `node scripts/build-brand-pack.mjs` succeeds cleanly without OS `/usr/share/fonts` references; all 19 PNGs render with authentic brand typography.
- **Verification Method:** Execute script + inspect generated PNGs on `/id/about#asset-pack`.
- **Priority:** `P1` | **Complexity:** `M`
- **Definition of Done:** Reproducible, cross-platform PNG asset pipeline with 1:1 font parity.

---

## P2 — Core Experience & Editorial Craft

### `AVT-P2-01` — Decompose `site-shell.tsx` & Refine Cold-Load Shutter Motion
- **Description:** Split 718-line `site-shell.tsx` into `components/shell/*` modules and prevent first-visit shutter hydration flash while adding View Transition hints between `/products` and product detail routes.
- **Current Problem:** Header, mobile drawer, `/` palette, theme toggle, footer, and contact form are all bundled in one 718-line client file.
- **Proposed Solution:** Extract `SiteHeader`, `WorkshopIndexPalette`, `ThemeToggle`, `SiteFooter`, and `ContactForm`; keep Server Component boundaries tight; refine `AvatarStageMotion` so initial paint never flashes before shutter mounts.
- **Implementation Scope:** `apps/web/components/site-shell.tsx` → `apps/web/components/shell/*`, `apps/web/components/brand/avatar-motion.tsx`.
- **Dependencies:** `AVT-P1-02`, `AVT-P1-03`.
- **Acceptance Criteria:** Zero file in `components/shell/` exceeds 250 lines; `/` palette keyboard flow (`↑`/`↓`/`Enter`/`Esc`) and Contact form work identically; zero hydration warnings.
- **Verification Method:** Playwright interaction test on `/` palette + mobile drawer + theme toggle.
- **Priority:** `P2` | **Complexity:** `M`
- **Definition of Done:** Clean modular shell with smooth zero-flash motion.

### `AVT-P2-02` — Elevate `/services/*` & `/workshop` with Tactile Specimen Plates
- **Description:** Bring `/services`, `/services/{connect,host,build,run}`, and `/workshop` up to the visual craft standard of Home, Products, and About.
- **Current Problem:** Audit (`VISUAL_DNA.md`) flagged service subpages and `/workshop` as text-heavy compared to Home/Products/About.
- **Proposed Solution:** Introduce `AvatarSpecimenPlate` technical schematic cards (network topology, self-hosted rack, automation pipeline, 24/7 backup rhythm) and structured "What We Deliver / What We Refuse" ledger grids.
- **Implementation Scope:** `apps/web/app/[locale]/[...slug]/page.tsx`, `apps/web/components/brand/service-schematics.tsx`, `apps/web/lib/i18n.ts`.
- **Dependencies:** `AVT-P1-03`.
- **Acceptance Criteria:** Every service subpage and `/workshop` features bespoke 22° schematic framing, bilingual parity, and zero horizontal overflow on mobile.
- **Verification Method:** Playwright visual inspection of `/id/services/connect`, `/en/services/build`, `/id/workshop`.
- **Priority:** `P2` | **Complexity:** `M`
- **Definition of Done:** Visual DNA consistency reaches 100% across every public route.

---

## P3 — Feature Transformation (Instrument Workbenches & Admin)

### `AVT-P3-01` — Modularize & Restyle RADAR Workbench (`1,069L` → Instrument Bays)
- **Description:** Refactor `radar-workbench.tsx` into modular `components/radar/*` bays using `AvatarInstrumentBay`, `AvatarMetricCell`, and mobile sub-tabs.
- **Current Problem:** 1,069-line monolith; stacks 10+ viewports tall on mobile; uses generic native form styling.
- **Proposed Solution:** Extract `RadarIngestBay`, `RadarDeviceLedger`, `RadarClassifierBay`, `RadarRouterOsBay`; add sticky instrument sub-tabs on `<768px`; surface unmistakable `LOCAL MIRROR` vs `LIVE GO DAEMON` mode indicator.
- **Implementation Scope:** `apps/web/components/radar-workbench.tsx` → `apps/web/components/radar/*`.
- **Dependencies:** `AVT-P1-03`.
- **Acceptance Criteria:** Preset ingest, device naming, domain classification, RouterOS script generation, and CSV/JSON/MD export all pass; mobile scroll depth reduced by >50% via instrument tabs.
- **Verification Method:** Unit tests (`radar-engine.test.ts`) + Playwright desktop & mobile interactive workflow test.
- **Priority:** `P3` | **Complexity:** `L`
- **Definition of Done:** Tactile hardware-instrument RADAR UX verified end-to-end.

### `AVT-P3-02` — Modularize & Restyle E-ISP Workbench (`1,081L` → Portable Kasir Bays)
- **Description:** Refactor `eisp-workbench.tsx` into `components/eisp/*` instrument bays with clearer QRIS checkout terminal, auto-restore feedback, and mobile tabs.
- **Current Problem:** 1,081-line monolith with dense vertical stacking on mobile.
- **Proposed Solution:** Extract `EispPresetHeader`, `EispSubscriberLedger`, `EispQrisTerminal`, `EispQueueAndRscBay`; highlight live `ISOLIR` → `ACTIVE` state flip upon QRIS `PAID` resolution.
- **Implementation Scope:** `apps/web/components/eisp-workbench.tsx` → `apps/web/components/eisp/*`.
- **Dependencies:** `AVT-P1-03`.
- **Acceptance Criteria:** All 3 presets, RADAR sync, monthly invoice generation, EMVCo QRIS CRC16 settle + auto-restore, and `.rsc` export verified without regression.
- **Verification Method:** Unit tests (`eisp-engine.test.ts`) + Playwright interactive QRIS flow test.
- **Priority:** `P3` | **Complexity:** `L`
- **Definition of Done:** Portable kasir UX feels like dedicated field hardware on both desktop and mobile.

### `AVT-P3-03` — Modularize CALO MoE Switchboard (`778L` → Switchboard Bays)
- **Description:** Refactor `calo-playground.tsx` into `components/calo/*` bays highlighting the 5 MoE specialist personas, live quota gauges, failover switch, and copyable OpenAI SDK snippets.
- **Current Problem:** 778-line monolith; opportunity to sharpen MoE routing trace readability and mobile ergonomics.
- **Proposed Solution:** Extract `CaloKeyRail`, `CaloPersonaGrid`, `CaloPromptConsole`, `CaloTraceTable`, `CaloApiSnippets`; keep strict zero-vendor-disclosure guarantee.
- **Implementation Scope:** `apps/web/components/calo-playground.tsx` → `apps/web/components/calo/*`.
- **Dependencies:** `AVT-P0-01`, `AVT-P1-03`.
- **Acceptance Criteria:** Guest key minting, prompt completion, simulated outage failover, 429 cooldown feedback, and zero vendor mentions verified.
- **Verification Method:** Unit tests (`calo-engine.test.ts`) + Playwright test + live `curl` check.
- **Priority:** `P3` | **Complexity:** `M`
- **Definition of Done:** Clean, transparent hosted MoE playground verified end-to-end.

### `AVT-P3-04` — Modularize About Handbook (`736L`) & Add Sticky Chapter Rail
- **Description:** Decompose `about-handbook-view.tsx` into chapter components with a sticky desktop/mobile chapter rail (`Story · Ecosystem · User Onboarding · Admin Onboarding · PNG Pack`).
- **Current Problem:** 736-line component; long editorial page benefits from persistent chapter jump navigation.
- **Proposed Solution:** Extract `AboutNarrative`, `AboutEcosystemMap`, `AboutOnboardingChecklists` alongside `BrandAssetPack`; preserve all anchor IDs (`#narrative`, `#ecosystem`, `#user-onboarding`, `#admin-onboarding`, `#asset-pack`).
- **Implementation Scope:** `apps/web/components/about/*`.
- **Dependencies:** `AVT-P1-03`, `AVT-P1-04`.
- **Acceptance Criteria:** All interactive onboarding checklists persist in `localStorage`, all 19 PNGs preview and download cleanly, sticky chapter rail highlights active section.
- **Verification Method:** `about-handbook.test.ts` + Playwright scroll & download test.
- **Priority:** `P3` | **Complexity:** `M`
- **Definition of Done:** Flagship About Handbook is fast to navigate on desktop and mobile.

### `AVT-P3-05` — Expand Admin Project Disciplines (`e-isp`, `calo`) & Multi-Owner Bootstrap Plan
- **Description:** Add `'e-isp'` and `'calo'` to `Project.discipline` across `@avatar/db`, `firebase-blueprint.json`, `firestore.rules`, and Admin UI; document/implement non-hardcoded admin bootstrap path.
- **Current Problem:** `firestore.rules:120` only permits `['connect','host','build','run','radar','mixed']`, and `firestore.rules:32` hardcodes one owner email.
- **Proposed Solution:** Extend discipline enum safely across domain, UI, blueprint, and rules; document custom-claims / `/admins/{uid}` governance while preserving existing bootstrapped owner access.
- **Implementation Scope:** `packages/db/src/domain/operations.ts`, `firebase-blueprint.json`, `firestore.rules`, `apps/web/components/admin/projects-panel.tsx`.
- **Dependencies:** `AVT-P0-02`.
- **Acceptance Criteria:** Admin can tag projects as `e-isp` or `calo`; `npm run rules:lint` and `npm run test:db` pass.
- **Verification Method:** `npm run test:db && npm run rules:lint` + Firebase rules deployment when authorized.
- **Priority:** `P3` | **Complexity:** `S`
- **Definition of Done:** Admin schema aligns 100% with AVATAR's 3-product reality.

---

## P4 — Refinement & Polish

### `AVT-P4-01` — Tactile Form Controls, Tabular Micro-Polish & Reduced-Motion Audit
- **Description:** Polish native `<select>`, `<input>`, `<textarea>`, focus bars, print-register borders, and `prefers-reduced-motion` across all workbenches, Contact, and Admin.
- **Current Problem:** Native browser form widgets feel slightly stock compared to the bespoke Split-A header and Risograph plates.
- **Proposed Solution:** Standardize custom sharp-cut focus bars, monochrome caret/chevron styling, `tabular-nums` alignment on all numeric columns, and verify full `prefers-reduced-motion: reduce` compliance.
- **Implementation Scope:** `apps/web/app/styles/base.css`, `workbenches.css`, `admin.css`.
- **Dependencies:** `AVT-P2-01`, `AVT-P3-01..04`.
- **Acceptance Criteria:** Zero unstyled form regressions; `prefers-reduced-motion` suppresses preloader & route slash cleanly; keyboard focus ring visible on 100% of interactive controls.
- **Verification Method:** Playwright keyboard Tab-order + reduced-motion emulation check.
- **Priority:** `P4` | **Complexity:** `S`
- **Definition of Done:** Tactile finish across every interactive control.

---

## P5 — Production Readiness & Final Hardening

### `AVT-P5-01` — Pluggable Rate-Limit Store Adapter & CSP Header Hardening
- **Description:** Abstract `SlidingWindowRateLimiter` behind a `RateLimitStore` interface (default in-memory, optional Redis/Upstash via env) and add a tested `Content-Security-Policy` header in `apps/web/next.config.mjs`.
- **Current Problem:** In-memory rate limits reset on serverless cold starts; `next.config.mjs` lacks a CSP header.
- **Proposed Solution:** Add `RateLimitStore` interface in `apps/web/lib/security/rate-limit.ts` and configure strict CSP allowing self, Google Fonts, Firebase Auth/Firestore endpoints, and Vercel Analytics.
- **Implementation Scope:** `apps/web/lib/security/rate-limit.ts`, `apps/web/next.config.mjs`, `.env.example`.
- **Dependencies:** `AVT-P0-02`.
- **Acceptance Criteria:** Zero CSP violations in browser console across all routes (including `/admin` Firebase Auth and `/about` PNG downloads); rate-limiter unit tests pass.
- **Verification Method:** Live Playwright console-error audit (`0 CSP errors`) + unit tests.
- **Priority:** `P5` | **Complexity:** `M`
- **Definition of Done:** Production security headers and scalable rate-limit interface verified.

### `AVT-P5-02` — Automated Playwright E2E Suite & Final Release Sign-Off
- **Description:** Codify browser verification into a repeatable `npm run test:e2e` Playwright smoke script covering light/dark desktop, mobile `390×844`, all 3 workbenches, `/` palette, `/about`, `/404`, and zero vendor leakage.
- **Current Problem:** Browser verification was executed ad-hoc via CLI rather than a versioned test script.
- **Proposed Solution:** Add `scripts/verify-e2e.mjs` (or Playwright test spec) verifying all critical acceptance assertions automatically before release.
- **Implementation Scope:** `scripts/verify-e2e.mjs`, `package.json`.
- **Dependencies:** All `P0`–`P4` tasks and `AVT-P5-01`.
- **Acceptance Criteria:** `npm run lint`, `npm run rules:lint`, `npm run test:db`, `npm run test:web`, `go test ./...` (`radar`, `e-isp`), `npm run build`, and E2E browser smoke all pass 100%.
- **Verification Method:** Full pre-release gate run + sign-off checklist in `PRODUCTION_READINESS.md`.
- **Priority:** `P5` | **Complexity:** `M`
- **Definition of Done:** Complete, reproducible release gate green across every runtime.

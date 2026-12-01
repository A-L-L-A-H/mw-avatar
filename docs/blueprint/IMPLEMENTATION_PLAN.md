# AVATAR — Phased Implementation Plan

**Date:** 2026-12-01  
**Status:** **READY FOR IMPLEMENTATION APPROVAL** (Blueprint phase complete; no codebase edits executed yet per Prompt 02 directive).

---

## 1. Execution Governance Rules

1. **Blueprint First, Code Second:** Implementation begins only after the user approves the blueprint decisions (especially the 4 Unresolved Decisions logged in [`PRODUCTION_READINESS.md`](./PRODUCTION_READINESS.md)).
2. **Incremental, Always-Green Waves:** Every wave ends with a verified green build (`npm run lint && npm run build`), passing unit tests (`npm run test:web && npm run test:db`), and zero visual regressions.
3. **Zero Silent Breaking Changes:** Preserve all public bilingual URLs (`/[locale]/*`), anchor links (`#workbench`, `#playground`, `#user-onboarding`, `#asset-pack`), `?topic=` deep-links, and existing Firestore collection paths.

---

## 2. Wave-by-Wave Execution Sequence

### Wave 1 — Foundation, Policy Alignment & Security (`P0`)
*Tasks:* `AVT-P0-01`, `AVT-P0-02`, `AVT-P0-03`, `AVT-P0-04`
- **Track A (Policy & Hygiene):** Sanitize/retire local `apps/calo` vendor leaks & `calo:*` root scripts; add `.env.example`; add `about-handbook.test.ts` to `test:web`; delete dead deps (`@base-ui/react`, `class-variance-authority`, `shadcn`, `components.json`); fix `@avatar/db` import in `operations.ts`; clean `.playwright-cli/` via `.gitignore`.
- **Track B (Security & CI):** Close `/api/inquiries` vs Firestore rate-limit bypass per approved `DEC-01`; commit `.github/workflows/ci.yml`.
- **Wave 1 Gate:** Zero vendor strings in CALO paths, `npm run test:web` runs all 6 suites cleanly, `npm run rules:lint` green, `npm run build` green.

### Wave 2 — Single-Source Design System & Asset Pipeline (`P1`)
*Tasks:* `AVT-P1-01`, `AVT-P1-02`, `AVT-P1-03`, `AVT-P1-04`
- **Step 2.1:** Expand `packages/ui/tokens.json` (W3C DTCG `2025.10`) and create `scripts/build-tokens.mjs` emitting `tokens.css` & `tokens.ts`. Retire `--acid`, `--orange`, `.orange-dot`, `.button-acid`; unify Perak Kapur to `#E6E2D8` in `avatar-logo.tsx`.
- **Step 2.2:** Break up 6,993-line `apps/web/app/globals.css` into 7 modular CSS files under `apps/web/app/styles/` and replace raw hex literals with semantic tokens.
- **Step 2.3:** Expand `packages/ui/src/primitives.tsx` (`AvatarButton`, `AvatarInstrumentBay`, `AvatarSpecimenPlate`, `AvatarDataTable`, etc.) and wire `@avatar/ui` into `apps/web`; standardize `/` → `·` kickers.
- **Step 2.4:** Vendor `Barlow Condensed` & `IBM Plex` fonts into `scripts/fonts/`, update `scripts/build-brand-pack.mjs`, and regenerate all 19 PNGs with 1:1 typographic parity.
- **Wave 2 Gate:** `npm run tokens:check` passes, `<10` raw hexes in `app/styles/*`, `@avatar/ui` actively imported, Playwright light/dark screenshot diff shows zero broken layouts.

### Wave 3 — Core Shell & Editorial Route Completion (`P2`)
*Tasks:* `AVT-P2-01`, `AVT-P2-02`
- Split 718-line `site-shell.tsx` into `components/shell/*` and refine shutter hydration timing.
- Upgrade `/services/*` and `/workshop` with `AvatarSpecimenPlate` 22° vector schematics and structured scope ledgers.
- **Wave 3 Gate:** Zero hydration warnings, all 13 public routes share 100% cohesive Tactile Press & Telemetry Bench visual DNA.

### Wave 4 — Workbench Decomposition & Admin Alignment (`P3`)
*Tasks:* `AVT-P3-01`, `AVT-P3-02`, `AVT-P3-03`, `AVT-P3-04`, `AVT-P3-05`
- Parallelizable tracks decomposing `radar-workbench.tsx`, `eisp-workbench.tsx`, `calo-playground.tsx`, and `about-handbook-view.tsx` into focused sub-components with mobile instrument tabs / sticky chapter rail.
- Expand `Project.discipline` enum (`+e-isp`, `+calo`) across `@avatar/db`, `firebase-blueprint.json`, `firestore.rules`, and Admin UI.
- **Wave 4 Gate:** All 3 workbenches + About Handbook + Admin pass full interactive desktop (`1440×900`) & mobile (`390×844`) Playwright walkthroughs.

### Wave 5 — Polish, Production Hardening & Release Gate (`P4` + `P5`)
*Tasks:* `AVT-P4-01`, `AVT-P5-01`, `AVT-P5-02`
- Apply tactile form control polish, tabular numeral checks, and `prefers-reduced-motion` verification.
- Implement pluggable `RateLimitStore` interface and strict `Content-Security-Policy` header in `next.config.mjs`.
- Commit automated `scripts/verify-e2e.mjs` smoke suite and execute final Production Readiness Checklist.
- **Final Release Gate:** 100% pass across `tsc --noEmit`, `eslint firestore.rules`, `tokens:check`, `test:db`, `test:web`, `go test ./...` (`radar`, `e-isp`), `next build`, and live browser E2E suite.

---

## 3. Rollback & Risk Control Strategy

- **CSS Modularization Safety:** Migrate `globals.css` section-by-section while keeping Playwright screenshots of every route (`id`, `en`, light, dark, mobile) as visual regression baselines.
- **Firestore Rules Safety:** Never deploy `firestore.rules` without passing `npm run rules:lint` and verifying existing owner bootstrap remains intact.
- **Go Daemon Compatibility:** Keep `/api/radar` and `/api/eisp` JSON payload schemas backwards-compatible with `apps/radar` and `apps/e-isp` Go HTTP handlers.

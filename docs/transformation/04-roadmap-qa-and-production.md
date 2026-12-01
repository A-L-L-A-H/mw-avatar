# AVATAR Total Product Transformation — Roadmap, Changelog, QA & Production Readiness

> **Deliverables Covered**: Deliverable 12 (Total Transformation Roadmap), Deliverable 13 (Prioritized Implementation Issues), Deliverable 14 (Implementation Changelog), Deliverable 15 (Testing & QA Report), Deliverable 16 (Performance & Security Review), Deliverable 17 (Deployment & Production Checklist), & Deliverable 18 (Final Production Readiness Report)  
> **Verification Date**: 2026-12-01

---

## DELIVERABLE 12 — TOTAL TRANSFORMATION ROADMAP

| Wave | Focus | Status | Key Outcome |
|---|---|---|---|
| **Wave 1 (Completed)** | Narrative, Onboarding & PNG Brand Pack | **DONE** | Unified bilingual About Handbook (`/[locale]/about`), interactive User & Admin checklists, honest CALO MoE positioning, and 19 official PNG assets (`/brand/pack/`). |
| **Wave 2 (Completed Today)** | Total Brand DNA Unification, Tactile Craft, A11y & Security Hardening | **DONE** | Eliminated template leftovers & legacy `#E04A26`, fixed dual-theme sync, integrated Risograph plates on Homepage, upgraded `/` to searchable keyboard Workshop Index Palette, added `error.tsx` & `loading.tsx`, fixed `sitemap.ts`/`robots.ts`/titles, hardened SSRF IPv6/0.0.0.0 & added `/api/radar` + `/api/eisp` write rate limiters. |
| **Wave 3 (Post-Launch Backlog)** | Operational Telemetry & Upstream Maintenance | **PLANNED** | (1) Upgrade `firebase` SDK when upstream bumps transitive `@grpc/grpc-js >= 1.13.6`; (2) Optional modular split of `globals.css` (121 KB) into domain CSS partials (`base.css`, `workbenches.css`, `handbook.css`, `admin.css`); (3) Provision production `RADAR_API_URL` / `EISP_API_URL` / `CALO_API_URL` endpoints if connecting live Go daemons. |

---

## DELIVERABLE 13 — PRIORITIZED IMPLEMENTATION ISSUES

| ID | Priority | Issue | Acceptance Criteria | Status & Evidence |
|---|---|---|---|---|
| **TRF-01** | P0 | Legacy `#E04A26` orange & `//` syntax on 404 page and Contact ref | Zero `#E04A26` or `//` in `not-found.tsx` and `site-shell.tsx`; Sang Saka Merah `#CE1126` + Perak Kapur `#E6E2D8` rendered. | **DONE** — Verified via Playwright eval (`hasOldOrange: false`, `hasSangSakaMerah: true`, `hasDoubleSlash: false`) & `verify-03-404-desktop.png`. |
| **TRF-02** | P0 | SSRF validation gap on IPv6 link-local (`fe80::`), `0.0.0.0`, `::`, and IPv4-mapped metadata (`::ffff:169.254.*`) | `validateRadarDaemonUrl` rejects all 4 classes while allowing valid local Go daemon origins (`127.0.0.1:8787`). | **DONE** — Verified in `workshop-utils.test.ts` test #31 (33/33 pass). |
| **TRF-03** | P0 | Unthrottled `POST` mutations on `/api/radar` and `/api/eisp` | `POST /api/radar` and `POST /api/eisp` enforce sliding-window rate limits with `429` + `Retry-After` headers. | **DONE** — Enforced via `radarWriteRateLimiter` & `eispWriteRateLimiter`; unit tested in test #33. |
| **TRF-04** | P0 | Dual-theme split-brain (`@custom-variant dark` only matched `.dark` while app used `data-theme="dark"`) | Both `data-theme="dark"` and `.dark` class stay synchronized on SSR & toggle; dark optical tracking active. | **DONE** — Verified via Playwright eval (`dataTheme: "dark"`, `hasDarkClass: true`). |
| **TRF-05** | P1 | Missing `products/e-isp` & `products/calo` in `sitemap.ts`; unprotected `/admin` in `robots.ts`; duplicate `\| AVATAR` page titles | `/sitemap.xml` includes both routes, `/robots.txt` disallows `/id/admin`, `/en/admin`, `/api/`, titles have single brand suffix. | **DONE** — Verified live via `curl` (`SITEMAP_EISP_OK`, `SITEMAP_CALO_OK`, `ROBOTS_ADMIN_OK`) and Playwright `document.title`. |
| **TRF-06** | P1 | Static `/` quick-jump list lacked search filtering & arrow-key navigation | Instant multi-token filtering, `↑`/`↓`/`Enter`/`Escape` keyboard nav, clickable footer `PRESS /`, 4-col single-line obsidian layout. | **DONE** — Verified in `workshop-utils.test.ts` #32 + Playwright Round 2 (`fitsInsideBox: true`, `itemHeight: 45`, `verify-r2-palette-fixed.png`). |
| **TRF-07** | P1 | Missing `error.tsx` & `loading.tsx` App Router boundaries | Branded AVATAR error recovery screen (`reset()` + Home) and mechanical Split-A loading stage present. | **DONE** — Created `apps/web/app/error.tsx` & `apps/web/app/loading.tsx`; compiled cleanly. |
| **TRF-08** | P1 | Homepage disconnected from Risograph visual world & About Handbook | `PLATE 002` (E-ISP) & `PLATE 003` (CALO) Risograph art integrated into Homepage companion cards + Handbook bridge strip. | **DONE** — Verified in `verify-r2-companions.png` (`naturalWidth: 640`, zero broken images). |
| **TRF-09** | P1 | Keyboard accessibility gaps (`skip-link`, `#main-content`, focus rings, Admin table rows) | `.skip-link` jumps to `#main-content` on every route; universal crimson `:focus-visible`; Admin table rows support `Tab`/`Enter`/`Space`. | **DONE** — Applied across all routes & Admin panels; verified via Playwright (`mainEl: true`, `skipEl: true`, `adminMain: true`). |
| **TRF-10** | P2 | Dead template artifacts (`components/ui/button.tsx`, `public/placeholder*`) | All 6 unreferenced template files removed with zero broken references. | **DONE** — Deleted and verified clean build & zero 404s. |

---

## DELIVERABLE 14 — IMPLEMENTATION CHANGELOG

- **Design System & Tokens**:
  - Updated `/packages/ui/tokens.css` with semantic obsidian tokens (`--surface-obsidian`, `--surface-obsidian-elevated`, `--ink-on-dark`, `--muted-on-dark`, `--line-on-dark`, `--focus-ring`), motion tokens (`--motion-snap`, `--motion-shutter`, `--ease-mechanical`), and APCA dark-mode tracking (`--tracking-body: 0.01em`).
  - Added `/packages/ui/tokens.json` (W3C Design Token Format `2.0.0`).
  - Updated `/apps/web/app/globals.css`: unified `@custom-variant dark`, universal `:focus-visible`, `.skip-link`, searchable obsidian palette 4-column layout, Risograph plate cards, Handbook bridge, and route loading stage.
- **Navigation, Motion & Resilient States**:
  - Updated `/apps/web/components/site-shell.tsx`: added `.skip-link`, upgraded `/` palette with instant search + `↑`/`↓`/`Enter` navigation + `avatar:open-palette` footer button trigger, synced `.dark` class in `ThemeToggle`, replaced `REF //` with `REF ·`.
  - Updated `/apps/web/components/brand/avatar-motion.tsx`: tightened first-visit shutter to ~940ms with instant click/Escape/Space dismiss.
  - Upgraded `/apps/web/app/not-found.tsx` to Sang Saka Merah `#CE1126` & Perak Kapur `#E6E2D8`, removed `//`, added ecosystem doors.
  - Created `/apps/web/app/error.tsx` and `/apps/web/app/loading.tsx`.
- **Pages, Visual Unification & Accessibility**:
  - Updated `/apps/web/app/[locale]/page.tsx`: integrated Risograph companion plates (`art-eisp-billing-4x3.png`, `art-calo-moe-switchboard-4x3.png`), added About Handbook & PNG Pack bridge strip, added `id="main-content"`, fixed absolute page title.
  - Updated `/apps/web/app/[locale]/[...slug]/page.tsx`, `about-handbook-view.tsx`, and `admin-shell.tsx`: added `id="main-content"` landmarks and cleaned duplicate title suffixes.
  - Updated `/apps/web/components/admin/{inquiries-panel,projects-panel}.tsx`: added keyboard navigation (`tabIndex={0}`, `aria-selected`, `Enter`/`Space`) to clickable table rows.
- **SEO, Cleanup & Security Hardening**:
  - Updated `/apps/web/app/sitemap.ts` (+`products/e-isp`, +`products/calo`), `/apps/web/app/robots.ts` (disallowed `/api/`, `/id/admin`, `/en/admin`), `/apps/web/app/manifest.ts`, and `/apps/web/app/layout.tsx` JSON-LD & `.dark` root class.
  - Deleted 6 dead template files (`components/ui/button.tsx` and `public/placeholder*`).
  - Hardened `/apps/web/lib/workshop-utils.ts` (`validateRadarDaemonUrl` + `filterQuickRoutes`), `/apps/web/lib/security/rate-limit.ts` (`radarWriteRateLimiter`, `eispWriteRateLimiter`, `getRequestClientKey`), `/apps/web/app/api/radar/route.ts`, `/apps/web/app/api/eisp/route.ts`, and expanded `/apps/web/lib/workshop-utils.test.ts`.

---

## DELIVERABLE 15 — TESTING & QA REPORT

### 15.1 Automated Verification Summary
- **Unit Test Suite (`node:test` via `tsx`)**: **33 / 33 passed (0 failed)** across `workshop-utils.test.ts`, `radar-engine.test.ts`, `eisp-engine.test.ts`, `calo-engine.test.ts`, `operations.test.ts`, and `about-handbook.test.ts`.
- **Production Compilation (`compile_applet` / `next build`)**: **PASSED** cleanly with zero TypeScript or bundler errors.
- **Static Analysis (`lint_applet` / `tsc --noEmit`)**: **PASSED** with zero errors.
- **HTTP Contract Verification (`curl`)**:
  - `/sitemap.xml` contains `products/e-isp` and `products/calo` (`SITEMAP_EISP_OK`, `SITEMAP_CALO_OK`).
  - `/robots.txt` disallows `/id/admin`, `/en/admin`, `/api/` (`ROBOTS_ADMIN_OK`).
  - `/api/calo/v1/models` returns 5 MoE personas with zero vendor leaks (`CALO_ZERO_VENDOR_LEAK_OK`).
  - `POST /api/radar` malformed JSON returns `HTTP 400`; `POST /api/eisp` unsupported action returns `HTTP 400`.

### 15.2 Real-Browser Visual & Interactive QA (`playwright-cli` Headless Chromium)
- **Round 1 Catch → Round 2 Fix**:
  - Round 1 caught a real 4-column grid wrapping defect in `.quick-jump-item` where adding `.quick-jump-group` pushed `ArrowUpRight` to a 2nd line and pushed `PRODUCT` past the drawer edge (`verify-02-palette-dark.png`), plus duplicate `— AVATAR | AVATAR` page titles.
  - Round 2 fixed `.quick-jump-item` to `grid-template-columns: 36px minmax(0, 1fr) auto 16px` with obsidian elevation contrast tokens and cleaned page titles; verified `fitsInsideBox: true`, `itemHeight: 45px`, clean single-brand titles (`verify-r2-palette-fixed.png`, `verify-r2-companions.png`, `verify-r2-calo-playground.png`).
- **Viewport & Console Verification**:
  - Desktop `1440×900` (Light & Dark): `overflow: false`, `brokenImgs: []`, `0 console errors`.
  - Mobile `390×844`: `mobileOverflow: false` (`scrollW: 390, innerW: 390`), `0 console errors`.
  - Routes inspected live: `/id`, `/id/products/calo`, `/id/about`, `/id/admin`, `/id/rute-tidak-ada-audit` (404).

---

## DELIVERABLE 16 — PERFORMANCE & SECURITY REVIEW

### 16.1 Security Posture
- **Authentication & Authorization**: Admin operations console (`/id/admin`, `/en/admin`) enforces Firebase Google Sign-In plus Firestore RBAC (`firestore.rules` verifies active `owner`/`admin` document in `/users/{uid}` or bootstrapped owner email). Public clients can only create schema-validated inquiries and cannot read/modify any operational collections.
- **SSRF Defense**: `validateRadarDaemonUrl` blocks non-HTTP(S) schemes, embedded credentials, `0.0.0.0`, `::`, `169.254.0.0/16`, `fe80::/10`, `::ffff:169.254.*`, `metadata.google.internal`, `metadata.goog`, and `fd00:ec2::254`, while preserving server-env loopback/LAN connectivity for local Go daemons.
- **Abuse & Injection Defenses**:
  - Sliding-window rate limiters active on `POST /api/inquiries` (6/10m), `POST /api/radar` (30/60s), `POST /api/eisp` (45/60s), and `/api/calo*` (6 RPM + 30/day per key).
  - RouterOS script & command builders strip shell/RouterOS metacharacters; RADAR CSV export neutralizes spreadsheet formula injection (`=`, `+`, `-`, `@`).
  - Anti-bot honeypot field active on `/api/inquiries`.
- **HTTP Headers (`next.config.mjs`)**: `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `Strict-Transport-Security`, and restrictive `Permissions-Policy` active on all routes.
- **Known Transitive Advisory**: `bun audit --audit-level=high` reports 1 transitive advisory (`@grpc/grpc-js@1.9.16` via `firebase@13.4.0`, `GHSA-m9gg-hp2v-232j`). Impact in this web applet is negligible because `@grpc/grpc-js` server TLS authentication is not invoked in the browser SDK; track upstream `firebase` release bumping `@grpc/grpc-js >= 1.13.6`.

### 16.2 Performance Notes
- Next.js font optimization (`display: 'swap'`) for `Barlow Condensed`, `IBM Plex Sans`, and `IBM Plex Mono`.
- Compositor-only motion (`transform`, `opacity`), tightened shutter cadence (~940ms), and Next.js `<Image>` optimization enabled on all Risograph plates and PNG previews.
- Note from browser console: `art-eisp-billing-4x3.png` is below the fold on desktop, so default lazy loading keeps initial hero LCP strictly text/SVG-driven.

---

## DELIVERABLE 17 — DEPLOYMENT & PRODUCTION CHECKLIST

- [x] `npm run build` / `compile_applet` succeeds cleanly with zero errors.
- [x] `lint_applet` (`tsc --noEmit`) succeeds cleanly with zero errors.
- [x] All 33 `node:test` unit tests pass (`100%`).
- [x] Real-browser desktop (`1440×900` Light/Dark) & mobile (`390×844`) Playwright checks pass with `0` console errors and `0` horizontal overflow.
- [x] `sitemap.xml`, `robots.txt`, `manifest.webmanifest`, OpenGraph, and JSON-LD verified.
- [x] Firebase Firestore config (`firebase-applet-config.json`) matches provisioned database ID `ai-studio-mwavatar-9c19adb0-5292-42f8-a848-57ea972a4f5b` and `firestore.rules` RBAC remains intact.
- [x] Zero secrets hardcoded in client bundles; `.env.example` documents optional server-side variables (`GEMINI_API_KEY`, `RADAR_API_URL`, `EISP_API_URL`, `CALO_API_URL`).
- [ ] **Operator Post-Deploy Step**: If adding a new admin Google account beyond the bootstrapped owner email, create their active `/users/{uid}` document (`role: "admin"`, `active: true`) from the owner session or Firebase Console as documented in `/id/about#admin-onboarding`.

---

## DELIVERABLE 18 — FINAL PRODUCTION READINESS REPORT

**Verdict: PRODUCTION READY (GO)**

AVATAR has completed a full-stack visual, experiential, architectural, and security transformation without sacrificing a single ounce of its authentic `06°S` Indonesian independent-workshop character. Every page—from the Split-A Homepage with Industrial Risograph plates, to the searchable `/` Workshop Index Palette, to the three interactive product engines (RADAR, E-ISP, CALO MoE), to the unified bilingual Handbook & 19-asset PNG Brand Pack, to the keyboard-accessible RBAC Admin Console and custom 404/500 recovery screens—now operates from one cohesive design DNA, verified end-to-end by automated unit tests, TypeScript checks, production compilation, and real headless-browser inspection.

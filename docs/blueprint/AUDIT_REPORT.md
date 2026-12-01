# AVATAR — Repository Forensic Audit Report

**Audit Date:** 2026-12-01  
**Auditor Role:** Principal Product Architect & Principal Engineer  
**Scope:** Full AVATAR monorepo (`apps/web`, `apps/radar`, `apps/e-isp`, `apps/calo`, `packages/ui`, `packages/db`, `scripts`, `firestore.rules`, `firebase-blueprint.json`, `docs/`)  
**Phase Constraint:** Discovery & Blueprint only — zero production code mutation during audit.

---

## 1. Executive Summary

AVATAR is an ambitious, multi-runtime monorepo pairing a **bilingual Next.js 16 + React 19 + Tailwind CSS v4 editorial web application** (`apps/web`) with **three zero-dependency Go 1.23 backend/CLI binaries** (`apps/radar`, `apps/e-isp`, `apps/calo`) and **two internal workspace packages** (`@avatar/ui`, `@avatar/db`).

The repository is **not** an empty prototype: it already ships working TypeScript domain engines mirrored against Go binaries, 33 passing unit tests across 6 suites, hardened Firestore RBAC rules, a 19-file generated PNG brand/risograph pack, and an interactive bilingual About Handbook & Admin Operations Console.

However, forensic inspection reveals **12 concrete structural, architectural, brand, and policy defects** that prevent the repository from operating as a single, disciplined, production-grade design and engineering organism. Most critically:

1. **Critical Policy & Data-Leak Drift in `apps/calo` (Go Binary):** While `apps/web/lib/calo-server.ts` enforces AVATAR's strict public Mixture-of-Experts (MoE) policy (no vendor disclosure, no local CALO app), `apps/calo` still exposes upstream vendor model names (`gemini-3.1-flash-lite`, `gemini-4-hydrogen`, `"mode": "live-gemini"`) and remains wired as a local buildable CLI target in root `package.json`.
2. **6,993-Line Monolithic CSS + 362 Hardcoded Hex Colors:** `apps/web/app/globals.css` has grown into an unmodularized 6,993-line stylesheet containing 362 raw hex values and legacy `--acid` / `--orange` / `.orange-dot` / `.button-acid` naming left over from a previous palette era.
3. **Unadopted `@avatar/ui` Package & Dead Template Dependencies:** `packages/ui/src/primitives.tsx` exports 4 React primitives that are imported **zero times** across `apps/web`, while `@base-ui/react`, `class-variance-authority`, `shadcn`, `apps/web/components.json`, and an empty `apps/web/components/ui/` directory remain stranded after template cleanup.
4. **Inquiry Intake Split-Brain Security Gap:** `POST /api/inquiries` validates and rate-limits incoming briefs, but persistence happens directly from the browser via the Firebase Web SDK (`apps/web/components/site-shell.tsx`). Because `firestore.rules` permits unauthenticated public `create` on `/inquiries/{inquiryId}` without Firebase App Check, an automated abuser can bypass `/api/inquiries` rate limiting entirely.
5. **Ephemeral `globalThis` Runtime State & Non-Portable Asset Pipeline:** All workbench state (`/api/radar`, `/api/eisp`), CALO quotas/traces (`calo-server.ts`), and API rate limiters (`rate-limit.ts`) live in process memory (`globalThis`), and `scripts/build-brand-pack.mjs` depends on Linux OS fonts (`LiberationSansNarrow`, `JetBrainsMono`) plus a private Next.js internal import (`next/dist/compiled/@vercel/og/index.node.js`).

---

## 2. Complete Repository Structure & Asset Inventory

### 2.1 Monorepo Workspaces & Runtimes

| Module / Directory | Stack / Runtime | File Count | Role | Current Health |
|---|---|---:|---|---|
| `/package.json` | Node/npm workspace root | 1 | Orchestrates web, db, rules lint, and Go scripts | **Needs fix** (`test:web` omits `about-handbook.test.ts`; exposes `calo:build`/`calo:serve`) |
| `/apps/web` | Next.js `16.4.6`, React `19`, Tailwind `4.3.3`, Motion `14.14.0`, Firebase `13.4.0`, `@google/genai` `3.6.1` | 64+ source/public files | Bilingual (`id`/`en`) public site, 3 product workbenches, About Handbook, Admin RBAC Console, 6 API routes | **Strong core, heavy CSS & component monoliths** |
| `/apps/radar` | Go `1.23` (zero external deps) | 18 Go/config files | Offline-first MikroTik DNS/DHCP/syslog parser, classifier, analytics, HTTP server | **Healthy & well-tested** |
| `/apps/e-isp` | Go `1.23` (zero external deps) | 7 Go/doc files | Portable ISP billing, atomic JSON ledger, EMVCo QRIS, RADAR client, HTTP server | **Healthy & well-tested** |
| `/apps/calo` | Go `1.23` (zero external deps) | 8 Go/doc files | Standalone AI router daemon | **Policy drift — leaks vendor strings & contradicts hosted-only CALO rule** |
| `/packages/db` (`@avatar/db`) | TypeScript + Firebase Firestore SDK | 11 files | Domain types, validation, repository interfaces, Firebase & InMemory adapters, unit tests | **Clean architecture** |
| `/packages/ui` (`@avatar/ui`) | CSS Custom Properties + DTCG JSON + React | 6 files | Shared design tokens (`tokens.css`, `tokens.json`) + 4 UI primitives | **Partially adopted** (CSS used; React primitives unused; JSON manually synced) |
| `/scripts/build-brand-pack.mjs` | Node ESM (706 lines) | 1 file | Generates 19 PNG brand/risograph/social assets into `apps/web/public/brand/pack/` | **Fragile** (OS font paths + private Next.js internal import) |
| `/firestore.rules` & `/firebase-blueprint.json` | Firestore Rules v2 + JSON Schema | 2 files | Default-deny RBAC, strict schema validation, anti-update-gap guards | **Strong security; hardcoded single owner email (`line 32`)** |
| `/docs/` | Markdown | 6 files | `architecture-and-firebase.md`, `security_spec.md`, `transformation/01–04` | **Existing docs present; needs unified 15-doc blueprint** |
| `/.playwright-cli/` & `/src/assets/images/` | PNG/JPG/YAML/Logs | 40+ files | Browser verification dumps & raw generated risograph JPGs | **Workspace clutter — should be gitignored or archived cleanly** |

### 2.2 Web Routes Inventory (`apps/web/app/`)

| Route | Implementation File | Auth / Access | Status |
|---|---|---|---|
| `/` | `apps/web/app/page.tsx` + `apps/web/proxy.ts` | Public (307 locale redirect via cookie / `Accept-Language`) | Complete |
| `/[locale]` (`id`, `en`) | `apps/web/app/[locale]/page.tsx` (271 lines) | Public, SSG (`generateStaticParams`) | Complete |
| `/[locale]/products` | `apps/web/app/[locale]/[...slug]/page.tsx` | Public, SSG | Complete |
| `/[locale]/products/radar` | `.../page.tsx` + `components/radar-workbench.tsx` (1,069 lines) | Public, interactive workbench | Complete (monolithic component) |
| `/[locale]/products/e-isp` | `.../page.tsx` + `components/eisp-workbench.tsx` (1,081 lines) | Public, interactive workbench | Complete (monolithic component) |
| `/[locale]/products/calo` | `.../page.tsx` + `components/calo-playground.tsx` (778 lines) | Public, hosted MoE playground | Complete (monolithic component) |
| `/[locale]/services` & `/services/{connect,host,build,run}` | `apps/web/app/[locale]/[...slug]/page.tsx` | Public, SSG | Complete |
| `/[locale]/workshop` | `apps/web/app/[locale]/[...slug]/page.tsx` | Public, SSG | Complete |
| `/[locale]/about` | `.../page.tsx` + `about-handbook-view.tsx` (736 lines) + `brand-asset-pack.tsx` (375 lines) | Public, interactive narrative + onboarding + 19 PNG pack | Complete |
| `/[locale]/contact` | `.../page.tsx` + `ContactForm` in `site-shell.tsx` | Public intake (`?topic=` deep-linking) | Complete (split-brain persistence risk) |
| `/[locale]/brand-studies` | `apps/web/app/[locale]/[...slug]/page.tsx` | Hidden/unlisted archive (`99` in `/` palette) | Complete |
| `/[locale]/admin` | `apps/web/app/[locale]/admin/page.tsx` + `components/admin/*` | Firebase Auth Google Sign-In + Firestore RBAC | Complete |
| Error / 404 / Loading | `app/error.tsx`, `app/not-found.tsx`, `app/loading.tsx` | System boundaries | Complete |
| SEO / PWA Metadata | `sitemap.ts`, `robots.ts`, `manifest.ts`, `opengraph-image.tsx`, `twitter-image.tsx` | Automated metadata routes | Complete |

### 2.3 API Routes Inventory (`apps/web/app/api/`)

| Endpoint | Methods | Backing Engine | Persistence / State | Rate Limit |
|---|---|---|---|---|
| `/api/inquiries` | `POST` | `validatePublicInquiryInput` (`@avatar/db`) | Stateless validation only (DB write happens client-side!) | 6 req / 10 min (`globalThis`) |
| `/api/radar` | `GET`, `POST` | Proxies `RADAR_API_URL` Go daemon or falls back to `lib/radar-engine.ts` | `globalThis.__avatarRadarState` (volatile) | 30 POST / 60s (`globalThis`) |
| `/api/eisp` | `GET`, `POST` | Proxies `EISP_API_URL` Go daemon or falls back to `lib/eisp-engine.ts` | `globalThis.__avatarEispState` (volatile) | 45 POST / 60s (`globalThis`) |
| `/api/calo` | `GET`, `POST` | `lib/calo-server.ts` (optional `CALO_API_URL` → live `@google/genai` → deterministic `moe-preview`) | `globalThis.__avatarCaloStore` (volatile) | 6 RPM / 30 daily per guest key |
| `/api/calo/v1/models` | `GET` | `CALO_ALIASES` (sanitized MoE metadata) | Stateless | None |
| `/api/calo/v1/chat/completions` | `POST` | `executeCaloCompletion` (OpenAI-compatible JSON) | `globalThis.__avatarCaloStore` | 6 RPM / 30 daily per guest key |

### 2.4 Brand & Media Assets Inventory (`apps/web/public/`)

- **Vector Brand Marks (9 SVGs):** `public/brand/avatar-icon.svg`, `avatar-lockup.svg`, `avatar-lockup-reversed.svg`, `avatar-mark.svg`, `avatar-mark-reversed.svg`, `avatar-stacked.svg`, `avatar-wordmark.svg`, `favicon.svg`, `public/icon.svg`.
- **Generated PNG Brand Pack (19 PNGs in `public/brand/pack/`):**
  - 6 Logo & Lockup PNGs (`avatar-mark-merah-perak-512`, `avatar-mark-dark-512`, `avatar-mark-mono-ink-512`, `avatar-lockup-horizontal-light`, `avatar-lockup-horizontal-dark`, `avatar-lockup-stacked-800`)
  - 6 Risograph Editorial Art Plates (`art-avatar-workshop-16x9`, `art-avatar-journey-16x9`, `art-avatar-collector-emblem-1x1`, `art-radar-sonar-4x3`, `art-eisp-billing-4x3`, `art-calo-moe-switchboard-4x3`)
  - 5 App Icons (`app-icon-avatar-192`, `app-icon-avatar-512`, `app-icon-radar-512`, `app-icon-eisp-512`, `app-icon-calo-512`)
  - 2 Social OG Cards (`og-avatar-main-1200x630`, `og-products-suite-1200x630`)
- **System Favicons (3 PNGs):** `apple-icon.png`, `icon-dark-32x32.png`, `icon-light-32x32.png`.

---

## 3. Forensic Status Classification Matrix

| Category | Concrete Evidence in Repository | Recommended Action |
|---|---|---|
| **Finished & Production-Strong** | `packages/db` repository abstraction & mappers; `apps/radar` & `apps/e-isp` zero-dep Go binaries; `firestore.rules` anti-update-gap schema guards; `apps/web/lib/workshop-utils.ts` SSRF hardening (`validateRadarDaemonUrl`); bilingual `id`/`en` routing via `apps/web/proxy.ts`; keyboard-searchable `/` Workshop Index Palette. | **Retain & Protect** |
| **Partially Finished / Drifted** | `packages/ui/tokens.json` (manual mirror, no build pipeline to `tokens.css`); `packages/ui/src/primitives.tsx` (0 usages in `apps/web`); `scripts/build-brand-pack.mjs` (uses OS Liberation/JetBrains fonts instead of Barlow Condensed/IBM Plex); `apps/web/app/[locale]/[...slug]/page.tsx` lines 62–63 & 171 still use `/` instead of `·` separators. | **Fix & Unify** |
| **Simulator / Fallback (Not True Multi-Tenant Persistence)** | `/api/radar` (`local-mirror`), `/api/eisp` (`portable-simulator`), `/api/calo` (`moe-preview` fallback when `GEMINI_API_KEY` absent), and `SlidingWindowRateLimiter` all run in single-process `globalThis` memory. | **Clarify UX state honestly; add optional durable backend / Redis adapter for hosted production** |
| **Unintegrated / Missing Infrastructure** | No `.env.example` file anywhere in repo; no `.github/workflows` CI/CD; `test:web` in root `package.json:16` omits `apps/web/lib/about-handbook.test.ts`; no automated Playwright visual regression script in `package.json`. | **Add in P0** |
| **Redundant / Dead Artifacts** | Unused deps in `package.json` & `apps/web/package.json`: `@base-ui/react`, `class-variance-authority`, `shadcn`, `tw-animate-css` (0 imports in `apps/web`); orphan `apps/web/components.json` and empty `apps/web/components/ui/`; 30+ leftover files in `.playwright-cli/` and 6 raw JPGs in `src/assets/images/`; legacy token aliases `--acid`, `--orange`, `.orange-dot`, `.button-acid`. | **Prune & Clean** |
| **Policy Violation / Critical Inconsistency** | `apps/calo/internal/registry/registry.go:36-37`, `apps/calo/internal/router/router.go:40,162,228-242,356-358`, and `apps/calo/internal/server/http.go:53,80-81,148` still expose upstream vendor identifiers (`gemini-3.1-flash-lite`, `gemini-4-hydrogen`, `live-gemini`) and `package.json:23-25` still exposes local `calo:*` scripts despite hosted-only public MoE policy. | **Fix Immediately (P0)** |
| **Architectural Debt Requiring Refactor** | `apps/web/app/globals.css` (6,993 lines, 362 hardcoded hexes); monolithic React files (`radar-workbench.tsx` 1,069L, `eisp-workbench.tsx` 1,081L, `calo-playground.tsx` 778L, `about-handbook-view.tsx` 736L, `site-shell.tsx` 718L); brittle relative path `../../../../packages/db/src/domain/operations` in `apps/web/lib/domain/operations.ts:1`. | **Modularize (P1–P3)** |
| **Security & Governance Hardening** | Direct client Firestore inquiry write can bypass `/api/inquiries` rate limit (needs server-side write or Firebase App Check); hardcoded single owner email in `firestore.rules:32` (`mohammedrezzafahlevi@gmail.com`); 1 transitive high advisory (`@grpc/grpc-js@1.9.16` via `firebase@13.4.0`, `GHSA-m9gg-hp2v-232j`, unused server-side gRPC code in browser bundle); missing Content-Security-Policy header in `apps/web/next.config.mjs`. | **Harden (P0 & P5)** |

---

## 4. Detailed Evidence Log of Critical Findings

1. **`apps/calo` Vendor Leakage (`P0`):**
   - `apps/calo/internal/server/http.go:80-81` serializes `"primary_upstream": a.PrimaryUpstream` and `"fallback": a.FallbackUpstream` (values `"gemini-3.1-flash-lite"` / `"gemini-4-hydrogen"` from `registry.go:36-37`) directly into public JSON responses.
   - `apps/calo/internal/server/http.go:148` emits `X-Calo-Upstream: gemini-...`.
   - `apps/calo/internal/router/router.go:162,317` returns execution mode `"live-gemini"`.
   - **Impact:** Directly violates product policy that CALO is a vendor-agnostic public MoE service with zero external vendor disclosure and no local app distribution.

2. **Color & Token Drift (`P1`):**
   - `apps/web/app/globals.css` contains **362 raw hex literals** across 6,993 lines.
   - `apps/web/components/brand/avatar-logo.tsx:14` hardcodes `bottomPerak = '#D8D3C8'`, whereas `packages/ui/tokens.css:13` defines `--perak: #e6e2d8`.
   - `apps/web/components/brand/split-a-graphics.tsx` hardcodes `#CE1126`, `#E6E2D8`, `#ECE8DF`, `#111214`, `#18191D`, `#B5B7BD`, `#FF5A6A` inside inline SVG attributes instead of semantic tokens.
   - Legacy class/token names `.orange-dot`, `.button-acid`, `--acid`, `--orange` persist across `tokens.css`, `globals.css`, `[locale]/page.tsx`, and `[locale]/[...slug]/page.tsx`.

3. **Build, Test & Environment Gaps (`P0`):**
   - Zero `.env.example` exists despite codebase reading **10 Web env vars** (`APP_URL`, `GEMINI_API_KEY`, `RADAR_API_URL`, `EISP_API_URL`, `EISP_API_TOKEN`, `CALO_API_URL`, `CALO_RPM_LIMIT`, `CALO_DAILY_LIMIT`, `NEXT_PUBLIC_DB_PROVIDER`, `NEXT_PUBLIC_CONTACT_EMAIL`) and **13 Go field daemon env vars** (`RADAR_SESSION_SECRET`, `RADAR_LISTEN_ADDR`, `RADAR_DATA_FILE`, `RADAR_MIKROTIK_URL`, `RADAR_MIKROTIK_USER`, `RADAR_MIKROTIK_PASSWORD`, `RADAR_POLL_INTERVAL_SECONDS`, `RADAR_SETUP_PASSWORD`, `RADAR_RESET_PASSWORD`, `EISP_LISTEN_ADDR`, `EISP_DATA_FILE`, `EISP_RADAR_URL`, `EISP_RADAR_TOKEN`).
   - `package.json:16` (`test:web`) omits `apps/web/lib/about-handbook.test.ts`, so running `npm run test:web` skips Handbook & Brand Asset Pack verification.
   - Zero CI/CD workflow exists to gate TypeScript lint, `firestore.rules` lint, Go tests (`go test ./...`), Web tests (`tsx --test`), and Next.js build.
   - **Client Boundary & Icon Footprint Audit:** Exactly **19 files** carry `'use client'` across `apps/web` (15) and `packages/db` (4 Firebase client adapters), and **13 files** import generic stroke icons from `lucide-react` (`ArrowUpRight`, `Search`, `Copy`, `Check`, `RotateCcw`, `Download`, `Trash2`, etc.), confirming the need for a bespoke `22°` AVATAR operational symbol layer alongside modular component splitting.

4. **Asset Pipeline Portability Defect (`P1`):**
   - `scripts/build-brand-pack.mjs:7` imports Next.js internal path `next/dist/compiled/@vercel/og/index.node.js`.
   - `scripts/build-brand-pack.mjs:15-19` reads absolute Debian/Ubuntu font paths (`/usr/share/fonts/truetype/liberation/LiberationSansNarrow-Bold.ttf`, `JetBrainsMono-Bold.ttf`), causing subtle typographic mismatch against web fonts (`Barlow Condensed` + `IBM Plex Mono`) and failing on macOS/Windows.

5. **Direct-to-Firestore Inquiry Rate-Limit Bypass (`P0`):**
   - `ContactForm` (`apps/web/components/site-shell.tsx`) calls `POST /api/inquiries` (which checks `inquiryIntakeRateLimiter`) and then calls `getOperationsProvider().inquiries.create(...)` from the browser.
   - Because `firestore.rules:188-194` permits public `create` on `/inquiries/{inquiryId}`, any external script using the public Firebase web config can write inquiries directly to Firestore without hitting `/api/inquiries`.

---

## 5. Cross-Document Traceability

- Visual & identity anomalies feed directly into [`VISUAL_DNA.md`](./VISUAL_DNA.md) and [`DESIGN_SYSTEM.md`](./DESIGN_SYSTEM.md).
- Backend, security, and state findings feed directly into [`TECHNICAL_BLUEPRINT.md`](./TECHNICAL_BLUEPRINT.md) and [`API_CONTRACTS.md`](./API_CONTRACTS.md).
- Every defect logged above is assigned a tracked Issue ID in [`TRANSFORMATION_ROADMAP.md`](./TRANSFORMATION_ROADMAP.md).

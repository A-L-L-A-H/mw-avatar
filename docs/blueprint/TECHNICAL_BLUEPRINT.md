# AVATAR — Technical Architecture Blueprint

**Date:** 2026-12-01  
**Scope:** Existing vs. target architecture, reuse/refactor/rewrite decisions, frontend/backend integration, token & asset pipelines, state durability, security hardening, performance budgets, testing, and deployment strategy.

---

## 1. Existing vs. Target Architecture

### Existing State (Verified via Forensic Audit)
- **Web (`apps/web`):** Next.js `16.4.6` (App Router, Turbopack), React `19`, Tailwind CSS `4.3.3`, Motion `14.14.0`, Firebase Web SDK `13.4.0`, `@google/genai` `3.6.1`.
- **Local Field Go Binaries (`apps/radar`, `apps/e-isp`):** Zero-dependency Go `1.23` HTTP servers & CLIs.
- **Drifted Go Binary (`apps/calo`):** Zero-dependency Go `1.23` router that currently leaks upstream vendor strings (`gemini-*`, `live-gemini`) and contradicts AVATAR's hosted-only public MoE policy.
- **Shared Packages:** `@avatar/db` (clean repository interfaces + Firebase & InMemory adapters) and `@avatar/ui` (CSS tokens used; React primitives unused; JSON manually synced).
- **State & Security Gaps:** `globalThis` ephemeral stores for workbenches/rate limiters; split-brain client-side Firestore inquiry write bypassing `/api/inquiries` rate limiting; hardcoded single owner email in `firestore.rules:32`; OS-dependent brand PNG generator; no `.env.example`; no CI/CD workflow.

### Target Architecture (Clean Multi-Runtime Boundary)
```
┌─────────────────────────────────────────────────────────────────────────┐
│                    AVATAR MONOREPO (TARGET STATE)                       │
├─────────────────────────────────────────────────────────────────────────┤
│  packages/ui (@avatar/ui)                                               │
│    tokens.json (W3C DTCG 2025.10 SoT) ──▶ build script ──▶ tokens.css   │
│    + React Primitives (consumed by apps/web) + bundled brand fonts      │
├─────────────────────────────────────────────────────────────────────────┤
│  packages/db (@avatar/db)                                               │
│    Domain types, validators, Repository interfaces, Firebase & Memory   │
│    adapters (imported via @avatar/db — zero relative ../../../../ hops) │
├─────────────────────────────────────────────────────────────────────────┤
│  apps/web (Next.js 16 App Router — Production Host on Port 3000)        │
│    ├── Modular CSS layers (app/styles/*) — zero raw hex drift           │
│    ├── Decomposed Feature Components (shell/, radar/, eisp/, calo/,     │
│    │   about/, admin/) consuming @avatar/ui primitives                  │
│    ├── Server-Side API Routes (/api/inquiries, /api/radar, /api/eisp,   │
│    │   /api/calo/*) with pluggable RateLimitStore (Memory / Upstash)    │
│    └── Hosted CALO MoE Router (zero vendor disclosure, server-only key) │
├─────────────────────────────────────────────────────────────────────────┤
│  Field Binaries (Strictly Local-First Go 1.23, Zero External Deps)      │
│    ├── apps/radar (MikroTik DNS/DHCP/Syslog Analytics Daemon)           │
│    └── apps/e-isp (Portable ISP Billing & QRIS Daemon riding RADAR)     │
│  [apps/calo deprecated/sanitized — CALO is hosted-only via apps/web]    │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 2. Reuse / Refactor / Rewrite Decision Matrix

| Area | Decision | Technical Rationale |
|---|---|---|
| `packages/db` (`@avatar/db`) | **REUSE** | Clean hexagonal repository pattern (`InquiryRepository`, `ProjectRepository`, `InMemoryOperationsAdapter`, `FirebaseOperationsAdapter`) with passing unit tests. Only fix relative import in `apps/web/lib/domain/operations.ts:1`. |
| `apps/radar` & `apps/e-isp` (Go 1.23) | **REUSE** | Zero-dependency Go architecture is ideal for MikroTik-adjacent STB/mini-PC deployment; already tested (`go test ./...`). |
| `apps/web/lib/{radar,eisp,calo}-engine.ts` | **REUSE** | Pure TypeScript domain engines decoupled from React UI and covered by `node:test`. |
| `apps/web/app/globals.css` (6,993L) | **REFACTOR** | Split into 7 modular CSS files under `apps/web/app/styles/`; replace 362 raw hex literals with semantic tokens; remove `--acid`/`--orange` aliases. |
| Monolithic React Workbenches (`radar`, `eisp`, `calo`, `about`, `site-shell`) | **REFACTOR** | Decompose 700–1,080-line components into focused sub-components consuming `@avatar/ui` primitives; keep all existing URL anchors & behavior intact. |
| `scripts/build-brand-pack.mjs` | **REFACTOR** | Replace Debian system fonts (`/usr/share/fonts/...`) with repo-local `Barlow Condensed` + `IBM Plex` `.ttf` assets and stable `satori`/`@resvg/resvg-js` or documented `@vercel/og` standalone dependency so PNG regeneration works on any OS. |
| `apps/calo` (Go local CLI) | **RETIRE / SANITIZE** | Product policy mandates CALO is strictly a hosted public MoE AI service with zero local binary and zero vendor leaks. Sanitize all vendor strings (`gemini-*`, `live-gemini`) or archive `apps/calo` out of public scripts (`package.json`) so there is zero policy conflict. |
| Inquiry Persistence Path | **HARDEN (Refactor)** | Add Firebase App Check enforcement on public Firestore `/inquiries` writes OR route public inquiry writes through server-side Admin SDK inside `POST /api/inquiries` so rate limiting cannot be bypassed. |
| Unused Dependencies (`@base-ui/react`, `class-variance-authority`, `shadcn`, `components.json`) | **REMOVE** | Zero imports across `apps/web`; removing trims dependency tree and eliminates template ambiguity. |

---

## 3. Token & Asset Pipeline Architecture

1. **Automated W3C DTCG Token Compiler (`scripts/build-tokens.mjs`):**
   - Reads `packages/ui/tokens.json` (W3C DTCG `2025.10`).
   - Emits `packages/ui/tokens.css` (light + dark CSS custom properties) and `packages/ui/src/tokens.ts` (typed JS constants for SVG/OG generation).
   - Verified in CI via `npm run tokens:check` (fails if generated CSS drifts from JSON).
2. **Portable Brand Asset Pack Pipeline (`scripts/build-brand-pack.mjs`):**
   - Imports colors directly from `packages/ui/src/tokens.ts` (fixes `#D8D3C8` vs `#E6E2D8` drift automatically).
   - Loads repo-vendored `Barlow Condensed` + `IBM Plex Sans` + `IBM Plex Mono` font files.
   - Outputs all 19 optimized PNGs into `apps/web/public/brand/pack/` with reproducible dimensions.
3. **Workspace Hygiene:**
   - Add `.playwright-cli/` to `.gitignore` and archive raw source JPGs (`src/assets/images/`) under `assets/raw/` (excluded from Next.js production bundle).

---

## 4. State Management & Serverless Durability Strategy

- **UI & Preferences State:**
  - Theme (`light`/`dark`): Cookie `avatar_theme` + SSR `<html data-theme class="dark">` (zero hydration flash).
  - Locale (`id`/`en`): Cookie `avatar_locale` + Next.js `proxy.ts` `x-app-locale` header.
  - Onboarding Progress: Browser `localStorage` (`avatar_onboarding_v1`) with pure helper functions in `lib/about-handbook.ts`.
- **Workbench & Rate-Limit State:**
  - **Local / Single-Node Mode:** Current `globalThis` memory store works out of the box with zero external infra.
  - **Multi-Instance / Hosted Production Target:** Abstract `RateLimitStore` interface in `apps/web/lib/security/rate-limit.ts` so production deployments can swap in Redis/Upstash via `RATE_LIMIT_REDIS_URL` without touching route handlers. Clearly label workbench simulator state as ephemeral session demo when `RADAR_API_URL` / `EISP_API_URL` are unset.

---

## 5. Security, Performance & Testing Engineering

### Security Architecture
- **SSRF Protection:** Retain hardened `validateRadarDaemonUrl` blocking cloud metadata (`169.254.169.254`, `metadata.google.internal`, `fd00:ec2::254`), unspecified (`0.0.0.0`, `::`), link-local (`fe80::/10`), and IPv4-mapped IPv6 targets (`::ffff:169.254.*`).
- **Security Headers (`apps/web/next.config.mjs`):** Keep `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Strict-Transport-Security`, `Permissions-Policy`; add a tested `Content-Security-Policy` header in P5 compatible with Next.js inline scripts/JSON-LD and Firebase Auth popups.
- **RBAC Governance (`firestore.rules`):** Maintain default-deny safety net and anti-update-gap schema guards; plan migration from hardcoded single email (`firestore.rules:32`) to explicit `/admins/{uid}` bootstrap + Firebase Auth custom claims (`admin: true` / `owner: true`) while preserving existing owner access seamlessly.
- **Secrets Discipline:** Create `.env.example` documenting all 9 environment variables with safe empty/placeholder defaults; keep `GEMINI_API_KEY` and `EISP_API_TOKEN` strictly server-side (never `NEXT_PUBLIC_*`).

### Performance Budgets (Target Production Metrics)
- **LCP (Home & Product Pages):** `< 1.8s` on 4G Fast (preloaded Google Fonts via `next/font`, zero blocking WebGL, optimized Next.js `<Image>`).
- **CLS:** `< 0.05` (explicit width/height on all images, zero unreserved font shifts).
- **First-Visit Shutter:** Max `940ms` total, skippable at `0ms` via click/`Esc`/`Space`, auto-bypassed on `prefers-reduced-motion` and `?autostart=1`.
- **JS Bundle Discipline:** Keep landing pages (`/[locale]`, `/services/*`, `/workshop`) Server Components with Client Components pushed strictly to leaf islands (`LivingHeroHeadline`, `SplitAMonolith`, `KineticPrincipleRibbon`, `SiteHeader`).

### Testing & CI/CD Strategy (`.github/workflows/ci.yml`)
1. **Unit & Domain Tests:** Fix root `package.json` `test:web` to include `about-handbook.test.ts` (all 6 TS suites) + `npm run test:db` + Go tests (`apps/radar` & `apps/e-isp`).
2. **Security & Static Analysis:** `npm run lint` (`tsc --noEmit`), `npm run rules:lint` (`eslint firestore.rules`), `npm run tokens:check`, and dependency audit (`bun audit` / `npm audit`).
3. **Production Build Gate:** `npm run build` (verifies SSG static params across all 26 bilingual routes).
4. **Browser E2E & Visual Smoke (Playwright):** Automated script verifying `0 console errors`, `0 broken images`, `0 horizontal overflow` at `1440×900` (light & dark) and `390×844` (mobile), plus zero vendor-string leakage on `/products/calo` and `/api/calo/*`.

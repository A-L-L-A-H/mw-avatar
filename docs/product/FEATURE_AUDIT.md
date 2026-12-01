# AVATAR — COMPLETE FEATURE FORENSIC AUDIT

**Date**: 2026-12-01  
**Scope**: Full monorepo inventory (`apps/web`, `apps/radar`, `apps/e-isp`, `apps/calo`, `packages/ui`, `packages/db`, `firestore.rules`, `scripts/*`).  
**Evidence Rule**: Every entry cites verified source files, API endpoints, permissions, test coverage, and observed gaps. Usage analytics are honestly marked **`UNMEASURED`** wherever custom funnel instrumentation does not exist yet (only basic production pageviews via `@vercel/analytics/next` in `apps/web/app/layout.tsx:129` are mounted).

---

## 1. Classification Summary

| Classification | Count | Features |
| :--- | :---: | :--- |
| **Keep** | 4 | Bilingual Routing & Editorial Home (`/[locale]`), Service Directory & Detail Playgrounds, Interactive Identity Specimen Sheet (`/brand-studies`), `@avatar/ui` 5-Layer W3C DTCG Token Compiler |
| **Improve** | 9 | RADAR Web Workbench & Go Engine Bridge, E-ISP Portable Billing & QRIS Terminal, CALO Public MoE Playground & OpenAI-Compatible API, Public Contact & Brief Intake, Admin Inquiries Triage & Notes, Admin Projects/Tasks/Activity, About Handbook & Interactive Onboarding, 19-PNG Brand Asset Pack, Global `/` Workshop Quick-Jump Palette |
| **Consolidate** | 2 | CALO Deployment Boundary (`apps/calo` standalone Go binary vs hosted `/api/calo/*`), Duplicate Domain/Repository Shims (`apps/web/lib/domain` + `apps/web/lib/repositories` vs `packages/db`) |
| **Rebuild** | 1 | Server-Side Inquiry Persistence & Rate-Limiting Pipeline (`/api/inquiries` + Firestore client write split) |
| **Replace** | 1 | Shared Process-Wide Mutable Demo State (`globalThis.__avatarRadarState` & `__avatarEispState`) → Session-Isolated Sandbox State |
| **Remove (With Impact Analysis)** | 1 | Public Unauthenticated `action: "reset-key"` Quota Bypass Endpoint in `/api/calo/route.ts:113-125` |
| **Missing (Critical Gaps)** | 5 | Owner Admin Team & RBAC Management UI (`/admin` Tab 03), Public Inquiry Reference Status Lookup (`AVT-XXXXXX`), E-ISP Cash-via-Technician & MDR Fee Reconciliation, RADAR Go Phase-5 Web Bridge (Router Health / Environment Monitor), Custom Product Funnel Analytics & Admin Alert Webhooks |

---

## 2. Full Forensic Feature Inventory

### F-01 · Bilingual Editorial Home & Manifesto (`/[locale]`)
- **Purpose**: Introduce AVATAR's workshop posture (*"Agak Nakal, Kerja Kelar"*), 4 services, 3 products, handbook, and contact entry.
- **Target Role**: Prospective clients, RT/RW Net operators, developers, partners.
- **User Problem & Value**: Cuts through generic agency fluff; immediately communicates technical capability and ethical boundaries.
- **Entry Point & Workflow**: `/` → middleware redirects to `/en` or `/id` → Hero + Split-A Monolith → Principle Ribbon → Manifesto → Services → RADAR/E-ISP/CALO → Workshop → Closing CTA.
- **Implementation Evidence**: `apps/web/app/[locale]/page.tsx`, `apps/web/lib/i18n.ts`, `apps/web/components/brand/split-a-graphics.tsx`, `apps/web/components/brand/avatar-motion.tsx`.
- **Dependencies**: `@avatar/ui` (`AvatarSectionKicker`), `next/image` (Risograph PNGs), `motion/react`.
- **Permissions**: Public read.
- **Tests & Reliability**: Verified via Next.js static generation (`generateStaticParams`) + Playwright Visual QA (`0` console errors, `0px` overflow).
- **Usage Evidence**: Production `@vercel/analytics` pageviews only; CTA click-through rates `UNMEASURED`.
- **Limitations / Tech Debt**: Minor residual `--orange`/`--acid` CSS rules in `globals.css` (mapped via aliases).
- **Classification**: **KEEP**.

---

### F-02 · Workshop Services Showcase (`CONNECT / HOST / BUILD / RUN`)
- **Purpose**: Detail AVATAR's 4 field disciplines with scoped inquiry deep links (`?topic=connect|host|build|run`).
- **Target Role**: SMB owners, IT managers, founders needing infrastructure/software work.
- **User Problem & Value**: Clarifies concrete deliverables without forcing a discovery call first.
- **Entry Point**: `/[locale]/services` & `/[locale]/services/[discipline]`.
- **Implementation Evidence**: `apps/web/app/[locale]/[...slug]/page.tsx:321-385`, `apps/web/lib/i18n.ts`.
- **Tests**: Covered by `resolveContactTopic` tests in `apps/web/lib/workshop-utils.test.ts`.
- **Limitations**: No interactive scope estimator or reference architecture checklists per service.
- **Classification**: **KEEP**.

---

### F-03 · RADAR Network Visibility Workbench & Go Engine (`FILE 001`)
- **Purpose**: Privacy-respecting MikroTik DNS/DHCP/SNI log analytics, domain classification, RouterOS script generation, and JSON/CSV/Markdown reporting.
- **Target Role**: Network admins, RT/RW Net operators, office IT leads.
- **User Problem & Value**: Answers "who is active and eating bandwidth?" locally without decrypting HTTPS/chats or paying for heavy cloud NMS.
- **Entry Point**: `/[locale]/products/radar#workbench` + Go binary `apps/radar/cmd/radar`.
- **Implementation Evidence**: `apps/web/components/radar-workbench.tsx`, `apps/web/app/api/radar/route.ts`, `apps/web/lib/radar-engine.ts`, `apps/radar/internal/**`.
- **API & Data**: `GET/POST /api/radar` (proxies to `RADAR_API_URL` if configured via SSRF-guarded `validateRadarDaemonUrl`, else uses local TS mirror).
- **Business Rules**: Max `500` lines/ingest, max `2000` stored observations, max `253` char domain, formula-injection sanitization on CSV export, never inspects payload/chat content.
- **Permissions**: Web workbench is public (rate-limited via `radarWriteRateLimiter`); Go daemon `apps/radar/internal/server/http.go` enforces Bearer session auth once superuser setup completes.
- **Tests & Reliability**: Strong pure-logic tests (`apps/web/lib/radar-engine.test.ts` + Go tests `apps/radar/internal/**/*_test.go`).
- **Limitations, Risks & Tech Debt**:
  1. **Shared mutable singleton (`globalForRadar.__avatarRadarState`)**: One visitor's ingest/reset mutates another concurrent visitor's view!
  2. **Disconnected Phase-5 Go Features**: `apps/radar/internal/server/http.go:59-67` implements `/api/v1/setup/*`, `/api/v1/auth/*`, `/api/v1/routers`, `/api/v1/routers/test`, and `/api/v1/environment`, none of which are surfaced in `apps/web`.
  3. **No RouterOS v7 REST API collector mode**: Relies on syslog/CSV/legacy polling without native RouterOS v7 JSON REST endpoint presets.
- **Classification**: **IMPROVE** (and **REPLACE** shared global state with session-scoped sandbox).

---

### F-04 · E-ISP Portable ISP Billing & EMVCo QRIS Terminal (`FILE 002`)
- **Purpose**: Portable ISP billing riding on RADAR: multi-POP MikroTik subscriber sync, monthly invoicing, EMVCo CRC16-CCITT QRIS checkout, auto-unisolate on payment, polite WhatsApp receipt copy, and `.rsc` RouterOS execution packs.
- **Target Role**: Indonesian RT/RW Net & Mini-ISP operators (20–500 subscribers).
- **User Problem & Value**: Eliminates monthly cloud RADIUS/VPS subscription tax and CGNAT public-IP headaches; runs on a laptop/mini-PC/Armbian STB anytime.
- **Entry Point**: `/[locale]/products/e-isp#workbench` + Go binary `apps/e-isp/cmd/eisp`.
- **Implementation Evidence**: `apps/web/components/eisp-workbench.tsx`, `apps/web/app/api/eisp/route.ts`, `apps/web/lib/eisp-engine.ts`, `apps/e-isp/internal/eisp/ledger.go`.
- **API & Data**: `GET/POST /api/eisp` (proxies to `EISP_API_URL` with optional `EISP_API_TOKEN`, else TS simulator). Go binary persists to atomic local JSON ledger (`sync.RWMutex`).
- **Business Rules**: Requires RADAR for router discovery; QRIS `PAID` automatically queues `RESTORE` (`AUTO_QRIS`) for `ISOLATED` subscribers; RouterOS command generator strips shell/injection tokens.
- **Permissions**: Web simulator public (rate-limited via `eispWriteRateLimiter`); Go daemon optionally Bearer-protected.
- **Tests & Reliability**: Solid unit tests (`apps/web/lib/eisp-engine.test.ts` + `apps/e-isp/internal/eisp/ledger_test.go`).
- **Limitations, Risks & Tech Debt**:
  1. **Shared mutable singleton (`globalForEisp.__avatarEispState`)**: Concurrent web visitors overwrite each other's presets and QRIS settlements.
  2. **No Cash-via-Technician / Partial Payment Ledger**: Field research shows Indonesian RT/RW Net operators struggle heavily with cash handed to field technicians and mismatched QRIS nominal/MDR fees.
  3. **No Real Payment Gateway Webhook Verification**: QRIS resolution is currently simulated (`qris-resolve` manual trigger) without HMAC-verified webhook adapter specs (Midtrans/Xendit/Duitku/BSI/BCA mutasi).
  4. **No Isolir Rollback Script or Dry-Run Diff**: Batch `isolate-overdue` executes directly without generating a 1-click `.rsc` rollback bundle or pre-flight count confirmation gate.
- **Classification**: **IMPROVE** (and **REPLACE** shared global state).

---

### F-05 · CALO Public MoE AI Gateway & Playground (`FILE 003`)
- **Purpose**: Public hosted Mixture-of-Experts (MoE) AI router exposing 5 specialist personas (`calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, `penipu-halu`) via Web Playground and OpenAI-compatible API (`/api/calo/v1/chat/completions`, `/api/calo/v1/models`).
- **Target Role**: Indonesian developers, copywriters, makers, and hobbyists needing zero-card instant OpenAI-compatible testing.
- **User Problem & Value**: Instant free guest key (`calo-guest-xxxx`), transparent failover routing trace, specialist Indonesian/English tone without vendor lock-in.
- **Entry Point**: `/[locale]/products/calo#playground`, `POST /api/calo/v1/chat/completions`, `GET /api/calo/v1/models`.
- **Implementation Evidence**: `apps/web/components/calo-playground.tsx`, `apps/web/app/api/calo/route.ts`, `apps/web/app/api/calo/v1/**`, `apps/web/lib/calo-engine.ts`, `apps/web/lib/calo-server.ts`.
- **Business Rules**: `6 RPM` / `30 req/day` per guest key, max `CALO_MAX_PROMPT_CHARS`, automatic primary → fallback MoE lane failover, zero external AI vendor disclosure in UI/headers/responses (`X-Calo-Expert-Lane`, `X-Calo-Failover`).
- **Tests & Reliability**: Covered by `apps/web/lib/calo-engine.test.ts` (including vendor-leak guard).
- **Limitations, Risks & Tech Debt**:
  1. **CRITICAL SECURITY/ABUSE BUG**: `POST /api/calo` with `{ action: "reset-key", guestKey }` (`apps/web/app/api/calo/route.ts:113-125`) resets ANY guest key's rate limit counter without authentication — allowing trivial infinite quota bypass!
  2. **In-Memory Rate Limiter Only**: `CaloRateLimiter` in `globalForCalo.__avatarCaloStore` loses state across serverless instances/restarts and tracks RPM only (not TPM/token budgets).
  3. **Policy Contradiction (`apps/calo` Go directory)**: Standalone `apps/calo` Go app remains in repository and `package.json` scripts (`calo:build`, `calo:serve`) despite explicit product policy that CALO is strictly a hosted public MoE service with no local app distributed.
  4. **No SSE Streaming (`stream: true`)**: OpenAI SDK clients requesting `stream: true` receive non-streamed JSON, breaking streaming chat UIs.
- **Classification**: **IMPROVE** (core hosted gateway) + **REMOVE** public `reset-key` bypass + **CONSOLIDATE** (retire/archive local `apps/calo` distribution references while keeping internal server routing clean).

---

### F-06 · Public Contact & Project Brief Intake (`/[locale]/contact` + `/api/inquiries`)
- **Purpose**: Capture structured inquiries (`contact`, `project_proposal`, `collaboration`, `partnership`, `general`) with topic pre-fill (`?topic=`), honeypot anti-spam, and `AVT-XXXXXX` reference code.
- **Target Role**: Prospective clients, partners, workshop visitors.
- **Implementation Evidence**: `ContactForm` in `apps/web/components/site-shell.tsx`, `apps/web/app/api/inquiries/route.ts`, `apps/web/lib/domain/operations.ts`, `firestore.rules:185-212`.
- **Permissions**: Public `create` only with forced `status: 'new'`, `priority: 'medium'`, `assignedTo: ''`; zero public read/update/delete.
- **Tests**: `apps/web/lib/domain/operations.test.ts`, `packages/db/src/__tests__/repository.test.ts`.
- **Limitations, Risks & Tech Debt**:
  1. **Split Validation/Persistence Vulnerability**: `/api/inquiries` validates + checks in-memory rate limit, then returns `{ validated }` to the browser to perform the Firestore write client-side! Bots can bypass `/api/inquiries` and hit Firestore `create` directly; serverless cold starts wipe rate limits.
  2. **Zero Post-Submit Visibility**: After getting `AVT-XXXXXX`, visitors have no way to check if their brief was received, reviewed, or assigned without emailing manually.
  3. **Zero Admin Alerting**: Submissions sit silently in Firestore until an admin manually opens `/admin`.
- **Classification**: **REBUILD** (unify server-side intake + idempotency key + owner alert webhook + optional public reference tracker).

---

### F-07 · Internal Admin Operations Console (`/[locale]/admin`)
- **Purpose**: Authenticated workspace for triaging inquiries, managing private follow-up notes, converting qualified inquiries into projects, tracking project tasks/milestones, and logging append-only project activity.
- **Target Role**: AVATAR Owner (`owner`) and verified team admins (`admin`).
- **Implementation Evidence**: `apps/web/components/admin/admin-shell.tsx`, `inquiries-panel.tsx`, `projects-panel.tsx`, `packages/db/src/adapters/firebase/*`, `firestore.rules`.
- **Permissions**: Firebase Google Auth + verified email + (`isOwnerEmail()` OR active `/admins/{uid}` doc). Enforced server-side in `firestore.rules`.
- **Tests**: Repository & domain tests in `packages/db/src/__tests__/repository.test.ts` and `apps/web/lib/domain/operations.test.ts`.
- **Limitations, Risks & Tech Debt**:
  1. **Non-Atomic Inquiry → Project Conversion (`admin-shell.tsx:416-443`)**: Two separate writes (`createProject` then `updateInquiry`) with no duplicate guard (`sourceInquiryId` check) and no automatic audit note. Double-clicks create duplicate projects!
  2. **Missing Admin RBAC UI**: `firestore.rules:164-180` supports full `admins/{adminId}` CRUD for `owner`, yet there is NO UI to invite/deactivate/promote admins (owner must edit Firestore Console manually!).
  3. **Schema Drift on Disciplines (`firestore.rules:120`)**: Valid project disciplines allow `['connect', 'host', 'build', 'run', 'radar', 'mixed']` — missing `'e-isp'` and `'calo'`.
  4. **No Bulk Triage, CSV Export, or Follow-Up Due Reminders**: Every inquiry must be clicked and updated one-by-one.
- **Classification**: **IMPROVE**.

---

### F-08 · About Handbook, Interactive Onboarding & 19-PNG Brand Pack (`/[locale]/about`)
- **Purpose**: Unified narrative explaining AVATAR, RADAR/E-ISP/CALO MoE map, dual-layer interactive user-to-admin onboarding checklist (`localStorage` + JSON export/import), and downloadable 19-PNG Risograph/logo asset pack.
- **Target Role**: First-time visitors, evaluators, new team admins, press/partners.
- **Implementation Evidence**: `apps/web/components/about/about-handbook-view.tsx`, `brand-asset-pack.tsx`, `apps/web/lib/about-handbook.ts`, `scripts/build-brand-pack.mjs`.
- **Tests**: `apps/web/lib/about-handbook.test.ts` (5 tests passing, verifies zero CALO vendor leaks and valid PNG manifest).
- **Limitations**:
  1. Static PNG files in `public/brand/pack/` need regeneration via `node scripts/build-brand-pack.mjs` whenever `#E6E2D8` Perak Kapur or emblem geometry updates (script fixed in Prompt 03; no automated CI check on PNG staleness).
  2. Onboarding progress is browser-local only (cannot share completed admin onboarding readiness with Owner).
- **Classification**: **IMPROVE**.

---

### F-09 · Interactive Identity Specimen Sheet (`/[locale]/brand-studies`) & `@avatar/ui`
- **Purpose**: Live museum-grade design system bench verifying 5-layer W3C DTCG tokens, Logo Matrix, Dual Light/Dark optical ladders, 6 bespoke `22°` glyphs, interactive component states, and motion cadence.
- **Implementation Evidence**: `apps/web/components/brand/identity-specimen.tsx`, `packages/ui/*`, `scripts/build-tokens.mjs`.
- **Tests**: `packages/ui/src/__tests__/tokens.test.ts` (5/5 pass) + `npm run tokens:check` + Playwright 2-round visual QA pass.
- **Classification**: **KEEP**.

---

### F-10 · Global `/` Quick-Jump Palette, Theme Toggle & Locale Switch
- **Purpose**: Keyboard-first navigation (`/` shortcut, multi-token code/keyword search including hidden `99` Brand Studies), Light/Dark cookie theme toggle, `id`/`en` switching.
- **Implementation Evidence**: `apps/web/components/site-shell.tsx` (718 lines monolith), `apps/web/lib/workshop-utils.ts`.
- **Tests**: `filterQuickRoutes` tested in `apps/web/lib/workshop-utils.test.ts`.
- **Limitations**: `site-shell.tsx` bundles Header, Footer, Quick-Jump Palette, Theme Toggle, and Contact Form into a single 718-line Client Component, inflating client JS across every route.
- **Classification**: **IMPROVE** (decompose monolith cleanly in Prompt 05/engineering phase).

---

### F-11 · Workshop Field Notes (`/[locale]/workshop`)
- **Purpose**: Curated engineering essays/experiments from the 06°S bench.
- **Implementation Evidence**: `apps/web/app/[locale]/[...slug]/page.tsx`, `apps/web/lib/i18n.ts`.
- **Limitations**: Static hardcoded copy in `i18n.ts`; no filter by topic or direct link to live benchmarks/runbooks.
- **Classification**: **KEEP** (light enhancement later in P3).

---

### F-12 · Duplicate Repository & Domain Layers (`apps/web/lib/*` vs `packages/db`)
- **Implementation Evidence**: Both `apps/web/lib/domain/operations.ts` + `apps/web/lib/adapters/firebase/*` AND `packages/db/src/*` exist in the workspace.
- **Risk**: Updating an entity rule (e.g., adding `'e-isp'`/`'calo'` disciplines or idempotency fields) in one copy can drift from the other.
- **Classification**: **CONSOLIDATE** into `@avatar/db` as the single source of truth.

---

## 3. Removal Impact Analysis (Mandatory Gate)

| Target for Removal / Retirement | Impact Analysis | Safe Migration Path |
| :--- | :--- | :--- |
| **`POST /api/calo` `{ action: "reset-key" }`** (`apps/web/app/api/calo/route.ts:113-125`) | **Low negative user impact, HIGH security gain.** Only used by a "Reset" button in the playground UI; allows any public script to defeat the 6 RPM / 30 daily quota infinitely. | Replace UI "Reset Quota" button with **"Mint Fresh Guest Key"** (`mint-key`, IP-throttled to max 3 keys/hour/IP) and remove `reset-key` completely from production route. |
| **Local `apps/calo` CLI distribution references** (`package.json` `calo:*` scripts & `apps/calo/` public docs) | **Zero breaking impact on public users.** Public CALO users already call `/api/calo/v1/*`. Removing local distribution promises eliminates policy contradiction (CALO is strictly a hosted public MoE service). | Archive `apps/calo` as internal reference or mark strictly internal-only gateway; remove any public copy suggesting local CALO binary installation (already verified clean in `about-handbook.test.ts`). |

# AVATAR — End-to-End User Journeys, Onboarding & State Matrix

**Date:** 2026-12-01  
**Scope:** Five primary persona journeys, unified User-to-Admin onboarding progression, desktop vs mobile interaction adaptations, and exhaustive system state specifications (Empty, Loading, Error, Offline/Fallback, Success).

---

## 1. Core Persona Journeys

### Journey 01 — Network Engineer / Sysadmin Evaluating RADAR
1. **Entry:** Lands on `/id` or directly on `/id/products/radar` via search/link.
2. **Trust Calibration:** Reads *"Tau polanya, nggak kepo isinya"* + `RadarSchematic` confirming zero HTTPS decryption and zero cloud phone-home.
3. **Hands-On Proof (`#workbench`):** Picks one of 3 real-world MikroTik presets (*Studio Kreatif*, *Kantor 20 Orang*, *Lab Rumah*) → clicks Ingest → inspects live device table, bandwidth share, and domain categories → renames an unrecognized IP to a human owner label → tests the interactive domain classifier → copies generated RouterOS v7 syslog script → exports Markdown/CSV/JSON report.
4. **Handoff:** Either runs `apps/radar` locally (`go run ./cmd/radar serve`), explores the `RADAR × E-ISP` strip, or clicks `Ask about RADAR` → `/id/contact?topic=radar`.

### Journey 02 — RT/RW Net / Local ISP Operator Evaluating E-ISP
1. **Entry:** Arrives from `/products` or `/products/radar` bundle banner onto `/id/products/e-isp`.
2. **Mental Model Check:** Immediately grasps the explicit architecture rule: *"E-ISP is standalone portable billing riding on RADAR's router eyes — zero VPS tax."*
3. **Interactive Billing Proof (`#workbench`):** Selects preset (*RT/RW 3 POP*, *Kos Hotspot*, or *Tanggal 20*) → clicks Sync Routers via RADAR → generates monthly invoices → triggers EMVCo QRIS checkout (`CRC16` verified) → simulates `PAID` settlement → watches isolated subscriber automatically transition to `ACTIVE` with queued `/ppp secret` restore job → copies humane WhatsApp receipt & downloads `.rsc` pack.
4. **Conversion:** Clicks `Ask about RADAR × E-ISP` → `/id/contact?topic=e-isp`.

### Journey 03 — Developer / Builder Integrating CALO Public MoE AI
1. **Entry:** Presses `/` → types `calo` → hits `Enter` → lands on `/id/products/calo`.
2. **Clarity Check:** Sees transparent positioning: hosted public MoE AI service, no local app required, 5 specialist personas (`calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, `penipu-halu`), fair free cap (`6 RPM` / `30/day`).
3. **Live Experiment (`#playground`):** Auto-mints instant `calo-guest-*` key → selects `dukun-kode` or `penipu-halu` → sends prompt → toggles **"Simulate Primary Lane Outage"** to verify live automatic MoE failover → inspects `X-Calo-Expert-Lane`, `X-Calo-Failover`, and latency trace → copies OpenAI-compatible `cURL` or JS SDK snippet pointing to `/api/calo/v1/chat/completions`.

### Journey 04 — Prospective Client / Partner / Collaborator
1. **Entry:** Lands on `/id` → absorbs Manifesto & 4 Services (`CONNECT`, `HOST`, `BUILD`, `RUN`) → visits `/id/about` Handbook to understand AVATAR's story, working principles, and downloads official PNG marks from `#asset-pack` for proposals/slides.
2. **Brief Submission (`/id/contact`):** Fills structured brief (Name, Email, Organization, Category, Topic, Optional Scope/Budget/Timeline, Message) → submits → receives instant `REF · AVT-XXXXXX` confirmation (or uses one-click **Open email draft** / **Copy brief** offline fallbacks).

### Journey 05 — AVATAR Admin / Owner Operating the Console (`/admin`)
1. **Entry:** Presses `/` → selects `AD` (`Admin — Operations Console`) → lands on `/id/admin`.
2. **Authentication & RBAC Verification:** Signs in via Google (`Firebase Auth`) → client verifies `email_verified === true` and active allowlist entry in `/admins/{uid}` (or verified owner) → unlocks tabbed `Inquiries` & `Projects` workspace.
3. **Triage-to-Delivery Loop:** Filters inquiries by status/search → uses keyboard (`Tab` + `Enter`/`Space`) to inspect brief → updates status (`new` → `reviewing` → `qualified`) & priority → logs private follow-up note in `/inquiries/{id}/notes` → clicks **Convert to Project** → manages tasks/milestones & append-only activity log under `/projects/{id}`.

---

## 2. Unified User-to-Admin Onboarding Flow (`/about`)

Implemented as a dual-layer interactive progression on `/about` (persisted via `localStorage` with progress bars):
1. **Stage 1 — Visitor Discovery (`01`):** Understand AVATAR's `06°S` identity, privacy ethics, and product boundaries (local RADAR/E-ISP vs hosted CALO MoE).
2. **Stage 2 — Hands-On Product Trial (`02`):** Run at least one live workbench (RADAR log ingest, E-ISP QRIS settlement, or CALO guest key prompt) and verify mode transparency.
3. **Stage 3 — Brief Intake & Brand Kit (`03`):** Use `?topic=` deep-link intake on `/contact` or grab verified PNG assets from `#asset-pack`.
4. **Stage 4 — Local Field Deployment (`04`):** Build and launch `apps/radar` / `apps/e-isp` Go binaries on local MikroTik-adjacent hardware and configure `RADAR_API_URL` / `EISP_API_URL`.
5. **Stage 5 — Admin RBAC Activation (`05`):** Provision verified Google account in Firestore `/admins/{uid}`, validate `firestore.rules` with `npm run rules:lint`, sign into `/admin`, and execute first inquiry-to-project conversion.

---

## 3. System State Matrix (Every Surface Covered)

| State | Visual & Interaction Contract | Concrete Implementation Locations |
|---|---|---|
| **Initial Entry / Route Load** | First-visit 940ms Leica Split-A shutter (`Escape`/`Space`/`Click` instant skip, `prefers-reduced-motion` instant bypass); subsequent navigations trigger 380ms `22°` slash + `app/loading.tsx` Split-A shutter spinner. | `components/brand/avatar-motion.tsx`, `app/loading.tsx` |
| **Empty State** | Standardized `AvatarEmptyState` (`@avatar/ui`) with monospace kicker, honest explanation, and 1 concrete primary action (e.g., *"Load Creative Studio Preset"*, *"Mint Guest Key"*, *"Create First Project"*). Zero generic ghost illustrations. | Workbenches, Admin tables, `/` Palette zero-match state |
| **Loading / Busy State** | Inline `AvatarSplitSpinner` (3 oscillating `22°` Merah/Perak bars) inside disabled submit button + `aria-busy="true"` on container. Never blocks unrelated sections. | `ContactForm`, RADAR ingest, E-ISP QRIS settle, CALO prompt, Admin mutations |
| **Simulator / Preview Mode** | Explicit monochrome/Perak hardware mode indicator (`LOCAL MIRROR`, `PORTABLE SIMULATOR`, `MoE PREVIEW` vs `LIVE GO DAEMON` / `MoE LIVE`) so users always know whether mutations are in-memory or backed by live services. | `RadarWorkbench`, `EispWorkbench`, `CaloPlayground` |
| **Validation / Rate-Limit Error (`400` / `429`)** | Inline `role="alert"` Sang Saka Merah hairline banner with field-specific reason and exact `Retry-After` countdown seconds. Preserves user's typed input—never wipes forms. | `/contact`, `/api/calo`, `/api/radar`, `/api/eisp` |
| **Server / Unexpected Error (`500` / Crash)** | Branded `app/error.tsx` Split-A recovery screen with one-click `reset()` retry + direct doors to Home and Products. Zero raw stack traces leaked to users. | `apps/web/app/error.tsx` |
| **Not Found (`404`)** | Branded `app/not-found.tsx` (`ERROR · 404`, Sang Saka Merah + Perak Kapur) offering direct doors to Home, RADAR, E-ISP, CALO MoE, and About Handbook. | `apps/web/app/not-found.tsx` |
| **Unauthorized (`403` Admin)** | Clear RBAC gate screen in `AdminShell` explaining verified Google Sign-In requirement + Sign Out switch—never flashes protected inquiry/project DOM prior to role confirmation. | `apps/web/components/admin/admin-shell.tsx` |
| **Success State** | Crisp green (`--status-ok`) hairline status banner with `role="status"`, concrete reference ID (`REF · AVT-...`), or live ledger row highlight + optional clipboard copy button. | `ContactForm`, E-ISP QRIS PAID, Admin conversions |

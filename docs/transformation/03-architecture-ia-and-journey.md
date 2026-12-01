# AVATAR Total Product Transformation — Information Architecture, User Journey & Technical Review

> **Deliverables Covered**: Deliverable 6 (Information Architecture), Deliverable 7 (Complete User Journey), Deliverable 10 (Technical Architecture Review), & Deliverable 11 (API & Data Contract Review)

---

## DELIVERABLE 6 — INFORMATION ARCHITECTURE

### 6.1 Bilingual Route Topology (`/id/*` and `/en/*`)
Middleware (`apps/web/proxy.ts`) detects `avatar_locale` cookie or `Accept-Language` and routes cleanly to `/id` or `/en`, setting the `x-app-locale` header so SSR `<html lang>` matches without hydration flicker.

```text
/ (redirect → /id or /en)
├── /[locale]                         # Home: Split-A Hero, Manifesto, 4 Services, RADAR + Risograph E-ISP/CALO Plates, Workshop + Handbook Bridge
├── /[locale]/products                # Product Catalog: RADAR (001), E-ISP (002), RADAR×E-ISP Bundle, CALO MoE (003)
│   ├── /[locale]/products/radar      # RADAR Live Workbench (Ingest, Domain Classifier, Usage Report, RouterOS v7 Generator)
│   ├── /[locale]/products/e-isp      # E-ISP Live Portable Workbench (RADAR Sync, Billing, EMVCo QRIS Simulator, Offline Queue)
│   └── /[locale]/products/calo       # CALO Public MoE Playground (5 Specialist Personas, Guest Key Mint, Failover Switch, OpenAI Snippets)
├── /[locale]/services                # 4 Workshop Disciplines Directory
│   └── /[locale]/services/{connect|host|build|run}
├── /[locale]/workshop                # Field Notes Ledger & Open Bench Slot
├── /[locale]/about                   # Unified Monograph: Story (#story), Ecosystem & MoE (#ecosystem), User Onboarding (#user-onboarding), Admin Onboarding (#admin-onboarding), 19 PNG Brand Pack (#asset-pack)
├── /[locale]/contact                 # Public Inquiry Intake (Firestore + API validation + Mailto/Copy fallbacks, ?topic= deep-linking)
├── /[locale]/admin                   # Private Operations Console (Firebase Auth + RBAC: Inquiries, Private Notes, Projects, Tasks)
└── /[locale]/brand-studies           # Hidden Archival Split-A Geometry Study (discoverable via `/` Index Code 99)
```

### 6.2 Search & Crawler Architecture
- **`/sitemap.xml`** (`apps/web/app/sitemap.ts`): Now exports all 13 public bilingual routes (**26 localized URLs**) including `products/e-isp` and `products/calo` with `hreflang` alternates.
- **`/robots.txt`** (`apps/web/app/robots.ts`): Allows public discovery while disallowing `/api/`, `/id/admin`, and `/en/admin`.
- **Keyboard Discovery (`/`)**: All 12 core routes and deep anchors (`#user-onboarding`, `#asset-pack`, `brand-studies`) are reachable in 2 keystrokes via the searchable Workshop Index Palette.

---

## DELIVERABLE 7 — COMPLETE USER JOURNEY

### 7.1 Journey A — First-Time Visitor → Ecosystem Discovery
1. **Arrival (`/[locale]`)**: Snappy 940ms Split-A shutter (click/ESC skippable) opens onto the monumental headline + interactive Split-A Monolith.
2. **Product Exploration**: Visitor scans RADAR Schematic and the two Industrial Risograph plates (`PLATE 002 E-ISP`, `PLATE 003 CALO MoE`) or presses `/` to jump directly to any module.
3. **Hands-On Proof (Zero Signup Wall)**:
   - On **RADAR**, pastes RouterOS syslog or loads a preset (`Studio Kreatif`, `Kantor 20 Orang`, `Lab Rumah`) and exports Markdown/CSV/JSON.
   - On **E-ISP**, syncs unmapped RADAR accounts, opens EMVCo QRIS for an isolated subscriber, simulates settlement, and watches `AUTO_QRIS` reopen the line.
   - On **CALO**, receives an instant `calo-guest-*` key (`6 RPM / 30/day`), tests `dukun-kode` or `penipu-halu`, flips the outage switch to observe MoE failover, and copies cURL/TS/Python OpenAI SDK code.
4. **Onboarding & Brand Assets (`/[locale]/about`)**: Reads the complete AVATAR narrative, ticks off the 5-step User Onboarding checklist (persisted in `localStorage`), and downloads any of the 19 PNG assets.
5. **Conversion (`/[locale]/contact?topic=...`)**: Deep-linked topic pre-selects automatically; submits validated inquiry and receives a clean `REF · AVT-...` confirmation (with instant `mailto:` and clipboard fallbacks if offline).

### 7.2 Journey B — Operator / Admin Onboarding → Daily Operations
1. **Guide (`/[locale]/about#admin-onboarding`)**: New operator reviews the 5-step Admin checklist (Google sign-in, Firestore `/users/{uid}` RBAC provisioning, inquiry triage, project conversion, and Go daemon env wiring).
2. **Authentication Gate (`/[locale]/admin`)**: Unauthenticated users see the branded Sign-In Gate; non-admin signed-in users see a clear RBAC restriction notice with direct sign-out/switch control.
3. **Triage & Delivery**: Verified `owner`/`admin` filters inquiries by status/priority/category, navigates rows via click or keyboard (`Tab`/`Enter`), writes private internal notes/follow-ups, and converts qualified inquiries into tracked Projects with Milestones, Tasks, and Activity logs.

---

## DELIVERABLE 10 — TECHNICAL ARCHITECTURE REVIEW

### 10.1 Monorepo Structure & Separation of Concerns
- **`apps/web` (Next.js 16 App Router, React 19, TypeScript 5)**: Server-rendered bilingual frontend, API proxy routes (`/api/*`), and deterministic pure-TypeScript mirrors (`lib/radar-engine.ts`, `lib/eisp-engine.ts`, `lib/calo-engine.ts`, `lib/domain/operations.ts`, `lib/about-handbook.ts`, `lib/workshop-utils.ts`) all independently unit-tested via `node:test`.
- **`packages/ui` (`@avatar/ui`)**: Framework-agnostic design tokens (`tokens.css` + `tokens.json`) and shared editorial primitives (`AvatarStatusLabel`, `AvatarMetricCell`, `AvatarEmptyState`, `AvatarSectionKicker`).
- **`packages/db` (`@avatar/db`)**: Repository interfaces and Firebase Firestore adapter cleanly decoupled from UI components via `getOperationsProvider()`, allowing seamless fallback to `InMemoryOperationsAdapter` in unit tests.
- **`apps/radar`, `apps/e-isp`, `apps/calo` (Zero-dependency Go Services)**: Optional local/self-hosted Go engines wired via server-only environment variables (`RADAR_API_URL`, `EISP_API_URL`, `CALO_API_URL`) with strict SSRF origin validation (`validateRadarDaemonUrl`). Note: CALO is publicly exposed strictly as a hosted MoE web & `/api/calo/v1` service.

### 10.2 Data Persistence & Security Model
- **Firestore Database**: Provisioned on database ID `ai-studio-mwavatar-9c19adb0-5292-42f8-a848-57ea972a4f5b` (`firebase-applet-config.json`).
- **Strict RBAC (`firestore.rules`)**:
  - Public `create` on `/inquiries/{inquiryId}` is schema-validated (forces `status == 'new'`, `priority == 'medium'`, bounded string lengths, valid category/locale enums).
  - Public `read` / `update` / `delete` on `/inquiries`, `/inquiries/*/notes`, `/projects`, `/projects/*/tasks`, `/projects/*/activity`, and `/users` are strictly denied unless `isAdmin()` (verified active role `owner`/`admin` in `/users/{uid}` or bootstrapped owner email with verified email token).
- **Secrets Isolation**: All external AI / daemon keys remain strictly server-side (`process.env.*`), never exposed via `NEXT_PUBLIC_*`.

---

## DELIVERABLE 11 — API & DATA CONTRACT REVIEW

| Endpoint | Methods | Purpose & Contract | Rate Limit / Validation | Status |
|---|---|---|---|---|
| `/api/inquiries` | `POST` | Validates & sanitizes public contact/project inquiry payloads (honeypot, email regex, category enum, length caps) and returns canonical `ValidatedPublicInquiry`. | `inquiryIntakeRateLimiter` (6 req / 10 min per IP) + `429 Retry-After` + `Cache-Control: no-store`. | Verified |
| `/api/radar` | `GET`, `POST` | Proxies to `RADAR_API_URL` Go daemon if configured (SSRF-validated) or runs identical offline mirror (`overview`, `report={json\|csv\|markdown}`, `classify`, `ingest`, `map-device`, `reset`). | `radarWriteRateLimiter` (30 writes / 60s) + max 500 ingest lines + 253-char domain cap + CSV formula neutralization. | Hardened |
| `/api/eisp` | `GET`, `POST` | Proxies to `EISP_API_URL` Go daemon or runs portable simulator (`preset`, `sync`, `generate-invoices`, `qris-create`, `qris-resolve`, `subscriber-action`, `isolate-overdue`, `run-queue`, `export=script`). | `eispWriteRateLimiter` (45 writes / 60s) + RouterOS command injection stripping + EMVCo CRC16-CCITT generation. | Hardened |
| `/api/calo` | `GET`, `POST` | Public MoE playground gateway (`mint-key`, `reset-key`, `chat`) returning `X-Calo-*` and `X-RateLimit-*` headers with zero vendor disclosure. | `CaloRateLimiter` (6 RPM sliding window + 30 req/UTC day per guest key) + `429 Retry-After`. | Verified |
| `/api/calo/v1/models` | `GET` | OpenAI-compatible model catalog listing all 5 AVATAR CALO MoE personas (`calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, `penipu-halu`) with MoE lane metadata only. | `Cache-Control: no-store`; zero upstream vendor identifiers exposed. | Verified |
| `/api/calo/v1/chat/completions` | `POST` | OpenAI SDK drop-in chat completion endpoint accepting `Authorization: Bearer calo-guest-...` and `model` alias. | Enforces `CaloRateLimiter` (6 RPM / 30 day), failover routing, and strict non-leaking error payloads. | Verified |

# AVATAR — SYSTEM ARCHITECTURE

**Date**: 2026-12-01  
**Architectural Style**: **Hybrid Modular Monolith (Cloud Web & Public Gateway) + Local-First Edge Daemons (`RADAR`, `E-ISP`)**  
**Guiding Principle**: *Intentional simplicity over distributed ceremony.* Every boundary exists for a concrete operational, security, or physical-network reason (such as Indonesian RT/RW Net CGNAT immunity)—never for resume-driven microservices.

---

## 1. Current-State Architecture Audit (Repository Evidence)

Every item below is verified directly from repository source files. Items that cannot be inspected from the repository alone are explicitly labeled **`[UNVERIFIABLE IN REPO]`**.

### 1.1 Frontend & Web Runtime (`apps/web`)
- **Framework**: Next.js `16.4.6` (App Router, React `19`, Turbopack monorepo root in `apps/web/next.config.mjs`).
- **Locale Routing**: Edge-compatible `apps/web/proxy.ts` enforces `/en/*` and `/id/*` prefixes via `avatar_locale` cookie or `Accept-Language` header, forwarding `x-app-locale`.
- **Styling & Design System**: Tailwind CSS v4 (`@tailwindcss/postcss`), W3C DTCG `2025.10` token pipeline (`scripts/build-tokens.mjs`), shared `@avatar/ui` primitives, `motion/react` animations, `lucide-react` icons.
- **Public Surfaces**: `/` (Home), `/about` (Unified Narrative + Onboarding + Downloadable Brand PNG Kit), `/products` (Catalog), `/products/radar`, `/products/e-isp`, `/products/calo`, `/contact`, `/brand-studies` (Identity Specimen Sheet).
- **Protected Surface**: `/admin` (`apps/web/components/admin/admin-shell.tsx`) — Google Sign-In (`signInWithPopup`) + Firestore RBAC verification (`verifyAdminRole`).
- **Security Headers (`apps/web/next.config.mjs:14-24`)**: `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `Strict-Transport-Security: max-age=63072000`, `Permissions-Policy: camera=(), microphone=(), geolocation=()`.

### 1.2 Backend APIs & Engines
| Component | Location | Runtime | Current State & Forensic Findings |
| :--- | :--- | :--- | :--- |
| **Inquiry Intake API** | `apps/web/app/api/inquiries/route.ts` | Next.js Route Handler | Validates payload + honeypot + **in-memory IP rate limit** (`5/10m`), then returns validated payload to client to write directly to Firestore. **Gap**: Rate limit is bypassable directly against Firestore and non-persistent across serverless instances. |
| **RADAR Web Proxy** | `apps/web/app/api/radar/route.ts` | Next.js Route Handler | Proxies to `RADAR_API_URL` if configured; otherwise mutates process-wide `globalThis.__avatarRadarState`. **Gap**: Concurrent web visitors overwrite each other's logs/presets. |
| **E-ISP Web Proxy** | `apps/web/app/api/eisp/route.ts` | Next.js Route Handler | Proxies to `EISP_API_URL` if configured; otherwise mutates process-wide `globalThis.__avatarEispState`. **Gap**: Concurrent web visitors overwrite each other's invoices/QRIS runs. |
| **CALO Gateway API** | `apps/web/app/api/calo/route.ts`, `v1/chat/completions/route.ts`, `v1/models/route.ts` | Next.js Route Handler + `@google/genai` | OpenAI-compatible public MoE router (`6` specialist aliases). **Critical Gaps**: (1) Public unauthenticated `action === 'reset-key'` allows infinite quota bypass (`api/calo/route.ts:113`); (2) Volatile `globalThis.__avatarCaloStore` limiter; (3) No SSE `stream: true`; (4) No 45s lane cooldown circuit breaker; (5) Legacy `CALO_API_URL` proxy still references deprecated local Go binary. |
| **RADAR Edge Daemon** | `apps/radar/` (`cmd/radar`, `internal/*`) | Go Binary (Zero External DB) | Production-capable local collector + classifier + PBKDF2 superuser auth (`internal/auth`) + `envmon` + router health test + atomic JSON persistence (`internal/store/memory.go`). **Gap**: Phase-5 HTTP routes (`/setup`, `/routers/test`, `/environment`) are not exposed in `apps/web`. |
| **E-ISP Edge Daemon** | `apps/e-isp/` (`cmd/eisp`, `internal/*`) | Go Binary (Zero External DB) | Portable ISP ledger with `sync.RWMutex`, atomic JSON persistence, EMVCo QRIS CRC16 generation, RouterOS `.rsc` script builder, and `radarclient` sync. **Gap**: Lacks technician cash reconciliation ("Setor Tunai"), MDR calculator, and 2-phase batch isolir rollback bundle. |
| **Legacy CALO Go App** | `apps/calo/` | Go Binary | **Policy Retirement Target**: AVATAR policy dictates CALO is strictly a hosted public MoE AI service (zero local app distribution). |

### 1.3 Persistence, Caching, Queues & Third-Party Dependencies
- **Cloud Database**: Firebase Firestore Enterprise Edition (`ai-studio-mwavatar-9c19adb0-5292-42f8-a848-57ea972a4f5b`, configured via `firebase-applet-config.json`), accessed via client-side Firebase SDK (`firebase ^13.4.0`) guarded by `firestore.rules` (303 lines) and `firebase-blueprint.json`.
- **Shared DB Package (`packages/db`)**: Clean repository interfaces (`InquiryRepository`, `ProjectRepository`) + `FirebaseOperationsAdapter` + `MemoryOperationsAdapter`. **Debt (`F-12`)**: Duplicated by legacy `apps/web/lib/domain` and `apps/web/lib/repositories`.
- **Local Edge Persistence**: Atomic temp-file-then-rename JSON files (`0600` permissions) for RADAR (`maxStoredObservations = 2000`) and E-ISP ledgers.
- **Caching**: No Redis/Memcached deployed; relies on Next.js static asset caching + process memory (`globalThis`, currently misused for mutable visitor state).
- **Queues / Workers**: None deployed; all operations currently execute synchronously.
- **File Storage**: Static PNG brand assets & artwork served directly from `apps/web/public/` (zero user file uploads today).
- **Authentication & Authorization**: Firebase Google Sign-In (`signInWithPopup`) + verified email check + `/admins/{uid}` RBAC allowlist (`isOwnerEmail()` + `isAdmin()` in `firestore.rules`). Local RADAR daemon uses independent PBKDF2-HMAC-SHA256 superuser sessions.
- **Monitoring & Analytics**: `@vercel/analytics/next` mounted in `apps/web/app/layout.tsx:129` (raw pageviews only — zero custom product funnel events, zero APM/error aggregation like Sentry configured in repo).
- **`[UNVERIFIABLE IN REPO]`**: Live Cloud Run / Vercel autoscaling quotas, production DNS/TLS termination settings, Firebase Console alert thresholds, live GCP billing caps, and production environment variable values (must be verified in Cloud/Hosting dashboards before launch).

---

## 2. Target System Architecture Diagram

```
┌───────────────────────────────────────────────────────────────────────────────┐
│                         PUBLIC INTERNET / CLIENTS                             │
│  [Visitor Browser]        [AVATAR Admin Browser]       [Developer OpenAI SDK] │
│  • Marketing & /about     • /admin Workspace           • POST /api/calo/v1/*  │
│  • Client-Isolated RADAR  • Google Sign-In (Popup)     • Bearer calo-guest-*  │
│    & E-ISP Sandboxes      • Direct Firestore SDK       • SSE stream: true     │
└───────────┬──────────────────────────┬───────────────────────────┬────────────┘
            │ HTTPS                    │ HTTPS (Auth JWT)          │ HTTPS
            ▼                          ▼                           ▼
┌───────────────────────────────────────────────────────────────────────────────┐
│               AVATAR CLOUD PLATFORM (Modular Monolith — apps/web)             │
│  Next.js 16 App Router · Node 24 · Stateless Route Handlers · @avatar/db      │
│                                                                               │
│  ┌─────────────────────┐  ┌─────────────────────────┐  ┌───────────────────┐  │
│  │ Public Editorial &  │  │ CALO Public MoE Gateway │  │ Server Intake &   │  │
│  │ Static PNG Asset    │  │ • Alias Router (6 MoE)  │  │ Alert Dispatcher  │  │
│  │ Delivery (/public)  │  │ • Persistent Quota Gate │  │ • Validate + Cap  │  │
│  │ + Zero-PII Events   │  │ • 45s Circuit Breaker   │  │ • Owner Webhook   │  │
│  │   (PROP-07)         │  │ • Zero-Vendor Sanitizer │  │ • Status Shadow   │  │
│  └─────────────────────┘  └────────────┬────────────┘  └─────────┬─────────┘  │
└────────────────────────────────────────┼─────────────────────────┼────────────┘
                                         │ Server-Only Secret      │ Async HTTPS
                                         ▼                         ▼
                             ┌──────────────────────┐  ┌────────────────────────┐
                             │ Upstream Public MoE  │  │ Owner Alert Webhook    │
                             │ Inference Capacity   │  │ (Telegram / Email)     │
                             │ (Server-Side Only)   │  │ 3x Exp Retry, Non-Block│
                             └──────────────────────┘  └────────────────────────┘
                                         ▲
┌────────────────────────────────────────┴──────────────────────────────────────┐
│                     FIREBASE PLATFORM (Managed BaaS)                          │
│  • Firebase Authentication (Google OAuth, email_verified == true)             │
│  • Cloud Firestore Enterprise (Eight-Pillar firestore.rules, writeBatch)      │
│    Collections: /admins, /inquiries (+/notes), /inquiry_status,               │
│                 /projects (+/tasks, +/activity), /calo_quotas (optional)      │
└───────────────────────────────────────────────────────────────────────────────┘

═══════════════════ PHYSICAL AIR-GAP / CGNAT BOUNDARY ═══════════════════════════
   (Runs 100% inside Operator's Private LAN — Zero Cloud VPS / Zero Telemetry)

┌───────────────────────────────────────────────────────────────────────────────┐
│               OPERATOR PRIVATE LAN / MINI-PC / ARMBIAN STB                    │
│                                                                               │
│  ┌──────────────────────────────┐  LAN HTTP  ┌─────────────────────────────┐  │
│  │ RADAR Edge Daemon (Go)       │◀───────────│ E-ISP Edge Daemon (Go)      │  │
│  │ • Syslog / RouterOS v7 REST  │            │ • Portable Billing Ledger   │  │
│  │ • Domain Classifier (No DPI) │            │ • Cash + EMVCo QRIS Recon   │  │
│  │ • envmon + Router Test       │            │ • 2-Phase Isolir + Rollback │  │
│  │ • radar-state.json (0600)    │            │ • eisp-ledger.json (0600)   │  │
│  └──────────────┬───────────────┘            └──────────────┬──────────────┘  │
│                 │ LAN (Read-Only REST/Syslog)               │ Exported .rsc / │
│                 ▼                                           ▼ Confirmed Exec  │
│  ┌─────────────────────────────────────────────────────────────────────────┐  │
│  │                 MIKROTIK ROUTEROS v6 / v7 GATEWAY                       │  │
│  └─────────────────────────────────────────────────────────────────────────┘  │
└───────────────────────────────────────────────────────────────────────────────┘
```

---

## 3. Architectural Topology & Module Ownership

| Layer / Module | Runtime Owner | Primary Responsibility | Strict Non-Responsibilities |
| :--- | :--- | :--- | :--- |
| **`apps/web` (UI + Proxy)** | Next.js App Router | Editorial web, client-isolated sandboxes, `/admin` UI, CALO hosted MoE gateway, inquiry intake & webhook dispatch | Never stores raw MikroTik LAN logs from public sandboxes; never holds local router passwords. |
| **`packages/db`** | Shared TS Package | Single source of truth for Workshop Operations domain models, validation rules, and Firestore/Memory adapters | Zero React UI imports; zero Go daemon logic. |
| **`packages/ui`** | Shared TS Package | Brand primitives (`@avatar/ui`), DTCG tokens, `22°` bespoke glyphs | Zero database or API fetch coupling. |
| **`apps/radar`** | Local Go Binary | Passive DNS/DHCP/SNI metadata collection, classification, host `envmon`, anonymized report generation | Strictly forbidden from HTTPS MITM decryption or cloud phone-home. |
| **`apps/e-isp`** | Local Go Binary | Portable RT/RW Net billing ledger, EMVCo QRIS, technician cash reconciliation, RouterOS `.rsc` forward + rollback generation | Never acts as a public multi-tenant cloud RADIUS server. |

---

## 4. API & Integration Boundaries Summary

*(Full OpenAPI/endpoint payload contracts will be finalized in Prompt 06; architectural boundaries are locked here.)*

| Boundary | Direction | Auth Mechanism | Timeout | Retry / Circuit Policy | Rate Limit | Versioning & Compatibility |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- |
| **Client → Firestore** | Browser → Managed BaaS | Firebase Auth ID Token (`email_verified`) + `firestore.rules` | SDK default (`10s` fail-fast) | SDK built-in offline/transient retry | Firestore native quotas | Backward-compatible additive fields synced via `firebase-blueprint.json` |
| **Public → `/api/inquiries`** | Browser → Next.js | Honeypot + `Idempotency-Key` | `5s` | Client manual retry (draft preserved) | `5 req / 10m / IP` | Additive JSON fields |
| **Public → `/api/inquiries/status`** | Browser → Next.js | `ref` + 6-char constant-time lookup token | `3s` | None | `10 req / 10m / IP` | Uniform `404` anti-enumeration contract |
| **Developer/Web → `/api/calo/v1/*`** | SDK/Browser → Next.js | `Authorization: Bearer calo-guest-*` | `25s` (non-stream) / `60s` (SSE) | 1x automatic Primary→Fallback MoE hop; 45s lane cooldown after 3 errors/60s | `RPM + TPM + Daily` per key; `mint-key` capped `3/hr/IP` | OpenAI `/v1/*` wire contract; strictly additive `calo` extension block |
| **Next.js → Upstream MoE** | Server → External AI API | Server-only `process.env` key (never `NEXT_PUBLIC_`) | `20s` per hop | Max 1 fallback hop; zero retry storms | Upstream provider ceiling + internal circuit breaker | Abstracted behind `calo-server.ts`; zero vendor names leak outward |
| **Next.js → Owner Webhook** | Server → Telegram/Email Hook | `AVATAR_ALERT_WEBHOOK_URL` (server-only env) | `3s` | 3x exponential backoff (`1s, 4s, 12s`), non-blocking | 1 alert per unique inquiry ID | Versioned JSON webhook envelope (`v1`) |
| **E-ISP → RADAR (LAN)** | Local Go → Local Go | Optional Bearer token (loopback/LAN) | `5s` | 2x retry (`2s, 5s`), degrade gracefully to cached roster | Unthrottled local LAN | `/api/v1/*` semver contract |
| **RADAR → MikroTik (LAN)** | Local Go → RouterOS | RouterOS user + `PasswordEnvVar` (never saved in JSON) | `4s` | Manual/scheduled poll (no tight loop to avoid login lockout) | Configurable `pollIntervalSec >= 15s` | RouterOS v7 REST (`/rest/*`) primary + syslog fallback |

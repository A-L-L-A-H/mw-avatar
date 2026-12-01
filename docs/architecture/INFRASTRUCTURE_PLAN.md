# AVATAR — INFRASTRUCTURE & DEPLOYMENT PLAN

**Date**: 2026-12-01  
**Infrastructure Philosophy**: *Zero idle servers, zero mandatory VPS for field operators, clear cost ceilings, and clean environment isolation.*

---

## 1. Runtime & Compute Topology

| Tier | Runtime / Platform | Deployment Artifact | Scaling Model | Purpose |
| :--- | :--- | :--- | :--- | :--- |
| **Cloud Web & Public Gateway** | Next.js `16.4.6` on Node `24` (Cloud Run / Vercel Serverless — `[UNVERIFIABLE IN REPO: verify active prod host config]`) | Monorepo build (`npm run build`, `outputFileTracingRoot`) | Stateless horizontal auto-scale to zero / scale out | Public site, `/about` PNG kit, `/admin` shell, CALO hosted MoE API, Inquiry intake & alerts |
| **CDN & Static Edge** | Hosting Provider Edge CDN | Hashed `_next/static/*` + `apps/web/public/assets/*` | Global edge caching | Fast TTFB for Indonesian (`06°S`) & global visitors; zero compute cost for PNG kit downloads |
| **Managed Auth & DB** | Firebase Auth + Cloud Firestore Enterprise (`ai-studio-mwavatar-9c19adb0-5292-42f8-a848-57ea972a4f5b`) | `firestore.rules` + `firebase-blueprint.json` + `firestore.indexes.json` | Fully managed serverless | Workshop Operations persistence & RBAC enforcement |
| **Edge Daemon — RADAR** | Single Static Go Binary (`apps/radar/bin/radar`) | Cross-compiled `linux/amd64`, `linux/arm64` (Armbian STB), `windows/amd64`, `darwin/arm64` | Single-node operator LAN host | Passive MikroTik observability + local JSON state (`~15–40 MB` RAM footprint) |
| **Edge Daemon — E-ISP** | Single Static Go Binary (`apps/e-isp/bin/eisp`) | Cross-compiled static binary | Single-node operator LAN host | Portable RT/RW Net billing ledger + QRIS/cash recon (`~15–35 MB` RAM footprint) |

---

## 2. Environment Separation (`Local` · `Preview/Staging` · `Production`)

| Dimension | Local Development | Preview / Staging | Production |
| :--- | :--- | :--- | :--- |
| **Web Runtime** | `npm run dev` on `localhost:3000` (HMR disabled in AI Studio) | Isolated Preview URL (e.g. Cloud Run / Vercel Preview) | Production domain over HTTPS + HSTS |
| **Database** | `MemoryOperationsAdapter` (unit tests) OR dedicated Dev/Staging Firestore DB | Separate Staging Firestore DB (`[RECOMMENDED — verify separate project/DB ID before destructive tests]`) | Production Firestore Enterprise DB |
| **CALO Inference** | `moe-preview` deterministic fallback when `GEMINI_API_KEY` unset | Low-cap staging key (`CALO_DAILY_LIMIT=10`) | Production server-only key + strict RPM/TPM/Daily caps + 45s circuit breaker |
| **Owner Alert Webhook** | Disabled / local mock receiver | Dedicated Staging Telegram channel | Production Owner Alert Webhook (`AVATAR_ALERT_WEBHOOK_URL`) |
| **Analytics (`PROP-07`)** | Disabled (`NODE_ENV !== 'production'`) | Disabled or tagged `env=preview` | Production zero-PII aggregate events only |

---

## 3. Networking, Caching & Resource Limits

### 3.1 Cloud Networking & Caching
- **TLS & Security Headers**: Enforced via `apps/web/next.config.mjs` (`HSTS 2 years`, `nosniff`, `strict-origin-when-cross-origin`, restricted `Permissions-Policy`).
- **Cache Policy**:
  - `/_next/static/*`: `public, max-age=31536000, immutable`
  - `/assets/brand/*` (PNG kit): `public, max-age=86400, stale-while-revalidate=604800`
  - `/api/calo/v1/models`: `public, s-maxage=60, stale-while-revalidate=300`
  - `/api/calo/v1/chat/completions`, `/api/inquiries*`, `/admin`: `no-store, max-age=0` (strictly uncached).

### 3.2 Hard Resource Guardrails
- **Request Payload Limits**:
  - RADAR log ingest batch: max `500` lines / `256 KiB`.
  - Inquiry message: max `4,000` chars (`firestore.rules:76`).
  - CALO prompt: capped at `CALO_MAX_PROMPT_CHARS` (`calo-engine.ts`) + max output token ceiling.
- **Function Execution Timeouts**:
  - Standard API routes (`/api/inquiries*`, `/api/calo/v1/models`): `<= 10s`.
  - CALO SSE streaming route (`/api/calo/v1/chat/completions`): `<= 60s` with clean `AbortController` cleanup when client disconnects.
- **Local Edge Hardware Minimums (`RADAR` + `E-ISP` co-located)**:
  - Runs comfortably on a `$15–$35` Armbian STB / Raspberry Pi / old office laptop (`>= 512 MB RAM`, `>= 100 MB` free disk, `1 vCPU`).

---

## 4. Availability & Disaster Recovery (RPO / RTO)

| Component | Target RPO (Max Data Loss) | Target RTO (Recovery Time) | Recovery Mechanism |
| :--- | :---: | :---: | :--- |
| **Cloud Web (`apps/web`)** | `0` (Stateless Git-backed build) | `< 10 min` | Instant rollback to previous immutable Cloud Run / Vercel deployment revision. |
| **Cloud Firestore** | `<= 24h` (daily scheduled export) or PITR if Blaze PITR enabled `[UNVERIFIABLE IN REPO]` | `< 60 min` | Restore GCS export via `gcloud firestore import` + re-deploy verified `firestore.rules`. |
| **CALO Public MoE Gateway** | `N/A` (Ephemeral completions) | `< 1 min` (auto-failover) | 45s automatic lane circuit breaker + graceful fallback to `moe-preview` if upstream key fails. |
| **Local `RADAR` / `E-ISP` Daemons** | `0` (every mutation writes atomic JSON + `.bak`) | `< 2 min` | Copy `.bak` snapshot over corrupted file & restart static binary; MikroTik rollback via `rollback-restore.rsc`. |

---

## 5. Cost Visibility & Budget Controls

| Cost Driver | Pricing Model | Built-In Cost Guardrail | Monitoring Action `[UNVERIFIABLE IN REPO]` |
| :--- | :--- | :--- | :--- |
| **Firestore Enterprise** | Free Spark tier daily read/write units → Blaze pay-as-you-go | Bounded pagination (`limit(50)`), zero public `list` queries on `/inquiries` or `/inquiry_status`, single-doc `get()` lookups | Configure GCP budget alerts at 50% / 80% / 100% of monthly cap. |
| **CALO Upstream MoE Inference** | Per-token upstream API usage | Remove `reset-key` exploit (`PROP-03a`), IP-cap `mint-key` (`3/hr/IP`), enforce RPM + TPM + Daily caps (`PROP-03b`), max prompt/output length | Monitor daily token spend & upstream 429 rate weekly; hard monthly API spend cap in provider billing console. |
| **Next.js Compute & CDN** | Serverless invocations + bandwidth | Move public RADAR/E-ISP sandboxes to client-side (`PROP-02`), slashing server invocations by ~70% on product pages! | Track monthly invocation & bandwidth metrics in hosting dashboard. |
| **Field Operator Edge Infra** | **`Rp 0 / bulan` cloud VPS** | Local Go binaries run on existing operator hardware behind CGNAT | Core competitive moat—never introduce mandatory cloud hosting fees for RADAR/E-ISP. |

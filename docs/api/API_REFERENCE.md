# AVATAR Backend API Reference

**Version:** 2026-12 (Prompt 06 Production Backend)  
**Base URL:** `/api/*` (Next.js App Router Route Handlers) + Firebase Client SDK (`@avatar/db`)  
**Content Type:** `application/json` (and `text/event-stream; charset=utf-8` for CALO streaming)

---

## 1. Architectural Overview & Conventions

AVATAR uses a dual-plane backend architecture engineered for Google-hosted Starter Tier reliability and zero fake integrations:

1. **HTTP API Plane (`/api/*`)** — Stateless Next.js App Router handlers responsible for public form validation & idempotent submission metadata, async owner webhook dispatch, CALO Hosted Public MoE inference & streaming, RADAR privacy-safe telemetry sandbox/proxy, E-ISP billing & MikroTik execution pack simulator/proxy, and operational health checks.
2. **Firestore Client SDK Plane (`@avatar/db`)** — Direct authenticated client-to-Firestore reads/writes protected by strict, ESLint-verified `firestore.rules` (Eight Pillars), enforcing owner anti-lockout, zero-PII public status lookup shadows, and atomic 1:1 inquiry-to-project conversions.

### Canonical Response Headers
| Header | Present On | Purpose |
| --- | --- | --- |
| `X-Request-Id` | All error responses & traced routes | Unique request correlation ID (`req_<hex>`) |
| `Cache-Control: no-store` | All mutable/live API responses | Prevents stale caching of telemetry, billing, or quota states |
| `Retry-After` | `429 Too Many Requests` | Exact seconds until the caller may retry |
| `X-Avatar-Sandbox-Session` | Client -> `/api/radar`, `/api/eisp` | Per-tab session isolation key (max 200 active LRU sandboxes, 30-min TTL) |
| `Idempotency-Key` | Client -> `POST /api/inquiries` | Optional 10-minute deduplication key to safely retry submissions |
| `X-CALO-Mode` | CALO completion responses | `moe-live` or `moe-preview` |
| `X-CALO-Alias` | CALO completion responses | Specialist alias executed (`calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, `penipu-halu`) |
| `X-CALO-Failover` | CALO completion responses | `true` if secondary MoE lane took over, else `false` |

### Canonical Error Envelope
All structured API errors return:
```json
{
  "error": {
    "code": "rate_limited",
    "message": "Human-readable explanation.",
    "field": "optional_field_name",
    "retryAfterSeconds": 42
  },
  "requestId": "req_a1b2c3d4e5f6"
}
```

---

## 2. System Health & Diagnostics

### `GET /api/health`
- **Auth:** Public (zero PII, zero secrets, zero vendor names)
- **Purpose:** Reports live operational readiness across CALO Hosted Public MoE lanes (circuit breaker states), RADAR bridge mode, E-ISP bridge mode, and Inquiry Webhook dispatcher status.
- **Response (`200 OK`):**
```json
{
  "status": "ok",
  "service": "avatar-web-backend",
  "timestamp": "2026-12-01T11:30:00.000Z",
  "calo": {
    "mode": "moe-live",
    "lanes": {
      "lane-fast-primary": { "state": "CLOSED", "failuresInWindow": 0, "cooldownRemainingMs": 0 }
    }
  },
  "radar": { "mode": "sandbox-lru", "liveDaemonConfigured": false },
  "eisp": { "mode": "sandbox-lru", "liveDaemonConfigured": false },
  "inquiryWebhook": {
    "configured": false,
    "status": "unconfigured",
    "deadLetterCount": 0,
    "deliveredCount": 0
  }
}
```

---

## 3. Public Inquiries & Owner Notification Pipeline

### `POST /api/inquiries`
- **Auth:** Public (Rate-limited: 5 requests / 10 minutes per client IP)
- **Idempotency:** Supports `Idempotency-Key` header (cached 10 minutes; replays return original `201` payload without re-consuming quota or generating duplicate reference codes).
- **Request Body:**
  - `name` (string, 2..120, required)
  - `email` (string, valid email, max 160, required)
  - `organization` (string, max 120, optional)
  - `category` (`contact` | `project_proposal` | `collaboration` | `partnership`, required)
  - `topic` (string, 2..120, required)
  - `projectScope` (string, max 500, optional)
  - `budgetRange` (string, max 80, optional)
  - `timeline` (string, max 80, optional)
  - `message` (string, 10..4000, required)
  - `locale` (`id` | `en`, default `id`)
  - `website` (string, honeypot — must be empty)
- **Response (`201 Created`):**
```json
{
  "ok": true,
  "inquiry": {
    "id": "inq_...",
    "referenceCode": "AVT-2026-8K4P",
    "category": "project_proposal",
    "topic": "E-ISP Billing",
    "locale": "id",
    "status": "new"
  },
  "lookupToken": "avt_tok_...",
  "lookupHash": "64-char-sha256-hex",
  "webhookStatus": "unconfigured"
}
```
- **Side Effects:** Validates and normalizes payload using `@avatar/db`, computes SHA-256 `lookupHash` for zero-PII `/inquiry_status/{lookupHash}` tracking, and triggers non-blocking server-side owner alert webhook if `AVATAR_ALERT_WEBHOOK_URL` is configured.

### `POST /api/inquiries/notify`
- **Auth:** Public (Rate-limited: 12 requests / 10 minutes per IP; deduplicated 1 hour per `referenceCode`)
- **Purpose:** Triggered by the client right after writing a public inquiry to Firestore so the studio owner receives a zero-PII webhook alert without exposing webhook URLs to the browser.
- **Request Body:** `{ "referenceCode": "AVT-2026-8K4P", "category": "project_proposal", "topic": "E-ISP", "locale": "id" }`
- **Response (`200 OK`):** `{ "status": "unconfigured" | "delivered" | "deduplicated" | "failed", "referenceCode": "AVT-2026-8K4P", "attempts": 0, "requestId": "req_..." }`

---

## 4. CALO — Hosted Public MoE AI Gateway

> **Product Policy:** CALO is strictly a **Hosted Public Mixture-of-Experts (MoE)** AI routing service operated by AVATAR. No local CALO daemon proxy exists, and internal upstream infrastructure is intentionally abstracted behind AVATAR's 5 specialist lanes (`calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, `penipu-halu`).

### `GET /api/calo`
- **Auth:** Optional `X-CALO-Key` or `?key=calo-guest-...`
- **Purpose:** Returns CALO operational mode (`moe-live` or `moe-preview`), specialist catalog, active quota snapshot (`rpmUsed/rpmLimit`, `tpmUsed/tpmLimit`, `dailyUsed/dailyLimit`), lane circuit health, and privacy-redacted recent routing traces (`promptPreview` masked as `[PRIVACY REDACTED · ~N tok]`).

### `POST /api/calo`
- **Actions:**
  - `{ "action": "mint-key" }` — Mints a guest key (`calo-guest-*`). Rate-limited to **3 keys / hour / IP** (`429 rate_limit_exceeded` on 4th request).
  - `{ "action": "reset-key" }` — **Retired (`410 Gone`, `endpoint_retired`)**. Quota resets automatically via rolling 60s and 24h windows; manual bypasses are disabled.

### `GET /api/calo/v1/models`
- **Auth:** Public
- **Purpose:** OpenAI-compatible model listing for CALO specialist aliases. Includes `streaming: true`, `max_prompt_chars`, and specialist metadata.

### `POST /api/calo/v1/chat/completions`
- **Auth:** `Authorization: Bearer calo-guest-...` (or `X-CALO-Key`)
- **Limits:** Default `6 RPM`, `12,000 TPM`, `40 requests/day` per key (configurable via `CALO_RPM_LIMIT`, `CALO_TPM_LIMIT`, `CALO_DAILY_LIMIT`). If both primary and fallback MoE lanes fail (`502`), consumed quota is automatically **refunded**.
- **Request Body:**
  - `model` (`calo-kilat` | `joki-naskah` | `dukun-kode` | `adem-adab` | `penipu-halu`, required)
  - `messages` (array of `{ role, content }`, non-empty, max total chars validated)
  - `stream` (boolean, optional — if `true`, returns `text/event-stream; charset=utf-8` OpenAI SSE chunks ending with `data: [DONE]`)
  - `simulateOutage` (boolean, optional — forces primary lane bypass to verify MoE failover behavior)
  - `locale` (`id` | `en`, optional)
- **Output Safety:** All output text (both JSON and SSE chunks) passes through `sanitizeCaloOutput()` to guarantee zero third-party vendor leakage.

---

## 5. RADAR — Network Telemetry & Privacy-Safe Reporting

### `GET /api/radar`
- **Headers:** `X-Avatar-Sandbox-Session` (optional; falls back to client IP hash for sandbox isolation)
- **Query Params:**
  - `report` (`csv` | `json` | `markdown`, optional — exports formatted usage report)
  - `anonymize` (`true` | `1`, optional — redacts hostnames to `HOST-NN`, IPs to `REDACTED-IP-NN`, MACs to `MAC-REDACTED`, owners to `ANON`, and groups to `ANON-GROUP` while preserving exact byte/query totals)
- **Bridge Behavior:** Proxies to `RADAR_API_URL` if configured and reachable; otherwise uses an isolated per-session in-memory mirror (`max 200` sessions, 30-min TTL).

### `POST /api/radar`
- **Actions:**
  - `{ "action": "ingest", "router": "rb5009", "rawLog": "..." }` — Parses MikroTik DNS/DHCP/firewall syslog lines into device telemetry.
  - `{ "action": "map-device", "deviceId": "...", "label": "...", "owner": "...", "group": "..." }` — Assigns human-readable identity to an observed device.
  - `{ "action": "classify", "domain": "api.github.com" }` — Runs deterministic 10-category domain classifier.
  - `{ "action": "reset" }` — Resets the caller's isolated sandbox session to seeded defaults.

---

## 6. E-ISP — Portable ISP Billing, Cash Reconciliation & Safe MikroTik Isolir

### `GET /api/eisp`
- **Headers:** `X-Avatar-Sandbox-Session`
- **Query Params:** `export=script` (returns portable RouterOS v7 `.rsc` execution script for queued/active jobs).
- **Bridge Behavior:** Proxies to `EISP_API_URL` (with `Authorization: Bearer ${EISP_API_TOKEN}`) if configured; otherwise uses an isolated per-session simulator (`max 200` sessions, 30-min TTL).

### `POST /api/eisp`
- **Actions:**
  - `{ "action": "preset", "preset": "rtrw-3pop" | "kos-hotspot" | "tanggal-20" }`
  - `{ "action": "sync", "routerId"?: "..." }` — Imports unmapped PPPoE/Hotspot accounts from RADAR router discovery.
  - `{ "action": "generate-invoices" }` — Issues monthly invoices for active subscribers lacking a current-cycle bill.
  - `{ "action": "qris-create", "invoiceId": "..." }` — Generates dynamic EMVCo QRIS checkout payload (`refId`, CRC16-CCITT).
  - `{ "action": "qris-resolve", "refId": "...", "outcome": "PAID" | "FAILED" }` — Marks QRIS paid (with 0.7% MDR calculation and automatic `AUTO_QRIS` MikroTik restore if isolated). Returns `409 duplicate_payment_conflict` if invoice is already `PAID`.
  - `{ "action": "record-cash-payment", "invoiceId": "...", "collectorName": "...", "notes"?: "..." }` — Records offline/counter cash payment (`mdrFeeIdr: 0`, `cashSettled: false`), triggers `AUTO_CASH` MikroTik restore if isolated. Returns `409 duplicate_payment_conflict` if already `PAID`.
  - `{ "action": "settle-technician-cash", "collectorName": "..." }` — Idempotently marks all unsettled cash invoices collected by `collectorName` as remitted to treasury (`cashSettled: true`).
  - `{ "action": "preview-isolate-overdue" }` — Phase 1 Dry-Run: computes deterministic `batchSnapshotToken`, lists `affectedSubscribers`, and generates both `forwardScript` and `rollbackScript` (RouterOS v7) without mutating subscriber state.
  - `{ "action": "isolate-overdue", "executeNow"?: boolean, "confirmBatchToken"?: string }` — Phase 2 Commit: if `confirmBatchToken` is supplied, validates it against the current overdue set; returns `409 stale_batch_snapshot` if any overdue subscriber paid since dry-run.
  - `{ "action": "subscriber-action", "subscriberId": "...", "jobAction": "ISOLATE" | "RESTORE", "executeNow"?: boolean }`
  - `{ "action": "run-queue" }` — Executes all `QUEUED` RouterOS jobs in FIFO order.
  - `{ "action": "reset" }` — Resets the caller's isolated sandbox session.

---

## 7. Firestore Client SDK Repository Contracts (`@avatar/db`)

Authenticated admin operations and direct public inquiry writes execute through `OperationsDataProvider`:
- `inquiries.createPublicInquiry(input, lookupHash?)` — Atomic `writeBatch` creating `/inquiries/{id}` and optional zero-PII `/inquiry_status/{lookupHash}`.
- `inquiries.getPublicStatusByHash(lookupHash)` — Direct document `get` on `/inquiry_status/{lookupHash}` (no collection listing allowed).
- `inquiries.convertToProjectAtomically(inquiryId, actor)` — Atomic idempotent 1:1 conversion using `/inquiry_conversion_locks/{inquiryId}` + single `writeBatch` (creates project, sets inquiry `accepted`, appends inquiry `status_change` note, appends initial project activity).
- `admins.upsertAdmin(input)` / `admins.setAdminActive(uid, active)` — Enforces bootstrapped owner anti-lockout (`mohammedrezzafahlevi@gmail.com` cannot be deactivated or demoted).

# AVATAR Integration Specification

Every external or optional integration in AVATAR is explicitly configured via environment variables (`.env.example`), degrades honestly when unconfigured (no fake success claims), and keeps all secrets strictly server-side.

---

## 1. Environment Configuration Contract (`.env.example`)

| Variable | Scope | Required | Default / Fallback Behavior |
| --- | --- | --- | --- |
| `GEMINI_API_KEY` | Server-only | Optional | When present, enables `moe-live` execution inside CALO's Hosted Public MoE router. When absent, CALO operates honestly in deterministic `moe-preview` mode. Never exposed to the browser (`NEXT_PUBLIC_*` forbidden). |
| `CALO_RPM_LIMIT` | Server-only | Optional | `10` requests/min per guest key |
| `CALO_TPM_LIMIT` | Server-only | Optional | `12000` estimated tokens/min per guest key |
| `CALO_DAILY_LIMIT` | Server-only | Optional | `100` requests/day per guest key |
| `AVATAR_ALERT_WEBHOOK_URL` | Server-only | Optional | HTTPS/HTTP webhook endpoint for zero-PII studio inquiry alerts (Slack/Discord/ntfy/custom). When unset, returns `{ status: "unconfigured" }` honestly. |
| `RADAR_API_URL` | Server-only | Optional | Optional LAN/VPN bridge to a live `apps/radar` Go daemon (`http://127.0.0.1:8080`). When unset/unreachable, `/api/radar` serves an isolated per-session in-memory mirror. |
| `EISP_API_URL` | Server-only | Optional | Optional LAN/VPN bridge to a live `apps/e-isp` Go daemon (`http://127.0.0.1:8787`). When unset/unreachable, `/api/eisp` serves an isolated per-session portable simulator. |
| `EISP_API_TOKEN` | Server-only | Optional | Bearer token sent to `EISP_API_URL` when live bridge is configured. |

---

## 2. Firebase Auth & Firestore (Primary Operational Persistence)

- **Configuration:** Loaded from `firebase-applet-config.json` with explicit `firestoreDatabaseId` passed to `getFirestore(app, firebaseConfig.firestoreDatabaseId)`.
- **Tier Reality:** Runs on Google-hosted Starter Tier using the **Firebase Client SDK + Hardened `firestore.rules`** (no `firebase-admin` IAM dependency required).
- **Atomic Workflows:**
  - Public inquiry submission writes `/inquiries/{id}` and zero-PII `/inquiry_status/{lookupHash}` in a single `writeBatch`.
  - Admin inquiry-to-project conversion acquires `/inquiry_conversion_locks/{inquiryId}` and writes the project, inquiry status update, inquiry note, and project activity in a single `writeBatch`.
- **Verification Gate:** `npm run rules:lint` (`@firebase/eslint-plugin-security-rules`) must pass with 0 errors before deploying `firestore.rules`.

---

## 3. CALO Hosted Public MoE Engine

- **Architecture:** Purely hosted server-side Mixture-of-Experts router (`apps/web/lib/calo-server.ts` + `apps/web/lib/calo-engine.ts`). Local CALO daemon proxying has been permanently removed.
- **Specialist Lanes:** `calo-kilat` (express synthesis), `joki-naskah` (editorial craft), `dukun-kode` (deep reasoning & code), `adem-adab` (ethics & calm counsel), and `penipu-halu` (satire anti-hallucination audit).
- **Resilience Controls:**
  - Each lane has a primary and fallback execution path guarded by `CaloLaneCircuitBreaker` (3 failures in 60s -> 45s `OPEN_COOLDOWN` -> `HALF_OPEN` probe).
  - Dual-lane `502` failures automatically trigger `CaloRateLimiter.refund()` so users are never penalized for upstream instability.
  - Supports both synchronous JSON and `text/event-stream` SSE (`stream: true`) with `AbortSignal` propagation when the client disconnects.
  - All generated output passes through `sanitizeCaloOutput()` to enforce strict zero-vendor abstraction.

---

## 4. Owner Inquiry Alert Webhook (`InquiryWebhookDispatcher`)

- **Protocol Security:** Rejects any URL whose protocol is not `https:` or `http:` (SSRF protocol hardening).
- **Zero-PII Payload Contract:**
```json
{
  "event": "avatar.inquiry.received",
  "referenceCode": "AVT-2026-8K4P",
  "category": "project_proposal",
  "topic": "E-ISP Deployment",
  "locale": "id",
  "timestamp": "2026-12-01T11:30:00.000Z"
}
```
  No sender name, email, phone number, or free-text message body ever leaves Firestore via webhook.
- **Timeout & Delivery:** `3,000ms` per attempt via `AbortController`, 3 attempts with exponential backoff (`1s`, `4s`, `12s`), 1-hour idempotency deduplication by `referenceCode`, and an in-memory dead-letter ring buffer (`max 50`) exposed as count-only diagnostics on `GET /api/health`.

---

## 5. RADAR & E-ISP Optional Go Daemon Bridges + MikroTik RouterOS v7

- **RADAR Bridge (`RADAR_API_URL`):** Forwards `GET /api/overview`, `GET /api/report?format=...`, `POST /api/ingest`, `POST /api/devices/map`, and `POST /api/classify` with a 3-second timeout and clean fallback to per-session LRU simulator.
- **E-ISP Bridge (`EISP_API_URL`):** Forwards billing, QRIS checkout, and RouterOS queue actions with optional `Authorization: Bearer ${EISP_API_TOKEN}`.
- **EMVCo QRIS & RouterOS v7 Export:**
  - Dynamic QRIS payloads compute standards-compliant CRC16-CCITT checksums and 0.7% MDR (`70 bps`) net revenue telemetry.
  - 2-phase Safe Isolir (`preview-isolate-overdue` -> `isolate-overdue`) generates deterministic RouterOS v7 `.rsc` forward scripts (`/ppp secret set ... profile=AVATAR-ISOLIR`) and exact matching rollback scripts (`/ppp secret set ... profile=<original>`).

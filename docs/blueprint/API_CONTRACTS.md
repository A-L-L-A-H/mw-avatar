# AVATAR — API & Data Contracts Specification

**Date:** 2026-12-01  
**Scope:** Complete HTTP API contracts (`apps/web/app/api/*`), Go daemon bridge protocols (`apps/radar`, `apps/e-isp`), CALO OpenAI-compatible public MoE API, and Firestore database entity/security contracts (`firebase-blueprint.json`, `firestore.rules`).

---

## 1. Global HTTP API Conventions

- **Caching:** All API endpoints return `Cache-Control: no-store, max-age=0`.
- **Content-Type:** Strictly `application/json; charset=utf-8` (malformed JSON returns `400`).
- **Rate Limiting:** Excess write/inference calls return HTTP `429` with standard `Retry-After` (integer seconds).
- **Zero Vendor Disclosure Rule (CALO):** Public endpoints, headers, and error messages on `/api/calo/*` must **never** expose underlying third-party AI provider or vendor model names. Only AVATAR MoE persona IDs (`calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, `penipu-halu`) and abstract lane IDs (`moe-*`) are permitted.

---

## 2. Public Web API Contracts (`apps/web/app/api/`)

### 2.1 `POST /api/inquiries` — Public Brief Validation & Intake
- **Rate Limit:** 6 requests / 10 minutes per client IP (`inquiryIntakeRateLimiter`).
- **Request Body:**
  ```json
  {
    "name": "string (2..120, required)",
    "email": "email (5..200, required)",
    "organization": "string (0..160, optional)",
    "category": "contact | project_proposal | collaboration | partnership | general",
    "topic": "string (1..120, required)",
    "projectScope": "string (0..300, optional)",
    "budgetRange": "string (0..80, optional)",
    "timeline": "string (0..80, optional)",
    "message": "string (10..4000, required)",
    "locale": "id | en",
    "website": "honeypot string (must be empty)"
  }
  ```
- **Responses:**
  - `200 OK`: `{ "validated": ValidatedPublicInquiry, "rateLimitRemaining": number }`
  - `400 Bad Request`: `{ "error": string, "field"?: string }`
  - `429 Too Many Requests`: `{ "error": string }` + `Retry-After` header.
- **P0 Hardening Target:** Upgrade to either server-side Firestore persistence (via Firebase Admin SDK) or enforce Firebase App Check on client Firestore `/inquiries` creates so the rate limit cannot be bypassed.

### 2.2 `GET` & `POST /api/radar` — RADAR Workbench & Go Daemon Bridge
- **Upstream Proxy:** Uses validated `RADAR_API_URL` (`validateRadarDaemonUrl` SSRF guard, `2.5s` timeout); falls back to `local-mirror` (`lib/radar-engine.ts`).
- **Rate Limit:** `POST` capped at 30 req / 60s (`radarWriteRateLimiter`).
- **Endpoints & Actions:**
  - `GET /api/radar` → `{ source: 'go-daemon' | 'local-mirror', overview: RadarOverview }`
  - `GET /api/radar?report={json|csv|markdown}` → `{ source, format, body: string }` (`400` on invalid format)
  - `POST /api/radar` with `{ action: 'classify', domain: string (1..253) }` → `{ source, result: ClassificationResult }`
  - `POST /api/radar` with `{ action: 'ingest', router?: string, rawLog: string (max 500 lines) }` → `{ source, result: IngestResult, overview }`
  - `POST /api/radar` with `{ action: 'map-device', deviceId: string, label?: string, owner?: string, group?: string }` → `{ source, device, overview }` (`404` if missing)
  - `POST /api/radar` with `{ action: 'reset' }` → `{ source: 'local-mirror', overview }`

### 2.3 `GET` & `POST /api/eisp` — E-ISP Portable Billing & QRIS Bridge
- **Upstream Proxy:** Uses validated `EISP_API_URL` + optional `Authorization: Bearer ${EISP_API_TOKEN}` (`2.5s` timeout); falls back to `portable-simulator` (`lib/eisp-engine.ts`).
- **Rate Limit:** `POST` capped at 45 req / 60s (`eispWriteRateLimiter`).
- **Endpoints & Actions:**
  - `GET /api/eisp` → `{ source: 'go-daemon' | 'portable-simulator', snapshot: EispSnapshot }`
  - `GET /api/eisp?export=script` → `{ source, script: string }` (RouterOS `.rsc` bundle)
  - `POST /api/eisp` actions:
    - `preset` / `reset`: `{ action, preset: 'rtrw-3pop' | 'kos-hotspot' | 'tanggal-20' }`
    - `sync`: `{ action: 'sync', routerId?: string }`
    - `generate-invoices`: `{ action: 'generate-invoices' }`
    - `qris-create`: `{ action: 'qris-create', invoiceId: string }` → returns EMVCo QRIS payload + `CRC16` + `refId`
    - `qris-resolve`: `{ action: 'qris-resolve', refId: string, outcome: 'PAID' | 'FAILED' | 'EXPIRED' }` → on `PAID`, auto-queues/executes subscriber `RESTORE`
    - `subscriber-action`: `{ action: 'subscriber-action', subscriberId: string, jobAction: 'ISOLATE' | 'RESTORE' | 'SYNC_PROFILE', executeNow?: boolean }`
    - `isolate-overdue`: `{ action: 'isolate-overdue', executeNow?: boolean }`
    - `run-queue`: `{ action: 'run-queue' }`

### 2.4 `/api/calo` & OpenAI-Compatible `/api/calo/v1/*` — Hosted Public MoE AI
- **Public Persona Aliases (`5`):** `calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, `penipu-halu`.
- **Quota Limits:** Default `6 RPM` & `30 req/day` per guest key (`calo-guest-*`), configurable via `CALO_RPM_LIMIT` / `CALO_DAILY_LIMIT`; max prompt `4000` chars.
- **Standard Response Headers:** `X-Calo-Alias`, `X-Calo-Expert-Lane`, `X-Calo-Failover` (`true|false`), `X-Calo-Mode` (`moe-live | moe-preview`), `X-RateLimit-Limit-RPM`, `X-RateLimit-Remaining-RPM`, `X-RateLimit-Limit-Daily`, `X-RateLimit-Remaining-Daily`, `Retry-After` (on `429`).
- **Routes:**
  - `GET /api/calo?key={optional}` → `{ mode, architecture: 'mixture-of-experts', aliases: PublicCaloAlias[], quota, traces }`
  - `POST /api/calo` actions: `mint-key`, `reset-key`, `chat` (`{ guestKey, alias, prompt, simulateOutage?, locale? }`).
  - `GET /api/calo/v1/models` → OpenAI-compatible model list (`object: 'list'`, `owned_by: 'avatar-calo'`, MoE specialty & lane metadata — zero external vendor strings).
  - `POST /api/calo/v1/chat/completions` → Accepts `Authorization: Bearer calo-guest-...` (or `X-Calo-Key`), OpenAI `{ model, messages, simulate_outage? }` payload, returns standard `chat.completion` object + `calo` MoE telemetry block.
- **P0 Audit Alignment Note:** `apps/calo` Go daemon (`apps/calo/internal/server/http.go` & `router.go`) currently breaks this contract by emitting vendor strings (`gemini-*`, `live-gemini`). It must be sanitized/retired in P0 before `CALO_API_URL` is ever enabled in production.

---

## 3. Firestore Database & RBAC Contracts (`firestore.rules` + `firebase-blueprint.json`)

Default posture: **Global Default-Deny** (`match /{document=**} { allow read, write: if false; }`). All document IDs validated via `^[a-zA-Z0-9_\-]{1,128}$`.

| Collection Path | Entity Schema | Public Access | Verified Admin Access | Key Security Invariants |
|---|---|---|---|---|
| `/admins/{adminId}` | `AdminProfile` | None | `get` (self or owner); `list`/`create`/`update`/`delete` (owner only) | `uid == adminId`, `role in ['owner','admin']`, immutable `uid` & `createdAt` |
| `/inquiries/{inquiryId}` | `Inquiry` | `create` only (`status=='new'`, `priority=='medium'`, `assignedTo==''`) | Full `get`/`list`/`update`/`delete` | Immutable `referenceCode` & `createdAt`; anti-update-gap `affectedKeys().hasOnly(...)` |
| `/inquiries/{inquiryId}/notes/{noteId}` | `InquiryNote` | None (PII/internal isolated) | Full CRUD | `authorUid == request.auth.uid`; parent `/inquiries/{inquiryId}` must exist |
| `/projects/{projectId}` | `Project` | None | Full CRUD | `discipline in ['connect','host','build','run','radar','mixed']`; immutable `code`, `ownerUid`, `createdAt` |
| `/projects/{projectId}/tasks/{taskId}` | `ProjectTask` | None | Full CRUD | `kind in ['task','milestone']`; parent project existence check |
| `/projects/{projectId}/activity/{entryId}` | `ProjectActivity` | None | `get`/`list`/`create`/`delete` | **Append-only** (`allow update: if false;`); `authorUid == request.auth.uid` |

### Contract Drift to Resolve
- `Project.discipline` enum in `firestore.rules:120` & `firebase-blueprint.json:112` currently lists `['connect', 'host', 'build', 'run', 'radar', 'mixed']` — missing `'e-isp'` and `'calo'` for direct project tagging. Schedule additive enum expansion in P3 (`T-P3-05`) accompanied by `npm run rules:lint` and Firebase rules deploy.

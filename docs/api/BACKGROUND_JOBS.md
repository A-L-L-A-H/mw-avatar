# AVATAR Background Jobs, Async Pipelines & Lifecycle Management

Because AVATAR runs on a lightweight Next.js App Router runtime without an external message broker (no Redis/RabbitMQ dependency required), all asynchronous work, retries, circuit cooldowns, and memory eviction policies are implemented as bounded, deterministic, observable server-side workers.

---

## 1. Async Inquiry Owner Alert Pipeline (`InquiryWebhookDispatcher`)

- **Module:** `apps/web/lib/inquiry-webhook.ts`
- **Trigger:** Fired asynchronously from `POST /api/inquiries` (non-blocking) and explicitly from `POST /api/inquiries/notify`.
- **Execution Policy:**
  - **Per-attempt timeout:** `3,000 ms` (`AbortController`)
  - **Retry schedule:** Up to 3 attempts with exponential backoff (`1,000 ms` -> `4,000 ms` -> `12,000 ms`)
  - **Idempotency window:** `1 hour` deduplication map keyed by `referenceCode` (evicted lazily on dispatch)
  - **Dead-letter handling:** After 3 failed attempts, the anonymized delivery record (`referenceCode`, `category`, `attempts`, `lastError`, `failedAt`) is appended to a bounded ring buffer (`max 50` entries) visible via `GET /api/health` (`inquiryWebhook.deadLetterCount`).
  - **Unconfigured mode:** If `AVATAR_ALERT_WEBHOOK_URL` is unset, short-circuits immediately in `0 ms` with `{ status: "unconfigured", attempts: 0 }`.

---

## 2. E-ISP Queued RouterOS Execution & 2-Phase Safe Isolir

- **Module:** `apps/web/lib/eisp-engine.ts`
- **Job Lifecycle:** `QUEUED` -> `EXECUTED` (with timestamped command output and execution trigger tag: `MANUAL`, `BATCH_OVERDUE`, `AUTO_QRIS`, `AUTO_CASH`).
- **Auto-Restore Hook:**
  - Whenever an invoice for an `ISOLATED` subscriber transitions to `PAID` via `resolveQrisCheckout` or `recordCashPayment`, E-ISP immediately enqueues and executes a `RESTORE` RouterOS v7 command (`AUTO_QRIS` or `AUTO_CASH`), transitioning the subscriber back to `ACTIVE`.
- **2-Phase Safe Batch Isolir:**
  1. **Phase 1 (`preview-isolate-overdue`):** Computes a deterministic SHA-like fingerprint (`batchSnapshotToken`) over all currently `ACTIVE` subscribers with `OVERDUE` invoices, plus both `forwardScript` and `rollbackScript`. Zero state is mutated.
  2. **Phase 2 (`isolate-overdue`):** Verifies `confirmBatchToken` against the live overdue set. If any subscriber paid in the interim, aborts with `409 STALE_BATCH_SNAPSHOT` so an already-paid customer is never disconnected.

---

## 3. CALO Lane Circuit Breaker Lifecycle (`CaloLaneCircuitBreaker`)

- **Module:** `apps/web/lib/calo-engine.ts`
- **State Machine (per MoE lane):**
  - `CLOSED`: Normal traffic allowed. Tracks failure timestamps in a rolling `60,000 ms` window.
  - `OPEN_COOLDOWN`: Entered automatically when `failuresInWindow >= 3`. All requests short-circuit immediately to the fallback MoE lane for `45,000 ms`.
  - `HALF_OPEN`: Entered automatically when the 45-second cooldown elapses. Allows the next probe request:
    - On success -> transitions back to `CLOSED` and clears failure history.
    - On failure -> immediately re-enters `OPEN_COOLDOWN` for another `45,000 ms`.
- **Observability:** Current state, failure count, and remaining cooldown milliseconds are exposed anonymously under `GET /api/health` (`calo.lanes`).

---

## 4. Bounded In-Memory State & Eviction Policies

To prevent unbounded memory growth in long-lived Node.js containers, every in-memory store enforces strict caps and TTL eviction:

| Store | Location | Max Capacity | TTL / Window | Eviction Strategy |
| --- | --- | --- | --- | --- |
| RADAR Sandbox Sessions | `apps/web/app/api/radar/route.ts` | `200` sessions | `30 min` idle | Expired-first sweep + oldest-LRU eviction |
| E-ISP Sandbox Sessions | `apps/web/app/api/eisp/route.ts` | `200` sessions | `30 min` idle | Expired-first sweep + oldest-LRU eviction |
| Inquiry `Idempotency-Key` Cache | `apps/web/app/api/inquiries/route.ts` | `500` keys | `10 min` | TTL purge on write + FIFO eviction |
| Inquiry Webhook Dedupe Map | `apps/web/lib/inquiry-webhook.ts` | Bounded by rate limit | `60 min` | TTL sweep per dispatch |
| Webhook Dead-Letter Ring Buffer | `apps/web/lib/inquiry-webhook.ts` | `50` records | Rolling | FIFO shift (`deadLetters.shift()`) |
| CALO Guest Key Mint Limiter | `apps/web/lib/calo-server.ts` | Bounded per active IP | `60 min` | Sliding timestamp filter (`3/hr/IP`) |
| CALO Redacted Trace Log | `apps/web/lib/calo-server.ts` | `25` entries | Rolling | FIFO slice; prompts never stored raw |

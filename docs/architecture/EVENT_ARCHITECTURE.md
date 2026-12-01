# AVATAR — EVENT, SCHEDULING & BACKGROUND WORK ARCHITECTURE

**Date**: 2026-12-01  
**Design Principle**: *Synchronous by default; asynchronous ONLY when decoupling protects user latency or handles unreliable external networks.* AVATAR intentionally deploys **zero external message brokers** (no Kafka, RabbitMQ, SQS, or Celery) at current workshop scale.

---

## 1. Synchronous vs. Asynchronous Decision Matrix

| Operation | Execution Mode | Rationale |
| :--- | :---: | :--- |
| Inquiry validation & Firestore `writeBatch` | **Synchronous** | Visitor needs immediate receipt (`AVT-XXXXXX`) and lookup token (`< 600ms`). |
| Owner Inquiry Alert Webhook (`PROP-01`) | **Asynchronous (Fire-and-Retry)** | External Telegram/Email API outages MUST NEVER delay or fail a client's inquiry submission. |
| Inquiry → Project Conversion (`PROP-04a`) | **Synchronous Atomic Batch** | Admin expects immediate navigation to the newly created `PRJ-XXXX`; all 5 writes commit in `< 400ms`. |
| CALO MoE Streaming Completion (`PROP-03b`) | **Synchronous Streaming (SSE)** | Interactive developer/Playground UX requires immediate token streaming, not background job polling. |
| CALO Upstream Lane Failover & Cooldown | **Synchronous (1-Hop) + Lazy Timer** | 1 immediate fallback hop preserves UX; 45s cooldown expiration is checked lazily by timestamp (`now > cooldownUntil`) — zero background cron thread needed. |
| E-ISP Monthly Invoice Generation & Overdue Sweep | **In-Process Scheduled (Go Ticker + Boot Catch-Up)** | Local operator host may reboot or power off; deterministic idempotent catch-up on boot eliminates missed billing days. |
| E-ISP Batch MikroTik Isolir (`PROP-05`) | **Human-Gated Synchronous Batch** | Never runs blindly in the background; requires fresh dry-run snapshot hash + rollback `.rsc` download. |
| RADAR Local Retention Pruning & `envmon` Snapshot | **In-Process Scheduled (Go Ticker)** | Lightweight local disk/memory hygiene with zero external scheduler infrastructure. |

---

## 2. Domain Events & Lightweight Dispatch Topology

```
[Cloud Web Events]
  InquirySubmitted ─────────▶ Async Owner Webhook Dispatcher (3s timeout, 3x exp backoff)
                              └─ After 3 failures -> Record webhookStatus='failed' (Dead-Letter Badge in /admin)

  WorkbenchInteraction ─────▶ Zero-PII Aggregate Telemetry Beacon (PROP-07, non-blocking sendBeacon/track)

[Local Edge Daemon Events (In-Process Go)]
  Daily 00:05 Local Ticker ─▶ E-ISP Overdue Sweep (UNPAID -> OVERDUE) [Idempotent, non-disruptive]
  Monthly 1st-Day Ticker ───▶ E-ISP Invoice Generator (keyed on subscriberId+period) [Idempotent]
  Hourly Ticker ────────────▶ RADAR Retention Pruner (drops observations older than retentionDays)
  On-Demand / Poll Ticker ──▶ RADAR Router Health & envmon Probe (interval >= 15s, no tight retry loops)
```

---

## 3. Webhook Delivery, Retry, Backoff & Dead-Letter Design (`PROP-01`)

- **Trigger**: Validated new inquiry creation (`/api/inquiries/notify`).
- **Payload Minimization**: Sends ONLY `{ event: "inquiry.created", version: "1", referenceCode: "AVT-XXXXXX", category, topic, locale, adminUrl }` — zero client email/message body sent over third-party webhook relays unless explicitly configured by owner.
- **Idempotency & Deduplication**: Every webhook request includes header `X-Avatar-Event-Id: inq_<id>_created` and in-process/store deduplication set so browser retries never spam the owner twice for the same inquiry.
- **Retry Policy (Bounded Exponential Backoff + Jitter)**:
  - Attempt 1: Immediate (`3s` timeout)
  - Attempt 2: `+1s` (+ 0–250ms jitter, `3s` timeout)
  - Attempt 3: `+4s` (+ 0–500ms jitter, `3s` timeout)
  - Attempt 4 (final): `+12s` (+ 0–500ms jitter, `3s` timeout)
  - Non-retryable HTTP `400`/`401`/`403`/`404` immediately stop retrying and flag misconfiguration.
- **Dead-Letter Handling (Zero Extra Infra)**:
  - Failed dispatches write a lightweight failure marker visible as an amber `Alert Failed — Retry` badge inside `/admin` (or structured server error log), allowing 1-click manual retry once the webhook URL/bot token is fixed.

---

## 4. In-Process Deterministic Go Schedulers (`RADAR` & `E-ISP`)

Because RT/RW Net operators run `RADAR` and `E-ISP` on laptops, mini-PCs, or Armbian STBs that occasionally lose power:
1. **Boot Catch-Up Rule**: On startup (`cmd/eisp/main.go` and `cmd/radar/main.go`), the daemon checks `lastScheduledRunAt`. If today's overdue sweep or retention prune has not run, it executes once immediately after loading the JSON snapshot.
2. **Jittered Tickers**: Periodic tasks use `time.Ticker` with small jitter and respect `context.Context` cancellation on `SIGINT`/`SIGTERM` so in-flight atomic JSON writes always finish before process exit.
3. **Ordering Guarantee**: Single-writer mutex (`sync.RWMutex`) guarantees strictly serialized state transitions inside each local daemon—no out-of-order event race conditions.

---

## 5. CALO MoE Lane Circuit Breaker State Machine (`PROP-03b`)

```
             (3 consecutive 429/5xx in 60s)
  ┌────────┐ ─────────────────────────────▶ ┌───────────────┐
  │ CLOSED │                                │ OPEN_COOLDOWN │ (45s TTL; bypass primary
  └────────┘ ◀───────────────────────────── │               │  straight to fallback lane)
      ▲       (probe succeeds: 200 OK)      └───────┬───────┘
      │                                             │ (now >= cooldownUntil)
      │                                             ▼
      │                                     ┌───────────────┐
      └─────────────────────────────────────│   HALF_OPEN   │ (allow 1 probe request;
               (probe fails -> reopen 45s)  └───────────────┘  re-open 45s on 429/5xx)
```

---

## 6. Event Observability

- **Structured JSON Logs**: Every async webhook attempt, failover hop, circuit transition, and Go scheduler sweep emits a single-line structured log containing `{ eventType, entityId, attempt, status, latencyMs }` — **never** logging credentials, raw inquiry PII, or CALO prompt text.
- **Surface Visibility**: Operational status is surfaced directly where humans already look (`/admin` webhook health badge, `E-ISP` last-sweep timestamp, `CALO` lane status indicator `NOMINAL / COOLDOWN` with zero vendor names).

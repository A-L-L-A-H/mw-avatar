# AVATAR — LOW-MAINTENANCE AUTOMATION STRATEGY

**Guiding Principle**: *Automate repetitive, error-prone, deterministic work; keep humans explicitly in the loop for destructive, financial, or network-disruptive actions.*  
**Architecture Bias**: Zero unnecessary external job brokers (no Kafka/RabbitMQ/Celery bloat). Prefer atomic Firestore transactions, deterministic Go daemon schedulers, idempotent HTTP webhooks, and reproducible `.rsc` rollback artifacts that a lean team can inspect and debug in under 5 minutes.

---

## 1. Non-Negotiable Safety Rules for Every AVATAR Automation

1. **Human-in-the-Loop Approval Gate**: Any automation that **isolates live internet subscribers**, **revokes admin RBAC access**, **permanently deletes records**, or **overrides financial ledger states** MUST pause at a human confirmation gate showing exact impact counts + preview/rollback artifacts.
2. **Idempotency by Construction**: Every job, webhook, invoice run, and conversion uses a deterministic key (`subscriberId + period`, `sourceInquiryId`, `Idempotency-Key`, or `batchSnapshotHash`) so re-running an operation never duplicates money, projects, or router commands.
3. **Zero Silent Failures**: Background failures (webhook outage, router timeout, upstream MoE lane 429) must emit structured audit entries and visible operator status badges (`AvatarStatusLabel` / `AvatarNotice`), never disappear silently.
4. **Zero Vendor Leakage (`CALO`)**: Automated failover and health diagnostics inside CALO strictly log and surface internal MoE lane identifiers (`moe-express-01`, `moe-reasoning-02`) and public aliases (`calo-kilat`, `dukun-kode`) — never external AI provider names.

---

## 2. Automation Catalog (13 Operational Domains)

### 01 · Self-Service Configuration
- **Scope**: Public visitor sandbox presets (`RADAR` / `E-ISP`), guest key minting (`CALO`), and local operator daemon setup (`RADAR` Phase-5 `/api/v1/setup/*`).
- **Mechanism**:
  - Public web sandboxes initialize client-isolated presets automatically (`PROP-02`) with instant 1-click reset.
  - Local RADAR Go daemon auto-detects uninitialized state (`needsSetup: true`) and guides operator through one-time superuser + RouterOS v7 REST/syslog setup.
  - CALO self-service guest key minting (`mint-key`) issues scoped `calo-guest-*` tokens automatically within IP caps (`3 keys / hour / IP`).
- **Permission**: Public visitor (sandbox & capped `mint-key`); Local LAN operator (RADAR first-run setup, locked once initialized).
- **Visibility**: Explicit `MODE: LOCAL SANDBOX` vs `MODE: LIVE GO DAEMON` indicator; active guest key quota counters displayed inline.
- **Idempotency**: Sandbox reset is deterministically repeatable; RADAR setup refuses re-initialization once superuser exists (`409 Conflict`).
- **Retry Policy**: Immediate client retry for transient network errors; IP-capped `429` with `Retry-After` on excessive key minting.
- **Auditability**: Local Go daemon logs setup timestamp and configured router host (never plaintext password); CALO logs hashed key prefix creation.
- **Approval Gate**: None for sandbox/guest key; explicit password confirmation required for local RADAR superuser creation.
- **Recovery Path**: Client sandbox resets cleanly via `Reset Sandbox`; local RADAR operator can reset superuser only via local shell CLI flag on the host machine (preventing remote takeover).

---

### 02 · Automated Validation
- **Scope**: Contact brief validation (`POST /api/inquiries`), Firestore security schema enforcement (`firestore.rules`), RouterOS `.rsc` script injection sanitization (`E-ISP`), domain/CSV formula sanitization (`RADAR`), and `CALO` prompt/alias/vendor-leak sanitization.
- **Mechanism**: Synchronous schema guards shared via `@avatar/db` (`F-12`) + Go parser strict allowlists + CI unit tests (`node --test`, `go test`, `npm run rules:lint`).
- **Permission**: Enforced automatically on every request (Public, Admin, Owner, Daemon).
- **Visibility**: Inline field-level validation messages (`aria-invalid`, `aria-describedby`) on UI forms; structured `400` error payloads on APIs; CI gate failures on PRs.
- **Idempotency**: Pure functions — 100% deterministic and side-effect free.
- **Retry Policy**: No automatic retry on `400` validation errors (caller must fix input; UI preserves typed form draft).
- **Auditability**: Rejected malicious patterns (honeypot trips, SSRF URL attempts, injection characters) logged as structured security counters without storing raw PII.
- **Approval Gate**: Automated enforcement (no bypass allowed in production).
- **Recovery Path**: User edits flagged field without losing draft; malformed RADAR log lines are skipped cleanly while valid lines in the same batch still process.

---

### 03 · Scheduled Operations
- **Scope**:
  1. `E-ISP` monthly invoice generation (`YYYY-MM`) & overdue status sweep (`UNPAID → OVERDUE` after `dueDate`).
  2. `RADAR` periodic host environment telemetry snapshot (`envmon` CPU/RAM/disk) and configurable privacy log retention pruning (e.g., 7/14/30-day rolling purge on local daemon).
  3. `CALO` UTC midnight daily quota counter reset & 45-second upstream lane cooldown expiration.
- **Mechanism**: In-process deterministic schedulers inside local Go binaries (`time.Ticker` with jitter) and lazy UTC-day rollover checks in serverless routes (zero external cron server required for CALO).
- **Permission**: System-internal (Go daemon owner configures retention days & billing due day in local config).
- **Visibility**: E-ISP ledger displays `Last Billing Cycle Run` & `Overdue Count`; RADAR shows `Retention Window` & next prune timestamp; CALO returns `X-RateLimit-Reset` header.
- **Idempotency**:
  - E-ISP invoice generator keys strictly on `(subscriberId, period)` — running 5 times in the same month creates exactly 1 invoice per subscriber.
  - Overdue sweep only transitions `UNPAID` where `now > dueDate` — never touches `PAID` invoices.
  - Retention pruning deletes strictly records with `observedAt < cutoff`.
- **Retry Policy**: If local daemon is powered off at scheduled time (common on STB/laptop deployments), missed catch-up run executes automatically once on next boot with idempotency locks.
- **Auditability**: Every scheduled billing cycle and retention sweep writes an append-only local operational log entry (`runId`, `timestamp`, `recordsAffected`, `durationMs`).
- **Approval Gate**:
  - Invoice generation & overdue flagging: **Auto-safe** (non-disruptive ledger state).
  - **Batch MikroTik Isolir**: **NEVER fully automated without opt-in review** — scheduled sweep only marks invoices `OVERDUE` and prepares a dry-run preview; operator explicitly approves batch isolir execution (`PROP-05`).
- **Recovery Path**: Atomic temp-file-then-rename ledger snapshots (`ledger.json.bak`) allow instant rollback of local E-ISP state before any billing run.

---

### 04 · Notifications & Reminders
- **Scope**:
  1. Instant AVATAR Owner alert webhook on new `/contact` inquiry (`PROP-01`).
  2. Polite WhatsApp billing reminder & instant payment receipt templates generated by `E-ISP` (`PROP-05`).
  3. Zero-PII self-service status update reflection on `/inquiry_status/{hash}`.
- **Mechanism**:
  - Inquiry alert: Async server-side `POST` to `AVATAR_ALERT_WEBHOOK_URL` (Telegram Bot API or email webhook) containing only `referenceCode`, `category`, `topic`, and `/admin` deep link (minimal PII in webhook payload).
  - E-ISP WhatsApp messages: Deterministic Bahasa Indonesia template composer (polite tone, exact Rupiah, QRIS/cash instructions) ready for 1-click WA Web/desktop dispatch or optional operator WA gateway hook.
- **Permission**: System-triggered on validated inquiry intake; Operator-triggered (or explicitly enabled) for subscriber WA reminders.
- **Visibility**: `/admin` inquiry detail shows `Alert Sent` or `Alert Failed (Retry)` indicator; E-ISP invoice row shows `Reminder Prepared / Sent` timestamp.
- **Idempotency**: Notification dispatch keyed on `(entityId, eventType, version)` — prevents spam loops on retries.
- **Retry Policy**: Owner webhook retries 3× with exponential backoff (`1s → 4s → 12s`, `3s` request timeout); after 3 failures, marks `webhookStatus: 'failed'` for manual visibility without blocking inquiry creation.
- **Auditability**: Notification attempt count, status code, and timestamp recorded on operational metadata (excluding message secrets).
- **Approval Gate**: Owner alert is automatic; outbound subscriber WA blasts require operator click/preview so wrong amounts are never mass-sent.
- **Recovery Path**: One-click `Resend Alert` in `/admin` or copyable WA text fallback in `E-ISP`.

---

### 05 · Data Synchronization
- **Scope**:
  1. `RADAR → E-ISP` subscriber & DHCP/PPPoE router profile discovery sync.
  2. `Inquiry Status → Public Zero-PII Shadow` sync (`/inquiries/{id}` → `/inquiry_status/{hash}`).
  3. `Inquiry → Project` atomic conversion sync (`PROP-04`).
- **Mechanism**:
  - `RADAR → E-ISP`: Local HTTP pull (`apps/e-isp/internal/radarclient/client.go`) from operator's LAN RADAR daemon.
  - Firestore projections: Updated inside the same Firestore `writeBatch` as the primary document mutation (eliminating eventual-consistency drift).
- **Permission**: Local daemon bearer token (`RADAR → E-ISP`); verified `isAdmin()` (`Firestore writeBatch`).
- **Visibility**: E-ISP displays `Last Synced from RADAR`, `New Devices Found`, and `Unmapped Devices`; `/admin` displays linked project badge (`PRJ-...`) directly on the inquiry row.
- **Idempotency**:
  - RADAR sync matches on stable `(routerId, mac/pppoeUsername)` — updates IP/online status without duplicating subscriber rows or overwriting manual billing plans.
  - Inquiry conversion checks existing `sourceInquiryId` guard before executing batch.
- **Retry Policy**: Local RADAR sync retries 2× on LAN timeout (`2s`, `5s`), then surfaces offline banner while keeping cached subscriber list operational.
- **Auditability**: Sync summary (`added`, `updated`, `unchanged`, `timestamp`) appended to E-ISP sync history; Firestore conversion appends immutable notes to both inquiry and project.
- **Approval Gate**: Auto-sync adds discovered hosts as `UNASSIGNED` drafts; assigning a paid billing plan requires operator confirmation.
- **Recovery Path**: Re-running RADAR sync is safe and non-destructive; Firestore `writeBatch` rolls back all writes automatically if any single document fails.

---

### 06 · Reconciliation
- **Scope**: `E-ISP` daily financial reconciliation comparing **EMVCo QRIS settlements**, **Technician Cash Collections ("Setor Tunai")**, **Bank Transfers**, and **MDR Fee Deductions** against issued invoices (`PROP-05`).
- **Mechanism**: Pure deterministic ledger reducer computing `Gross Billed`, `QRIS Collected`, `MDR Fees`, `Cash Held by Technicians (Unsettled)`, `Cash Verified by Cashier (Settled)`, `Net Revenue`, and `Discrepancy Flags` (`DUPLICATE_PAYMENT_CONFLICT`, `AMOUNT_MISMATCH`).
- **Permission**: Cashier / ISP Owner (`E-ISP` local operator).
- **Visibility**: Dedicated Reconciliation Summary Strip inside E-ISP Workbench with per-technician unsettled cash breakdown and explicit red/amber discrepancy alerts.
- **Idempotency**: Marking a technician's cash batch as `Settled` stamps an immutable `settlementBatchId` + timestamp on those exact unpaid-to-cashier cash receipts; clicking twice is a no-op.
- **Retry Policy**: Pure deterministic calculation — recomputes instantly on any ledger change.
- **Auditability**: Every payment state transition records `paymentMethod`, `collectedBy`, `recordedAt`, `mdrFeeIdr`, `netAmountIdr`, and `cashSettledAt`.
- **Approval Gate**: **Mandatory human sign-off** (`Verifikasi Setoran Tunai`) before moving technician-held cash into `Verified Cashier Balance`, and mandatory operator review on any `DUPLICATE_PAYMENT_CONFLICT` (e.g., subscriber paid QRIS after giving cash to technician).
- **Recovery Path**: Ledger never overwrites prior payment records — adjustments are appended as explicit credit/refund notes for the next billing period.

---

### 07 · Diagnostics
- **Scope**:
  1. `RADAR` RouterOS v7 REST API / syslog connectivity pre-flight (`POST /api/v1/routers/test`) + host hardware health (`GET /api/v1/environment` via `envmon`) (`PROP-06`).
  2. `CALO` automatic upstream MoE lane health & 45-second cooldown circuit breaker (`PROP-03`).
- **Mechanism**:
  - RADAR pre-flight checks TCP reachability, TLS/cert status, auth validity, and RouterOS version without mutating router config.
  - CALO tracks consecutive upstream `429`/`5xx` errors per MoE lane; hitting `3` failures in `60s` automatically trips a `45s` cooldown that routes traffic straight to the healthy fallback lane.
- **Permission**: Local operator (RADAR pre-flight); System-internal (CALO circuit breaker).
- **Visibility**: RADAR renders `AvatarInstrumentBay` with clear `CONNECTED / AUTH REQUIRED / TLS WARNING / OFFLINE` states; CALO exposes `X-Calo-Failover: true` and anonymized lane status (`DEGRADED / COOLDOWN / NOMINAL`) in Playground telemetry — zero external vendor names.
- **Idempotency**: Read-only probes; cooldown state transitions are timestamp-bounded and self-healing.
- **Retry Policy**: RADAR diagnostic runs on demand (no tight retry loop that could lock RouterOS login); CALO half-open probes primary lane once after 45s cooldown expires.
- **Auditability**: Last diagnostic timestamp + error class logged locally; CALO records failover count and latency per lane.
- **Approval Gate**: Read-only — no approval gate required.
- **Recovery Path**: CALO auto-heals automatically once primary lane returns `200 OK`; if both lanes fail, returns clean `502` and **refunds the caller's daily quota counter**.

---

### 08 · Admin Tooling
- **Scope**: Owner-only Team & RBAC management (`Tab 03` in `/admin`, `PROP-04`), Inquiry Triage & Project Conversion, and Firestore Rules CI lint (`npm run rules:lint`).
- **Mechanism**: Direct Firestore UI backed by strict `firestore.rules` (`isOwnerEmail()` for `/admins/{uid}`, `isAdmin()` for inquiries/projects).
- **Permission**: `owner` only for RBAC provisioning/revocation; `owner` & active `admin` for inquiry/project management.
- **Visibility**: Active/Inactive admin roster with role tags, last updated timestamp, and anti-lockout badge on Owner row.
- **Idempotency**: Updating an admin's `active` status or role writes exact normalized 7-field profile; toggling to current state is a no-op.
- **Retry Policy**: Client-side single retry prompt on network timeout; zero silent retries on permission (`403`) errors.
- **Auditability**: Soft-deactivation (`active: false`) preserves `authorUid` audit history across all past inquiry notes and project activity entries.
- **Approval Gate**: **Mandatory modal confirmation** with explicit identity check before revoking an admin's access or deleting an inquiry; hard anti-lockout guard blocks Owner from deactivating themselves.
- **Recovery Path**: Owner can reactivate a deactivated admin in 1 click (`active: true`) without recreating their UID or losing history.

---

### 09 · Audit Trails
- **Scope**: Append-only inquiry notes (`/inquiries/{id}/notes`), immutable project activity logs (`/projects/{projectId}/activity`), E-ISP payment/isolir execution ledger, and CALO routing traces.
- **Mechanism**:
  - Firestore rules enforce `allow update: if false` on project activity (`firestore.rules:297`) and `authorUid == request.auth.uid` on notes.
  - E-ISP appends immutable `JobRecord` entries (`trigger`, `subscriberId`, `command`, `timestamp`, `batchHash`) to local ledger.
  - CALO appends privacy-safe routing trace metadata (`alias`, `laneId`, `status`, `latencyMs`, `failover`) — never storing prompt text or PII.
- **Permission**: Read by authorized Admin/Operator; write strictly system-enforced on state transitions.
- **Visibility**: Chronological timeline inside `/admin` detail drawers, E-ISP job log tab, and CALO Playground trace inspector.
- **Idempotency**: Audit writes bundled atomically with parent state mutation (`writeBatch` / Go mutex lock) so retries never create orphaned duplicate log entries.
- **Retry Policy**: Bound to parent transaction retry.
- **Auditability**: Self-verifying (append-only, server timestamp `request.time`).
- **Approval Gate**: Automatic & non-bypassable.
- **Recovery Path**: Immutable by design; corrections are recorded as subsequent corrective audit entries.

---

### 10 · Bulk Operations
- **Scope**:
  1. `E-ISP` Batch `isolate-overdue` (isolating multiple overdue subscribers in MikroTik).
  2. `RADAR` Batch log paste ingestion (up to `500` lines / `256 KiB`).
  3. `/admin` Bulk inquiry status archive (optional future convenience — only for already `rejected` inquiries).
- **Mechanism**:
  - **E-ISP Batch Isolir (2-Phase Dry-Run Protocol)**:
    1. Phase 1 (`preview-isolate-overdue`): Computes exact affected subscriber list, generates forward `isolate-YYYYMMDD.rsc` AND paired **`rollback-restore-YYYYMMDD.rsc`**, hashes the snapshot (`batchSnapshotHash`), and displays exact count.
    2. Phase 2 (`isolate-overdue` with `confirmBatchToken == batchSnapshotHash`): Re-verifies no listed subscriber paid in the last seconds; if anyone paid since preview, **aborts stale batch cleanly** and forces fresh preview!
- **Permission**: Local ISP Owner/Operator (`E-ISP`); Visitor/Operator (`RADAR` log paste).
- **Visibility**: Explicit preview modal listing every affected subscriber name, overdue amount, and downloadable rollback `.rsc` BEFORE unlocking the execute button.
- **Idempotency**: Each subscriber job keyed on `(batchId, subscriberId)` — already-`ISOLATED` subscribers are skipped cleanly.
- **Retry Policy**: Partial batch execution tracks per-subscriber status (`QUEUED / APPLIED / FAILED`); operator can retry strictly `FAILED` items without re-running `APPLIED` items.
- **Auditability**: Batch record stores operator trigger, snapshot hash, affected IDs, forward `.rsc`, and rollback `.rsc`.
- **Approval Gate**: **Mandatory human review + explicit confirmation token** + pre-generated rollback `.rsc` download.
- **Recovery Path**: Execute the auto-generated `rollback-restore-YYYYMMDD.rsc` directly in MikroTik Terminal or Winbox to restore every affected subscriber in seconds.

---

### 11 · Safe Retry & Recovery
- **Scope**: Transient failures across Inquiry Webhooks (`PROP-01`), CALO MoE Upstream Inference (`PROP-03`), Firestore Batch Writes (`PROP-04`), and Local E-ISP Ledger Persistence.
- **Mechanism**:
  - **Bounded Exponential Backoff + Jitter**: Max `3` retries for webhooks; max `1` automatic failover hop (Primary → Fallback lane) for CALO (never infinite retry storms!).
  - **Quota Refund Invariant**: If CALO fails on both Primary and Fallback (`502`), the caller's daily quota deduction is rolled back.
  - **Atomic File Persistence**: E-ISP and RADAR Go stores write to `*.tmp` + `fsync` + atomic `os.Rename`, keeping previous `*.bak` snapshot.
- **Permission**: System-automatic for safe transient retries; Operator-triggered for dead-letter webhook retries.
- **Visibility**: Explicit status badges (`Retrying 2/3`, `Failover Active`, `Failed — Manual Retry Available`).
- **Idempotency**: Every retried operation carries its original idempotency key.
- **Retry Policy**: Strictly bounded (max 3 attempts); never retries `400`/`401`/`403`/`422`.
- **Auditability**: Retry attempts and final outcome logged with error code.
- **Approval Gate**: Automatic within bounded limits; manual approval required once moved to dead-letter state.
- **Recovery Path**: Dead-letter retry button in `/admin`; `.bak` ledger restore command for local Go daemons.

---

### 12 · Operational Dashboards
- **Scope**:
  - `/admin` Workshop Overview (Open Inquiries, Conversion Pipeline, Active Projects, Webhook Health, Team RBAC status).
  - `RADAR` Local Instrument Bay (Router Reachability, Host CPU/RAM/Disk via `envmon`, Top Categories, Active Devices).
  - `E-ISP` Billing Pulse Strip (Active vs Isolated Lines, Collection Rate %, Cash vs QRIS Net Balance, Pending Technician Settlements).
- **Mechanism**: Computed directly from live Firestore queries / local Go daemon endpoints — zero separate data warehouse or ETL pipeline to maintain.
- **Permission**: Authenticated `admin`/`owner` (`/admin`); local LAN operator (`RADAR`/`E-ISP` daemons).
- **Visibility**: High-contrast tabular displays (`tabular-nums`, Swiss editorial hierarchy) with explicit `Last Refreshed` timestamp and degraded-mode banners if offline.
- **Idempotency**: Read-only views.
- **Retry Policy**: Manual refresh button + gentle non-aggressive polling (`>= 30s` only when tab is visible via `document.visibilityState`).
- **Auditability**: Read-only; no mutations performed.
- **Approval Gate**: None (read-only).
- **Recovery Path**: Graceful offline/stale banner retaining last known snapshot without crashing UI.

---

### 13 · Automated Reports
- **Scope**:
  1. `RADAR` exportable Network Activity Reports (`CSV`, `JSON`, `Markdown`) with **one-click Privacy Anonymization (`anonymize=true`)** (`PROP-06`).
  2. `E-ISP` Monthly Billing & Cash-vs-QRIS Reconciliation Export (`CSV` / `JSON`).
- **Mechanism**: Pure deterministic report builders (Go + TS parity) with CSV formula-injection escaping (`=`, `+`, `-`, `@` prefixed safely) and deterministic export-scoped device pseudonymization (`HOST-01`, `MAC-REDACTED`).
- **Permission**: Local operator (daemon mode) or visitor (browser-local sandbox data only).
- **Visibility**: Explicit banner showing `PRIVACY MODE: ANONYMIZED` vs `RAW LAN IDENTIFIERS` before download.
- **Idempotency**: Deterministic output for identical snapshot + flags.
- **Retry Policy**: On-demand generation; instant client retry.
- **Auditability**: Report header embeds generation timestamp, window range, and anonymization flag (`anonymized: true|false`).
- **Approval Gate**: Operator chooses raw vs anonymized mode before export (defaulting to `anonymize: true` for shareable executive reports).
- **Recovery Path**: Non-destructive read-only export; re-exportable anytime within configured retention window.

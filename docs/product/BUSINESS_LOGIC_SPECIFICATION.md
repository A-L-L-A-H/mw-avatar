# AVATAR — BUSINESS LOGIC SPECIFICATION

**Scope**: Formal behavioral contract for AVATAR's 6 core operational workflows. Every workflow specifies triggers, preconditions, inputs, validations, decision tables, state transitions, transaction boundaries, idempotency, concurrency, error recovery, and audit trails.

---

## WORKFLOW 1 · Public Inquiry Intake → Admin Triage → Atomic Project Conversion

### State Diagram
```
[VISITOR SUBMIT]
       │ (validate + rate-limit + idempotency)
       ▼
    ┌─────┐
    │ NEW │──────────────────────────────────────────┐
    └──┬──┘                                          │
       ▼                                             ▼
 ┌───────────┐    ┌───────────┐    ┌───────────────┐ │  ┌──────────┐
 │ REVIEWING │───▶│ QUALIFIED │───▶│ IN_DISCUSSION │─┼─▶│ REJECTED │
 └───────────┘    └───────────┘    └───────┬───────┘ │  └────┬─────┘
                                           ▼         │       │
                                   ┌───────────────┐ │       ▼
                                   │ PROPOSAL_SENT │ │  ┌──────────┐
                                   └───────┬───────┘ └─▶│ ARCHIVED │
                                           ▼            └──────────┘
                                   ┌───────────────┐
                                   │   ACCEPTED    │══(ATOMIC BATCH)══▶ [PROJECT: PLANNING]
                                   └───────────────┘
```

### Formal Contract
- **Trigger**:
  1. Visitor submits `/[locale]/contact` form (`POST /api/inquiries`).
  2. Verified Admin updates inquiry status or clicks **"Convert to Project"** in `/[locale]/admin`.
- **Preconditions**:
  - Intake: Honeypot field `website` is empty; client IP under sliding limit (`5 req / 10 min`).
  - Conversion: Actor passes `isAdmin()` RBAC; inquiry exists and is not `archived`/`rejected`.
- **Inputs & Validation**:
  - `name` (`2..120` chars), `email` (RFC format, `5..200`), `category` ∈ `{contact, project_proposal, collaboration, partnership, general}`, `topic` (`1..120`), `message` (`10..4000`), `locale` ∈ `{id, en}`, optional `Idempotency-Key` header (UUIDv4).
- **Decision Table (Inquiry → Project Conversion)**:

| Inquiry Status | Existing Project with `sourceInquiryId == inquiry.id`? | System Decision |
| :---: | :---: | :--- |
| `new` / `reviewing` / `qualified` / `in_discussion` / `proposal_sent` | **No** | Execute atomic `writeBatch`: create Project (`planning`), set Inquiry `accepted`, append Inquiry `status_change` note, append Project activity log. |
| Any | **Yes** | **Idempotent Block**: Do NOT create duplicate project; return existing `project.id` & navigate admin to existing project with notice. |
| `rejected` / `archived` | **No** | Reject with validation error (`"Re-open inquiry before converting to project"`). |

- **Transaction Boundary & Concurrency**:
  - Conversion MUST execute inside a single Firestore `writeBatch` / `runTransaction` (replacing current non-atomic 2-call pattern in `admin-shell.tsx:416-443`).
  - Deterministic project link guard (`sourceInquiryId` indexed query or deterministic conversion lock doc) prevents concurrent double-clicks by two admins.
- **Outputs & Side Effects**:
  - On Intake: Firestore `/inquiries/{id}`, zero-PII `/inquiry_status/{hash}`, async owner webhook alert (non-blocking, 3x retry).
  - On Conversion: `/projects/{projectId}`, `/inquiries/{id}` updated, `/inquiries/{id}/notes/{noteId}` + `/projects/{projectId}/activity/{entryId}` appended.
- **Error & Recovery Paths**:
  - Rate limited → `429` + `Retry-After` + preserve user's typed draft in form state (never wipe textarea!).
  - Webhook delivery failure → inquiry still saved; failure queued for admin retry badge.
  - Batch write failure → zero partial mutation; admin sees `role="alert"` banner with retry button.
- **Audit Requirements**: Immutable `createdAt == request.time`, `authorUid == request.auth.uid`, append-only project activity (`allow update: if false` in `firestore.rules:297`).

---

## WORKFLOW 2 · E-ISP Portable Billing → EMVCo QRIS / Cash Settlement → Safe MikroTik Execution

### State Diagram (Invoice & Subscriber Line)
```
Invoice:    [UNPAID] ──(dueDate passed)──▶ [OVERDUE]
               │                              │
               └──(QRIS PAID / CASH PAID)─────┴──▶ [PAID] (terminal; locks duplicate payment)

Subscriber: [ACTIVE] ──(ISOLATE + Rollback .rsc)──▶ [ISOLATED]
               ▲                                        │
               └────(AUTO_QRIS / CASH RESTORE)──────────┘
```

### Formal Contract
- **Triggers**: (a) `sync` from RADAR, (b) `generate-invoices` for period `YYYY-MM`, (c) `qris-create` / `qris-resolve` / `record-cash-payment`, (d) `preview-isolate-overdue` → confirmed `isolate-overdue`.
- **Preconditions**: RADAR router discovery data available (or preset loaded in sandbox); subscriber mapped to valid `BillingPlan` (`priceIdr > 0`).
- **Validation & Security**:
  - RouterOS command interpolation (`buildRouterOsCommand`) MUST strip shell/script injection tokens (`;`, `\n`, `\r`, `"`, `$`, `[`, `]`) before emitting `.rsc` commands.
  - EMVCo QRIS payload MUST compute valid ISO/IEC 13239 `CRC16-CCITT` (`6304XXXX`) matching exact `amountIdr`.
- **Decision Table (Payment & Auto-Restore)**:

| Payment Event | Current Invoice Status | Current Subscriber Status | Resulting State & Side Effects |
| :--- | :---: | :---: | :--- |
| QRIS `PAID` (exact amount) | `UNPAID` or `OVERDUE` | `ISOLATED` | Invoice → `PAID` (`paidAt`, `qrisRef`, `mdrFeeIdr`); enqueue & execute `RESTORE` job (`trigger: AUTO_QRIS`); Subscriber → `ACTIVE`; generate polite WA receipt. |
| QRIS `PAID` | `UNPAID` or `OVERDUE` | `ACTIVE` | Invoice → `PAID`; no router command needed; generate polite WA receipt. |
| QRIS `EXPIRED` / `FAILED` | `UNPAID` or `OVERDUE` | Unchanged | QRIS session → `EXPIRED`/`FAILED`; invoice unchanged; allow creating new QRIS session. |
| Cash Recorded (`CASH`) | `UNPAID` or `OVERDUE` | `ISOLATED` | Invoice → `PAID` (`paymentMethod: 'CASH'`, `collectedBy`, `cashSettledAt: null`); enqueue `RESTORE` job; increment Technician Unsettled Cash balance. |
| Any Payment Attempt | **`PAID`** | Any | **Idempotent Reject / Conflict**: Do NOT double-credit invoice; flag `DUPLICATE_PAYMENT_CONFLICT` notice for operator credit handling. |

- **Approval Gate & Rollback Rule (Batch Isolir)**:
  - Calling `isolate-overdue` MUST first run dry-run (`preview-isolate-overdue`) returning affected subscriber count, list, forward `.rsc`, and **auto-generated `rollback-restore.rsc`**.
  - Execution requires explicit human confirmation (`confirmBatchToken`) matching dry-run snapshot hash so stale batches cannot isolate someone who just paid 30 seconds ago!
- **Concurrency & Persistence**: Go daemon (`apps/e-isp/internal/eisp/ledger.go`) uses `sync.RWMutex` + atomic temp-file-then-rename JSON write so power loss on a mini-PC/STB never corrupts the ledger.
- **Edge Cases**: Duplicate invoice generation for same `subscriberId + period` is strictly idempotent (skips already-billed subscriber); partial QRIS transfer mismatch logged as manual review, never auto-restores silently.

---

## WORKFLOW 3 · RADAR Passive Log Ingest → Classification → Privacy-Guarded Export

- **Trigger**: Manual log paste, RouterOS syslog stream, RouterOS v7 REST poll, or report export (`GET /api/radar?report=csv|json|markdown&anonymize=true|false`).
- **Preconditions**: Batch size `1..500` lines; payload `<= 256 KiB`; if Go daemon superuser is configured, valid Bearer session token required.
- **Validation**:
  - `normalizeDomain` strips schemes, ports, paths, trailing dots; max `253` chars.
  - `validateRadarDaemonUrl` blocks SSRF targets (`169.254.169.254`, link-local, IPv6-mapped loopback, `0.0.0.0`).
  - CSV report writer neutralizes spreadsheet formula injection (`=`, `+`, `-`, `@` prefixed safely).
- **Hard Privacy Invariant**: RADAR NEVER parses, stores, or accepts decrypted HTTPS bodies, chat messages, passwords, or URL query strings — strictly `timestamp`, `sourceIp`, `mac`, `domain/SNI`, `category`, and byte counters.
- **Decision Rules (Anonymized Export)**:
  - When `anonymize=true`: replace every `ip`, `mac`, `hostname`, `label`, and `owner` with deterministic export-scoped pseudonyms (`HOST-01`, `MAC-REDACTED`, `GROUP-A`) while keeping exact aggregate byte totals and domain category distributions intact.
- **Error & Recovery**: Malformed lines are skipped and counted (`skippedCount` + `warnings[]`) without failing valid lines in the same batch; if `0` valid lines parsed, return `400` with syntax hint.

---

## WORKFLOW 4 · CALO Public MoE Routing, Fair Quota & Cooldown Circuit Breaker

### Sequence Flow
```
Client (SDK/Playground)
  │  POST /api/calo/v1/chat/completions (Bearer calo-guest-xxxx, model: dukun-kode, stream?: bool)
  ▼
[1. Input & Alias Validator] ──(unknown alias / empty / > max chars)──▶ 400 invalid_request_error
  │
  ▼
[2. Quota Gate: RPM + TPM + Daily] ──(exceeded)──▶ 429 rate_limit_error + Retry-After + trace(429)
  │
  ▼
[3. Lane Health & Cooldown Check]
  ├─ Primary lane healthy & !simulateOutage ──▶ Invoke Primary MoE Lane
  │      └─ On 429/5xx: increment error counter (if >= 3 in 60s -> set 45s cooldown) ──▶ Failover to Fallback Lane
  └─ Primary lane in cooldown OR simulateOutage ──▶ Invoke Fallback MoE Lane directly (failover=true)
  │
  ▼
[4. Zero-Vendor-Leak Sanitizer + Header Builder]
  └─ Emit JSON or SSE stream + X-Calo-Alias, X-Calo-Expert-Lane, X-Calo-Failover, X-RateLimit-*
```

- **Idempotency & Abuse Controls**:
  - Public `reset-key` action is **REMOVED** (zero unauthenticated quota resets).
  - `mint-key` throttled to `3 keys / hour / IP`.
  - Quota check + increment executes atomically before upstream inference dispatch; if both primary and fallback lanes fail (`502`), refund the daily counter so users are not penalized for upstream outages!
- **Zero-Vendor-Leak Guard**: Automated unit test + response sanitizer guarantees external AI provider/model names never appear in JSON payloads, SSE chunks, error messages, or HTTP headers.

---

## WORKFLOW 5 · Owner-Only Admin Team RBAC Provisioning & Anti-Lockout

- **Trigger**: Owner (`mohammedrezzafahlevi@gmail.com`) creates, updates, or deactivates a document in `/admins/{uid}` via `/admin` Tab 03.
- **Preconditions**: `isOwnerEmail()` verified via Firebase Auth (`email_verified == true`).
- **Validation**: Exact 7-field allowlist matching `isValidAdminProfile` in `firestore.rules:44-54`; `uid == adminId`; `role in ['owner', 'admin']`; `active is bool`.
- **Anti-Lockout Decision Rule**: System rejects any attempt to set `active: false` or delete the primary Owner account; deactivating another admin sets `active: false` (preserving historical `authorUid` audit references on notes & project activity instead of hard-deleting).

---

## WORKFLOW 6 · Public Self-Service Inquiry Status Lookup

- **Trigger**: Visitor enters `referenceCode` (`AVT-XXXXXX`) + 6-char lookup token received on submission.
- **Validation & Security**: Constant-time hash comparison against `/inquiry_status/{hash}`; IP rate-limited (`10 req / 10 min`).
- **Output Contract**: Returns ONLY `{ referenceCode, statusLabel, lastUpdatedAt, nextStepHint }` — zero PII, zero internal notes, zero assignee emails. Invalid code or wrong token returns identical `404` response to prevent enumeration.

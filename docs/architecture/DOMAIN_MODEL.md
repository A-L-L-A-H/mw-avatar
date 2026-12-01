# AVATAR — DOMAIN MODEL & BOUNDED CONTEXTS

**Date**: 2026-12-01  
**Design Discipline**: Explicit Bounded Contexts with single-owner business rules. No business invariant is allowed to drift silently across UI components, API routes, and security rules.

---

## 1. Bounded Context Map

```
┌────────────────────────────────────────────────────────────────────────────┐
│  CONTEXT 1: WORKSHOP OPERATIONS (Cloud — Owner: packages/db + Firestore)   │
│  Subdomains: Public Inquiry Intake · Admin Triage · Project Delivery · RBAC│
└───────────────────────────────────────┬────────────────────────────────────┘
                                        │ Weak editorial/topic reference only
      ┌─────────────────────────────────┼───────────────────────────────┐
      ▼                                 ▼                               ▼
┌──────────────────────┐   ┌─────────────────────────┐   ┌───────────────────────┐
│ CONTEXT 2: RADAR     │   │ CONTEXT 3: E-ISP        │   │ CONTEXT 4: CALO MoE   │
│ Network Observability│◀──│ Portable ISP Billing    │   │ Hosted Public AI      │
│ (Local Go + Client   │   │ (Local Go + Client      │   │ Gateway (Cloud Next.js│
│  Sandbox TS Parity)  │   │  Sandbox TS Parity)     │   │  Server-Side Only)    │
└──────────────────────┘   └─────────────────────────┘   └───────────────────────┘
  Shared LAN Contract:       Owns Money, Plans, QRIS,      Zero coupling to LAN
  Read-only Device/Router    Cash Recon & RouterOS         or Firestore Ops PII
  Discovery Feed             Isolir/Restore Execution
```

---

## 2. Context 1 — Workshop Operations (`packages/db` + Firestore)

### 2.1 Aggregates, Entities & Value Objects
- **Aggregate 1: `AdminAccess` (Root: `AdminProfile`)**
  - **Entities**: `AdminProfile` (`/admins/{uid}`)
  - **Value Objects**: `AdminRole` (`'owner' | 'admin'`), `VerifiedEmail`
  - **Invariants**:
    1. `AdminProfile.uid` MUST equal Firestore document ID (`adminId`).
    2. Bootstrapped Owner (`isOwnerEmail()`) CANNOT deactivate or delete themselves (anti-lockout invariant).
    3. Only `owner` can create/update/deactivate `/admins/{uid}`; deactivating sets `active = false` rather than deleting historical attribution.
- **Aggregate 2: `ClientInquiry` (Root: `Inquiry`)**
  - **Entities**: `Inquiry` (`/inquiries/{inquiryId}`), `InquiryNote` (`/inquiries/{inquiryId}/notes/{noteId}`), `InquiryPublicStatus` (`/inquiry_status/{lookupHash}` — *proposed `PROP-01`*)
  - **Value Objects**: `ReferenceCode` (`AVT-XXXXXX`), `InquiryCategory`, `InquiryStatus`, `PriorityLevel`, `Locale` (`'en' | 'id'`), `LookupTokenHash`
  - **Invariants**:
    1. Public intake MUST initialize `status = 'new'`, `priority = 'medium'`, `assignedTo = ''`, `createdAt == updatedAt == serverTimestamp()`.
    2. `referenceCode` and `createdAt` are immutable after creation.
    3. `InquiryNote` MUST reference an existing parent `Inquiry` and set `authorUid == request.auth.uid`.
    4. `InquiryPublicStatus` MUST NEVER contain PII (`name`, `email`, `message`, `budgetRange`, `notes`).
- **Aggregate 3: `WorkshopProject` (Root: `Project`)**
  - **Entities**: `Project` (`/projects/{projectId}`), `ProjectTask` (`/projects/{projectId}/tasks/{taskId}`), `ProjectActivity` (`/projects/{projectId}/activity/{entryId}`)
  - **Value Objects**: `ProjectCode` (`PRJ-XXXX`), `Discipline` (`connect | host | build | run | radar | e-isp | calo | mixed`), `ProjectStatus`, `TaskKind` (`task | milestone`), `TaskStatus`
  - **Invariants**:
    1. At most **one** `Project` may be created per `sourceInquiryId` (idempotent conversion invariant — `PROP-04a`).
    2. `ProjectActivity` is strictly **append-only** (`update` forbidden at rule layer).
    3. `Project.code`, `Project.ownerUid`, and `Project.createdAt` are immutable.

### 2.2 Domain Services & Lifecycle Transitions
- **`InquiryConversionService`** *(Atomic `writeBatch`)*: Verifies no project exists for `sourceInquiryId`, rejects `rejected`/`archived` inquiries, and atomically creates `Project`, transitions `Inquiry.status → 'accepted'`, syncs `InquiryPublicStatus`, appends `InquiryNote(kind='status_change')`, and appends `ProjectActivity`.
- **Inquiry Lifecycle**: `new → reviewing → qualified → in_discussion → proposal_sent → accepted | rejected → archived`.
- **Project Lifecycle**: `planning → active ↔ on_hold → completed → archived`.

### 2.3 Domain Events
- `InquirySubmitted` → triggers async Owner Alert Webhook (`PROP-01`) + zero-PII status shadow creation.
- `InquiryStatusChanged` → updates `InquiryPublicStatus` in same batch.
- `InquiryConvertedToProject` → emits paired audit entries on Inquiry and Project.
- `AdminAccessRevoked` → immediately invalidates Firestore rule `isAdmin()` on next request.

---

## 3. Context 2 — Network Observability (`RADAR`)

### 3.1 Aggregates, Entities & Value Objects
- **Aggregate Root: `RadarNodeState`** *(Local single-tenant daemon state persisted atomically in `radar-state.json`, or browser-ephemeral in public sandbox mode)*
  - **Entities**: `Device`, `Observation` (rolling ring buffer, max `2000`), `RouterProfile`, `SuperuserRecord`
  - **Value Objects**: `NormalizedDomain` (max 253 chars, stripped scheme/port/path), `TrafficCategory`, `ClassificationResult`, `SetupState`, `EnvMonitorConfig`, `AnonymizedPseudonym` (`HOST-01`, `MAC-REDACTED`)
- **Domain Services**:
  - `MikroTikLogParser` (`apps/radar/internal/mikrotik/parser.go` + TS parity `radar-engine.ts`)
  - `DomainClassifier` (`apps/radar/internal/classifier/classifier.go`)
  - `AnalyticsAggregator` & `PrivacyReportExporter` (`engine/analytics.go`, `engine/report.go`)
  - `RouterConnectivityProber` (RouterOS v7 REST + syslog probe)
- **Hard Invariants**:
  1. **Ethical Privacy Wall**: RADAR NEVER accepts, stores, or parses decrypted HTTPS payloads, URL query parameters, chat bodies, or credentials.
  2. **No Plaintext Router Passwords on Disk**: `RouterProfile` stores `passwordEnvVar` (environment variable reference name), never raw router passwords.
  3. **CSV Safety**: Every exported CSV cell starting with `=`, `+`, `-`, `@` is neutralized against formula injection.
  4. **Anonymized Export Integrity (`PROP-06`)**: `anonymize=true` strips 100% of raw IPs, MACs, hostnames, and owner labels while keeping exact byte and query sums identical.
  5. **One-Time Setup Lock**: `CompleteSetup` succeeds once; subsequent calls return `ErrSetupAlreadyCompleted`.
- **Domain Events**: `SetupCompleted`, `RouterHealthChecked`, `LogBatchIngested`, `DeviceMapped`, `RetentionSweepCompleted`.

---

## 4. Context 3 — Portable ISP Billing (`E-ISP`)

### 4.1 Aggregates, Entities & Value Objects
- **Aggregate Root: `PortableIspLedger`** *(Single-operator LAN ledger protected by `sync.RWMutex` + atomic JSON write in `eisp-ledger.json`, or browser-isolated in public sandbox mode)*
  - **Entities**: `RouterNode`, `BillingPlan`, `Subscriber`, `Invoice`, `QrisSession`, `ExecutionJob`, `BatchExecutionBundle` *(proposed `PROP-05`)*
  - **Value Objects**: `MoneyIDR` (non-negative integer `int64` Rupiah — zero floating point!), `BillingPeriod` (`YYYY-MM`), `EmvcoQrisPayload` (valid ISO/IEC 13239 `CRC16-CCITT`), `SanitizedRouterOsScript`, `PaymentMethod` (`QRIS | CASH | TRANSFER`), `BatchSnapshotHash`
- **Domain Services**:
  - `RadarDiscoverySyncService` (`apps/e-isp/internal/radarclient`)
  - `MonthlyInvoiceGenerator` (idempotent per `(subscriberId, period)`)
  - `PaymentSettlementService` (EMVCo QRIS + Technician Cash "Setor Tunai" + MDR fee calculator)
  - `SafeIsolirOrchestrator` (2-phase dry-run + rollback `.rsc` generator + stale-snapshot guard)
- **Hard Invariants**:
  1. **Money Precision**: All monetary values (`priceIdr`, `amountIdr`, `mdrFeeIdr`, `netAmountIdr`) are integer `int64` Rupiah — never `float64`.
  2. **Single-Payment Terminal Lock**: An `Invoice` can transition `UNPAID | OVERDUE → PAID` at most once. A second payment attempt raises `DUPLICATE_PAYMENT_CONFLICT` without overwriting ledger history.
  3. **Accounting Balance Identity**: `grossCollectedIdr - totalMdrFeeIdr == netCollectedIdr` AND `technicianUnsettledCashIdr + cashierSettledCashIdr == totalCashCollectedIdr`.
  4. **RouterOS Injection Immunity**: `buildRouterOsCommand` rejects/strips `;`, `\n`, `\r`, `"`, `$`, `[`, `]` from subscriber usernames/profiles before script emission.
  5. **Safe Batch Isolir Gate (`PROP-05`)**: `isolate-overdue` MUST match a fresh `batchSnapshotHash` from `preview-isolate-overdue` and emit a paired `rollback-restore.rsc`; if any targeted subscriber paid since preview, the batch aborts cleanly.
- **Lifecycle State Machines**:
  - `Invoice`: `UNPAID → OVERDUE → PAID` (or `UNPAID → PAID`).
  - `QrisSession`: `PENDING → PAID | FAILED | EXPIRED`.
  - `Subscriber`: `ACTIVE ↔ ISOLATED`.
  - `ExecutionJob`: `QUEUED → EXECUTED | FAILED`.
- **Domain Events**: `RadarSynced`, `InvoicesGenerated`, `QrisSessionCreated`, `InvoicePaidViaQris`, `CashCollectedByTechnician`, `TechnicianCashSettled`, `DuplicatePaymentConflictDetected`, `IsolirDryRunPrepared`, `RouterJobExecuted`.

---

## 5. Context 4 — Public MoE AI Gateway (`CALO`)

### 5.1 Aggregates, Entities & Value Objects
- **Aggregate 1: `GuestKeyQuota`** *(Keyed by salted `keyHash` of `calo-guest-*`)*
  - **Value Objects**: `GuestKeyHash`, `SlidingRpmWindow`, `SlidingTpmWindow`, `UtcDailyCounter`, `QuotaDecision`
- **Aggregate 2: `MoELaneCircuit`** *(Keyed by internal `laneId`, e.g., `moe-express-01`, `moe-reasoning-02`)*
  - **Value Objects**: `CaloAliasId` (`calo-kilat`, `dukun-kode`, `calo-nalar`, `pujangga-kilat`, `pawang-data`, `calo-hemat`), `CircuitState` (`CLOSED | OPEN_COOLDOWN | HALF_OPEN`), `LatencyMs`
- **Entity: `CaloRoutingTrace`** *(Rolling metadata-only operational log — zero prompt body persisted in production)*
- **Hard Invariants**:
  1. **Hosted Public MoE Policy**: CALO operates strictly as a hosted cloud gateway (`apps/web/app/api/calo/*`); no local binary is distributed.
  2. **Zero External AI Vendor Disclosure**: No response payload, SSE chunk, HTTP header, routing trace, or error message may ever emit external AI provider/model identifiers.
  3. **No Public Quota Bypass**: Public `reset-key` does not exist; `mint-key` is IP-throttled (`3/hr/IP`).
  4. **Fair Outage Refund**: If both primary and fallback MoE lanes fail (`502`), the caller's daily quota deduction is refunded atomically.
- **Domain Events**: `GuestKeyMinted`, `CompletionRouted`, `QuotaExceeded`, `MoELaneCooldownOpened`, `MoELaneRecovered`.

---

## 6. Ownership Boundaries Matrix (Anti-Drift Rule)

| Business Rule | Single Authoritative Owner | Enforced Where |
| :--- | :--- | :--- |
| Inquiry field lengths, enum sets & public create constraints | `firebase-blueprint.json` + `packages/db/src/domain/operations.ts` | `firestore.rules` (hard gate) + `/api/inquiries` (pre-flight) |
| Inquiry → Project 1:1 conversion & audit notes | `packages/db` (`InquiryConversionService`) | Firestore `writeBatch` + `firestore.rules` |
| Admin RBAC (`owner` vs `admin` + anti-lockout) | `firestore.rules` + `packages/db` | Firestore server-side rule evaluation |
| RADAR domain normalization, privacy wall & CSV escaping | `apps/radar/internal/*` (canonical Go) + `radar-engine.ts` (tested TS parity) | Go tests + `node:test` parity tests |
| E-ISP IDR math, QRIS CRC16, cash recon & RouterOS escaping | `apps/e-isp/internal/eisp/ledger.go` (canonical Go) + `eisp-engine.ts` (TS parity) | Go tests + `node:test` parity tests |
| CALO MoE alias routing, quota math, cooldown & zero-vendor sanitizer | `apps/web/lib/calo-engine.ts` + `calo-server.ts` | Server route handlers + regression sanitizer tests |

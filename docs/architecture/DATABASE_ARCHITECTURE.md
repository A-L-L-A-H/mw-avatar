# AVATAR — DATABASE ARCHITECTURE & STORAGE ENGINEERING

**Date**: 2026-12-01  
**Persistence Topology**: **Dual-Tier Fit-for-Purpose Storage** — Managed Cloud Firestore Enterprise for AVATAR Workshop Operations & Public Gateway Coordination, paired with Zero-Dependency Atomic Local JSON Files for Offline-First LAN Edge Daemons (`RADAR`, `E-ISP`).

---

## 1. Storage Engine Audit & Justification

| Store | Engine | Database / File Path | Owned Contexts | Multi-Tenancy Model |
| :--- | :--- | :--- | :--- | :--- |
| **Cloud Operations Store** | Cloud Firestore Enterprise Edition | `ai-studio-mwavatar-9c19adb0-5292-42f8-a848-57ea972a4f5b` | Workshop Operations (`admins`, `inquiries`, `projects`, `inquiry_status`) | Single-organization workshop (`owner` + `admin` RBAC; public write-only intake & zero-PII status projection) |
| **CALO Gateway State** *(Target `PROP-03b`)* | Firestore Collection (`/calo_quotas`, `/calo_lane_health`) OR Serverless KV (Upstash/Vercel KV if provisioned later) | `/calo_quotas/{keyHash}` (default zero-new-infra option) | Public MoE Gateway (`CALO`) | Per-guest-key hash isolation (`calo-guest-*`), zero user accounts |
| **RADAR Edge Store** | Atomic Local JSON File (`0600`) | `<dataDir>/radar-state.json` (+ `.tmp` / `.bak`) | Network Observability (`RADAR`) | Physical single-tenant LAN deployment (1 operator = 1 local file) |
| **E-ISP Edge Store** | Atomic Local JSON File (`0600`) | `<dataDir>/eisp-ledger.json` (+ `.tmp` / `.bak`) | Portable ISP Billing (`E-ISP`) | Physical single-tenant ISP deployment (1 ISP = 1 local file) |
| **Public Web Sandbox Store** *(Target `PROP-02`)* | Browser `sessionStorage` / React Memory | Client browser tab only | Public Demo Sandboxes (`RADAR`, `E-ISP`) | Strict per-tab browser isolation (zero server persistence) |

---

## 2. Cloud Firestore Collection Architecture

### 2.1 Active Collections (Verified in `firebase-blueprint.json` & `firestore.rules`)
1. **`/admins/{adminId}`** — Owner-managed RBAC allowlist (`adminId == uid`).
2. **`/inquiries/{inquiryId}`** — Publicly write-once (`status == 'new'`), strictly admin-only read/update/delete.
3. **`/inquiries/{inquiryId}/notes/{noteId}`** — Private internal admin notes & follow-ups (split subcollection for PII/internal isolation).
4. **`/projects/{projectId}`** — Internal AVATAR delivery projects.
5. **`/projects/{projectId}/tasks/{taskId}`** — Actionable tasks & milestones scoped under parent project.
6. **`/projects/{projectId}/activity/{entryId}`** — Strictly append-only (`allow update: if false`) audit timeline.

### 2.2 Planned Additive Collections (Prompt 04 `PROP-01`, `PROP-03b`, `PROP-04a`)
7. **`/inquiry_status/{lookupHash}`** *(Zero-PII Public Shadow — `PROP-01`)*:
   - **Document ID**: `SHA-256(referenceCode + ":" + lookupToken)` (hex, 64 chars) — prevents enumeration even with `allow get: if true`.
   - **Fields**: `referenceCode`, `statusLabel`, `updatedAt`, `inquiryId` (internal ref or omitted from public read).
   - **Rules**: `allow get: if isValidLookupHash(lookupHash); allow list: if false;` — zero public collection scans, zero PII.
8. **`/inquiry_conversion_locks/{inquiryId}`** *(Idempotency Lock — `PROP-04a`)*:
   - **Purpose**: Guarantees 1:1 `Inquiry → Project` conversion inside Firestore client-SDK transactions/batches even under simultaneous admin double-clicks (because Firestore lacks SQL `UNIQUE` constraints on non-ID fields like `sourceInquiryId`).
   - **Fields**: `inquiryId`, `projectId`, `projectCode`, `convertedByUid`, `createdAt`.
   - **Rule**: `allow create: if isAdmin() && !exists(...); allow update: if false;` — makes duplicate conversion mathematically impossible at the database layer!
9. **`/calo_quotas/{keyHash}`** *(Optional Persistence when serverless KV is absent — `PROP-03b`)*:
   - Stores hashed guest key counters (`rpmWindow[]`, `tpmWindow[]`, `dailyCount`, `dayUtc`) — zero prompt text, zero PII. Note: On Starter Tier without Admin SDK IAM, rate limiting runs via lightweight in-memory + signed stateless token window OR external KV (`CALO_KV_URL`) when scaled across instances (see `ADR-002`).

### 2.3 Normalization vs. Denormalization Strategy
- **Normalized by Subcollection**: `InquiryNote` under `Inquiry`, `ProjectTask` and `ProjectActivity` under `Project` — keeps parent documents small (`< 10 KiB`, well under Firestore's `1 MiB` hard limit) and enforces Master Gate parent checks (`exists(/projects/$(projectId))`).
- **Intentional Denormalization**:
  - `Project.sourceInquiryId` + `Project.clientName`: Allows rendering the project list in 1 query without joining `/inquiries`.
  - `InquiryPublicStatus` shadow document: Decouples public status checks completely from the PII-bearing `/inquiries` collection (Pillar 6 PII Isolation).
  - `Observation.deviceLabel` (RADAR) & `Invoice.subscriber` / `Invoice.routerName` (E-ISP): Preserves historical snapshot readability even if a router or device is later renamed.

---

## 3. Index & Query Strategy

### 3.1 Current Single-Field Queries (Auto-Indexed by Firestore)
| Collection | Query Pattern | Current Code Location | Index Needed |
| :--- | :--- | :--- | :--- |
| `/inquiries` | `orderBy('createdAt', 'desc')` (client-side status/category filtering via `filterInquiries`) | `packages/db/src/adapters/firebase/index.ts:135` | Single-field auto-index (`createdAt DESC`) |
| `/inquiries/{id}/notes` | `orderBy('createdAt', 'desc')` | `firebase/index.ts:204` | Single-field auto-index |
| `/projects` | `orderBy('updatedAt', 'desc')` | `project-repository.ts:56` | Single-field auto-index |
| `/projects/{id}/tasks` | `orderBy('createdAt', 'asc')` | `project-repository.ts:134` | Single-field auto-index |
| `/projects/{id}/activity` | `orderBy('createdAt', 'desc')` | `project-repository.ts:260` | Single-field auto-index |

### 3.2 Planned Composite Indexes & Pagination Guardrails
As `/inquiries` and `/projects` grow past `200+` documents, unbounded `getDocs()` scans waste Firestore read units. Introduce bounded pagination (`limit(50)` + `startAfter(cursor)`) and define `firestore.indexes.json` for:
1. **`inquiries`**: `(status ASC, createdAt DESC)` — fast filtered triage tabs (`new`, `reviewing`, `qualified`).
2. **`inquiries`**: `(category ASC, createdAt DESC)` — filter by `project_proposal` vs `contact`.
3. **`projects`**: `(discipline ASC, updatedAt DESC)` — filter by `radar`, `e-isp`, `calo`, `build`, etc.
4. **`projects`**: `(sourceInquiryId ASC)` — single-field index (auto-indexed) for fast lookup of existing converted projects.

---

## 4. Transactions & Data Integrity Rules

1. **Inquiry → Project Atomic Conversion (`PROP-04a`)**:
   - Executes inside a single Firestore **`writeBatch`** (4 writes, all-or-nothing):
     1. `create` `/inquiry_conversion_locks/{inquiryId}` (fails atomically if lock already exists!)
     2. `create` `/projects/{projectId}` (with `discipline` allowlist including `'e-isp'` and `'calo'`)
     3. `update` `/inquiries/{inquiryId}` (`status: 'accepted'`, `updatedAt: serverTimestamp()`)
     4. `create` `/inquiries/{inquiryId}/notes/{noteId}` + `create` `/projects/{projectId}/activity/{entryId}` (plus `update` `/inquiry_status/{lookupHash}` if present).
2. **Inquiry Cascade Delete**:
   - Already uses `writeBatch` (`firebase/index.ts:185-190`) to delete `/notes` + parent `/inquiries/{id}` atomically (extend to also delete `/inquiry_status/{lookupHash}` and chunk batches at `<= 450` ops to respect Firestore's `500` ops/batch limit).
3. **Edge Daemon Atomicity (`RADAR` & `E-ISP`)**:
   - All writes hold `sync.RWMutex`, serialize JSON, write to `<file>.tmp` (`0600`), `fsync` (recommended hardening), copy previous file to `<file>.bak`, and atomically `os.Rename(tmp, file)`.
4. **Validation Synchronicity Rule**:
   - Every `minLength`, `maxLength`, and `enum` constraint in `firebase-blueprint.json` MUST match `firestore.rules` AND `packages/db/src/domain/operations.ts` verbatim.

---

## 5. Data Retention, Archival & Deletion Policy

| Data Domain | Active Retention | Archival / Pruning Policy | Deletion / Privacy Rule |
| :--- | :--- | :--- | :--- |
| **`/inquiries` & `/notes`** | Active until `accepted`/`rejected`/`archived` | Archived inquiries kept up to `24 months` for workshop reference | Client deletion request purges `/inquiries/{id}`, `/notes/*`, and `/inquiry_status/{hash}` atomically; retains non-PII aggregate metrics only. |
| **`/projects`, `/tasks`, `/activity`** | Indefinite for active/completed engagements | Status moved to `'archived'` after delivery | Never hard-delete completed project audit trails; anonymize client contact names if requested. |
| **`/admins/{uid}`** | While employed/authorized | Soft-deactivate (`active: false`) on offboarding | Avoid hard-delete so historical `authorUid` audit references remain traceable. |
| **`RADAR` Observations** | Rolling cap `2,000` observations (`memory.go:19`) + configurable `7/14/30d` TTL | Local automated prune sweep on daemon boot & daily ticker | Operator can purge 100% of observations anytime; zero cloud copies ever exist. |
| **`E-ISP` Financial Ledger** | Current + historical monthly periods in local JSON | Annual snapshot archive (`eisp-ledger-YYYY.json.gz`) on operator host | Financial invoices & cash settlement timestamps are immutable once `PAID` (adjustments recorded as corrective credits). |
| **`CALO` Routing Traces** | In-memory rolling `25` entries (`calo-server.ts:87`) | Ephemeral; zero prompt bodies persisted to disk/DB | Never store user prompt text or completions in persistent databases. |

---

## 6. Backup & Restore Strategy

| Tier | Backup Mechanism | Frequency | Storage & Security | Restore Procedure & Target |
| :--- | :--- | :--- | :--- | :--- |
| **Cloud Firestore** | Managed Firestore scheduled exports (GCP Cloud Storage bucket) `[UNVERIFIABLE IN REPO — configure in GCP Console]` + manual JSON export from `/admin` (future utility) | Daily automated export (recommended for Blaze production) | Encrypted GCS bucket with 30-day lifecycle retention | `gcloud firestore import gs://<bucket>/<timestamp>` into staging DB first, verify doc counts, then restore. |
| **RADAR Edge Daemon** | Automatic pre-write `.bak` file (`radar-state.json.bak`) + operator tarball backup | Every write (`.bak`) + daily cron on operator host | Local `0600` file permissions; excludes router passwords (stored in env vars) | Stop `radar` process → `cp radar-state.json.bak radar-state.json` → restart (`RTO < 2 min`). |
| **E-ISP Edge Daemon** | Automatic pre-write `.bak` file (`eisp-ledger.json.bak`) + daily offline USB/NAS copy | Every write (`.bak`) + nightly operator copy | Local `0600` file permissions | Stop `eisp` process → restore `eisp-ledger.json.bak` → verify `collectedIdr` balance check → restart (`RTO < 2 min`). |

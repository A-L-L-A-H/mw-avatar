# AVATAR — Frontend-to-Backend Mapping

**Last Verified**: 2026-12-01  
**Goal**: Complete traceability from every interactive UI control to its exact HTTP route or `@avatar/db` repository contract.

---

## 1. Public Portal & Inquiry Intake

| UI Component & Control | Route / Repository Method | Method / Direction | Headers & Request Contract | UI State Sync |
| --- | --- | --- | --- | --- |
| `ContactForm` -> Submit (`Lempar ke meja kami`) | `/api/inquiries` | `POST` | `Idempotency-Key` + JSON inquiry draft | Validates, rotates idempotency key, stores `submittedRef` + one-time `submittedToken` |
| `ContactForm` -> Persist validated brief | `provider.inquiries.createPublicInquiry(validated, lookupHash)` | Firestore write | Writes `/inquiries/{id}` + `/inquiry_status/{lookupHash}` | Confirms persistence; falls back to mailto/copy notice on error |
| `ContactForm` -> Async owner alert | `/api/inquiries/notify` | `POST` | `{ referenceCode, category, topic, organization, locale }` (zero PII) | Fire-and-forget; never blocks user confirmation |
| `ContactForm` -> `Cek Status Inquiry` | `computeInquiryLookupHash()` + `provider.inquiries.getPublicStatusByHash(hash)` | Firestore `get` | Normalized `REF:TOKEN` -> SHA-256 hex | Displays `referenceCode`, localized `statusLabel`, `updatedAt` (zero PII) |

---

## 2. AVATAR CALO Public MoE AI Gateway

| UI Component & Control | Route / Repository Method | Method / Direction | Headers & Request Contract | UI State Sync |
| --- | --- | --- | --- | --- |
| `CaloPlayground` -> Initial load & post-stream sync | `/api/calo?key=...` | `GET` | Optional saved `calo-guest-*` key | Hydrates `mode`, `guestKey`, `quota` (RPM/TPM/Daily), redacted `traces` |
| `CaloPlayground` -> `Putar Kunci Tamu Baru` | `/api/calo` | `POST` | `{ action: 'mint-key' }` | Updates `guestKey` + `quota`; handles `429` (3 keys/hr/IP cap) with countdown |
| `CaloPlayground` -> Send (SSE enabled, default) | `/api/calo/v1/chat/completions` | `POST` (SSE) | `Authorization: Bearer <guestKey>`, `{ model, messages, stream: true, simulate_outage }` | Streams chunks progressively; reads `X-Calo-Mode`, `X-Calo-Expert-Lane`, `X-Calo-Failover`; supports `AbortController` Stop; refreshes `/api/calo` on finish |
| `CaloPlayground` -> Send (non-streaming mode) | `/api/calo` | `POST` | `{ action: 'chat', guestKey, alias, prompt, simulateOutage, locale }` | Updates `reply`, `quota`, and `traces` atomically |
| `CaloPlayground` -> Models link | `/api/calo/v1/models` | `GET` | Public OpenAI-compatible catalog | Lists 5 MoE specialist aliases |

---

## 3. AVATAR RADAR Live Workbench

| UI Component & Control | Route / Repository Method | Method / Direction | Headers & Request Contract | UI State Sync |
| --- | --- | --- | --- | --- |
| `RadarWorkbench` -> Load / Refresh | `/api/radar` | `GET` | `X-Avatar-Sandbox-Session` | Hydrates KPIs, devices, categories, traffic buckets, signal feed |
| `RadarWorkbench` -> Ingest Log / Map Device / Classify / Reset | `/api/radar` | `POST` | `X-Avatar-Sandbox-Session` + `{ action: 'ingest' \| 'map-device' \| 'classify' \| 'reset', ... }` | Updates `overview` or `classifyResult` in real time |
| `RadarWorkbench` -> Report Tab (`MARKDOWN`/`CSV`/`JSON` + `Anonimkan Identitas`) | `/api/radar?report={fmt}&anonymize=true` | `GET` | `X-Avatar-Sandbox-Session` | Updates report preview and downloads `radar-usage-report[-anonymized].{md\|csv\|json}` |

---

## 4. AVATAR E-ISP Live Portable Workbench

| UI Component & Control | Route / Repository Method | Method / Direction | Headers & Request Contract | UI State Sync |
| --- | --- | --- | --- | --- |
| `EispWorkbench` -> Load / Export `.rsc` | `/api/eisp` / `/api/eisp?export=script` | `GET` | `X-Avatar-Sandbox-Session` | Hydrates full E-ISP snapshot or downloads `.rsc` pack |
| `EispWorkbench` -> Switch Preset / Sync RADAR / Issue Bills | `/api/eisp` | `POST` | `{ action: 'preset' \| 'sync' \| 'generate-invoices', ... }` | Replaces `snapshot`, clears stale QRIS/cash/dry-run panels on preset switch |
| `EispWorkbench` -> `Bayar QRIS` & Simulate Resolve | `/api/eisp` | `POST` | `{ action: 'qris-create' \| 'qris-resolve', ... }` | Displays EMVCo QRIS matrix, MDR/Net KPI, and `AUTO_QRIS` restore job |
| `EispWorkbench` -> `Bayar Tunai` -> `Konfirmasi Tunai` | `/api/eisp` | `POST` | `{ action: 'record-cash-payment', invoiceId, collectedBy }` | Marks invoice `PAID` (`CASH`), triggers `AUTO_CASH` restore if isolated, handles `409 DUPLICATE_PAYMENT_CONFLICT` |
| `EispWorkbench` -> `Setor Kas Teknisi` | `/api/eisp` | `POST` | `{ action: 'settle-technician-cash', technicianName }` | Reconciles unsettled technician cash into main ledger (`cashUnsettledIdr -> 0`) |
| `EispWorkbench` -> `Pratinjau Isolir Menunggak (Dry-Run)` | `/api/eisp` | `POST` | `{ action: 'preview-isolate-overdue' }` | Renders `batchSnapshotToken`, target list, copyable Forward & Rollback `.rsc` |
| `EispWorkbench` -> `Konfirmasi & Antrekan / Eksekusi Langsung` | `/api/eisp` | `POST` | `{ action: 'isolate-overdue', executeNow, confirmBatchToken }` | Queues/executes batch jobs; on `409 STALE_BATCH_SNAPSHOT` shows refresh banner |

---

## 5. Admin Operations Console

| UI Component & Control | Repository Method (`@avatar/db`) | Role Required | Persistence Collection |
| --- | --- | --- | --- |
| `AdminDashboard` Auth Gate | `subscribeAdminAuth` + `verifyAdminRole` | Authenticated Admin/Owner | Firebase Auth + `/admins/{uid}` |
| `InquiriesPanel` -> Triage, Notes, Archive | `listInquiries`, `updateInquiry`, `archiveInquiry`, `addInquiryNote`, `toggleInquiryNoteComplete`, `deleteInquiryNote` | `admin` \| `owner` | `/inquiries/{id}`, `/inquiries/{id}/notes/{noteId}` |
| `InquiriesPanel` -> Convert to Project | `convertToProjectAtomically(inquiry, actor)` | `admin` \| `owner` | Atomic batch: `/inquiry_conversions/{inquiryId}` + `/projects/{projectId}` + `/inquiries/{id}` |
| `ProjectsPanel` -> Projects, Tasks, Activity | `listProjects`, `createProject`, `updateProject`, `*ProjectTask`, `*ProjectActivity` | `admin` \| `owner` | `/projects/{id}`, `/tasks/{taskId}`, `/activity/{entryId}` |
| `TeamPanel` -> `03. Tim & Akses RBAC` | `listAdmins`, `upsertAdmin`, `setAdminActive` | **`owner` only** | `/admins/{uid}` (with bootstrapped-owner anti-lockout guard) |

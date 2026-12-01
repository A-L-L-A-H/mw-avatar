# AVATAR — End-to-End Workflows Verification

**Last Verified**: 2026-12-01  
**Verification Method**: Real browser Playwright CLI (`1440×900` desktop & `390×844` mobile) against `http://localhost:3000`, plus `node:test` (`test:db`, `test:web`, `test:ui`) and live HTTP route probes.

---

## Workflow 1 — AVATAR CALO Public MoE Live SSE Streaming & Fair Quota Metering

1. **Entry**: User opens `/id/products/calo` (`CaloPlayground`).
2. **Initial Hydration**: Client fetches `GET /api/calo`, receives a server-minted `calo-guest-*` key, mode (`moe-preview` or `moe-live`), and quota (`6 / 6` RPM, `12,000 / 12,000` TPM, `30 / 30` daily).
3. **Interactive Execution**:
   - `Streaming SSE Real-Time (/v1/chat/completions)` checkbox is active by default.
   - User clicks `Kirim lewat calo-kilat` (`POST /api/calo/v1/chat/completions` with `Authorization: Bearer <guestKey>`, `stream: true`).
   - Browser reads SSE stream chunks progressively (`data: {...}` until `data: [DONE]`), displays live streamed output with `X-Calo-Expert-Lane` (`moe-express-01`) and `X-Calo-Failover` headers, and offers an inline `Hentikan` (`AbortController`) control while streaming.
4. **Post-Stream Server Reconciliation**: Client re-fetches `/api/calo?key=...`; KPI strip updates to `5 / 6` RPM, `TPM 11,870 / 12,000 · 60s`, `29 / 30` daily, and routing trace table appends `calo-tr-0001` with redacted prompt metadata (`[redacted · N chars]`).
5. **Observed Result**: **PASS** (`449` chars streamed, zero third-party vendor identifiers, zero console errors, mobile trace table scrolls cleanly inside `390px` viewport).

---

## Workflow 2 — AVATAR RADAR Privacy-Safe Anonymized Report Export

1. **Entry**: User opens `/id/products/radar` (`RadarWorkbench`).
2. **Initial Hydration**: Client attaches per-tab `X-Avatar-Sandbox-Session` header and fetches `GET /api/radar`.
3. **Interactive Execution**:
   - User switches to the Report tab (`Laporan` / `Report`), selects `CSV`, and activates `Anonimkan Identitas` (`aria-pressed="true"`).
   - Client requests `GET /api/radar?report=csv&anonymize=true`.
   - Report preview updates with `HOST-01`, RFC5737 synthetic IPs (`192.0.2.x`), and `MAC-REDACTED`.
   - Clicking `Unduh` downloads `radar-usage-report-anonymized.csv`.
4. **Observed Result**: **PASS** (`HOST-01` and `MAC-REDACTED` verified in DOM preview, zero `192.168.*` IPv4 leakage, zero console errors).

---

## Workflow 3 — AVATAR E-ISP Cash Payment, Technician Settlement, MDR Net Revenue & 2-Phase Safe Isolir Dry-Run

1. **Entry**: User opens `/id/products/e-isp` (`EispWorkbench`).
2. **Net Revenue & MDR Verification**: KPI cell `KAS MASUK (LUNAS)` displays gross collected IDR alongside `Net Rp ... · MDR Rp ...`.
3. **Cash Collection (`AUTO_CASH`) & Technician Cash Settlement**:
   - User clicks `Bayar Tunai` on an unpaid/overdue invoice -> inline cash bar (`[data-testid="eisp-cash-bar"]`) opens with collector name (`Teknisi Budi`).
   - Submitting calls `POST /api/eisp` `{ action: 'record-cash-payment', invoiceId, collectedBy }`.
   - Invoice transitions to `LUNAS` (`CASH (Teknisi Budi)`), isolated subscriber is automatically restored via `AUTO_CASH` RouterOS job, and `Setor Kas Teknisi` banner appears with unsettled cash total.
   - Clicking `Setor Kas Teknisi` calls `POST /api/eisp` `{ action: 'settle-technician-cash', technicianName }` -> unsettled technician cash resets to `Rp 0`.
4. **2-Phase Safe Isolir Dry-Run & Rollback**:
   - User opens Tab `04 Eksekusi Kapan Saja` and clicks `Pratinjau Isolir Menunggak (Dry-Run)`.
   - `POST /api/eisp` `{ action: 'preview-isolate-overdue' }` returns `batchSnapshotToken` (observed: `batch_1_b2b5a42b`), affected subscriber list (`Kos Putri Melati`, `Rp 450.000`), forward RouterOS v7 `.rsc`, and inverse `rollback-restore.rsc`.
   - User toggles between `Skrip Isolir (Forward)` and `Skrip Rollback (Buka Kembali)` with one-click copy, then confirms execution via `confirmBatchToken` (or receives `409 STALE_BATCH_SNAPSHOT` with one-click `Muat Ulang Pratinjau` if billing state changed mid-review).
5. **Observed Result**: **PASS** (verified live in Playwright desktop `1440×900` and mobile `390×844` with zero errors).

---

## Workflow 4 — Public Inquiry Submission, Idempotency & Zero-PII Self-Service Status Tracking

1. **Entry**: User opens `/id/contact` (`ContactForm`).
2. **Idempotent Submission**:
   - Draft generates a client `Idempotency-Key` header sent to `POST /api/inquiries`.
   - Server validates input, returns `validated`, `lookupToken` (one-time 32-char hex), and `lookupHash` (SHA-256).
   - Client writes the inquiry and `/inquiry_status/{lookupHash}` shadow via `provider.inquiries.createPublicInquiry(validated, lookupHash)`, dispatches best-effort zero-PII notification to `POST /api/inquiries/notify`, displays `REF` + one-time `lookupToken` with `Salin Kode + Token`, and rotates the draft `Idempotency-Key`.
3. **Self-Service Tracker (`Cek Status Inquiry`)**:
   - Empty submission immediately displays inline validation alert (`role="alert"`).
   - Valid `referenceCode` + `lookupToken` computes SHA-256 hash in browser (`computeInquiryLookupHash`) and reads `/inquiry_status/{lookupHash}` (`getPublicStatusByHash`), showing only `referenceCode`, localized `statusLabel`, and `updatedAt` with zero PII.
4. **Observed Result**: **PASS** (UI validation and layout verified in Playwright desktop/mobile; hash + zero-PII repository contract verified in `npm run test:db` 9/9).

---

## Workflow 5 — Admin Operations Console (Auth Gate, Atomic Project Conversion & Owner Team/RBAC)

1. **Entry**: Operator opens `/id/admin` or `/en/admin`.
2. **Authentication & RBAC Gate**: Unauthenticated visits display the branded `Masuk ke Admin.` Google Auth gate with explicit `RBAC: OWNER / ADMIN ONLY · NO PUBLIC READ ACCESS` disclosure and zero leaked data.
3. **Authorized Operations**:
   - `01. Inquiry Masuk`: Triage, private notes, and 1:1 atomic conversion via `provider.inquiries.convertToProjectAtomically` (backed by `/inquiry_conversions/{inquiryId}`).
   - `02. Manajemen Proyek`: Project/task/milestone delivery across all 8 disciplines (`connect`, `host`, `build`, `run`, `radar`, `e-isp`, `calo`, `mixed`).
   - `03. Tim & Akses RBAC` (Owner only): Lists `/admins/{uid}`, creates/updates admin accounts with `validateAdminProfileInput`, and toggles active status while disabling deactivation on bootstrapped owner `mohammedrezzafahlevi@gmail.com`.
4. **Observed Result**: **PASS** (Auth gate verified in browser desktop/mobile with zero console errors; repository RBAC, anti-lockout, and atomic conversion verified in `npm run test:db` 9/9).

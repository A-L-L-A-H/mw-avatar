# AVATAR — Prompt 07 Implementation Changelog

**Date**: 2026-12-01  
**Scope**: Full frontend-backend reconciliation, remaining feature wiring, mobile responsive hardening, and end-to-end verification.

---

## Summary of Changes

### 1. Public Inquiry Intake & Zero-PII Self-Service Status Tracker (`/apps/web/components/site-shell.tsx`)
- Added per-draft `Idempotency-Key` header on `POST /api/inquiries` (automatically rotated after successful submission).
- Surfaced the one-time `lookupToken` alongside `referenceCode` in the confirmation box with a `Salin Kode + Token` / `Copy Ref + Token` button and pre-fill convenience.
- Built the accessible `Cek Status Inquiry` / `Track Inquiry Status` section backed by `computeInquiryLookupHash()` and `provider.inquiries.getPublicStatusByHash()`, displaying `referenceCode`, localized `statusLabel`, and `updatedAt` with zero PII exposure.

### 2. AVATAR CALO Playground Live SSE Streaming & TPM Telemetry (`/apps/web/components/calo-playground.tsx`)
- Wired live Server-Sent Events streaming via `POST /api/calo/v1/chat/completions` (`Authorization: Bearer <guestKey>`, `stream: true`) enabled by default with a `Streaming SSE Real-Time` toggle and an `AbortController`-backed `Hentikan` / `Stop` button.
- Progressive token rendering in `[data-testid="calo-output-text"]`, reading `X-Calo-Mode`, `X-Calo-Expert-Lane`, and `X-Calo-Failover` headers, followed by automatic `/api/calo?key=...` reconciliation of RPM, TPM, Daily quota, and redacted routing traces.
- Surfaced live TPM remaining (`quota.tpmRemaining / quota.tpmLimit`) in the RPM/TPM KPI card and removed the unused `RefreshCw` import.

### 3. AVATAR RADAR Privacy-Safe Anonymized Report Export (`/apps/web/components/radar-workbench.tsx`)
- Added an accessible `Anonimkan Identitas` / `Anonymize Identities` toggle (`aria-pressed`) in the Report tab toolbar.
- Wired `?anonymize=true` into `GET /api/radar?report={markdown|csv|json}` and appended `-anonymized` to downloaded filenames when privacy mode is active.

### 4. AVATAR E-ISP Cash Payments, Technician Settlement, MDR Net Revenue & 2-Phase Safe Isolir Dry-Run (`/apps/web/components/eisp-workbench.tsx`)
- Upgraded KPI 3 (`KAS MASUK (LUNAS)`) to display net collected IDR after MDR (`netCollectedIdr`, `totalMdrFeeIdr`) plus unsettled technician cash (`cashUnsettledIdr`).
- Added `Bayar Tunai` / `Pay Cash` on unpaid/overdue invoices opening an inline cash collector bar (`record-cash-payment`) with `AUTO_CASH` restore feedback and `409 DUPLICATE_PAYMENT_CONFLICT` handling.
- Added an inline `Setor Kas Teknisi` / `Settle Tech Cash` reconciliation bar (`settle-technician-cash`) whenever unsettled technician cash is `> 0`.
- Upgraded Tab 04 (`Eksekusi Kapan Saja`) with a 2-phase safe dry-run panel (`preview-isolate-overdue`) displaying `batchSnapshotToken`, staged target list, toggleable & copyable **Forward RouterOS v7 Script** and **Rollback Script**, explicit confirmation (`confirmBatchToken`), and `409 STALE_BATCH_SNAPSHOT` recovery with one-click dry-run refresh.

### 5. Admin Owner-Only Team & RBAC Management (`/apps/web/components/admin/team-panel.tsx`, `/apps/web/components/admin/admin-shell.tsx`)
- Created modular `TeamPanel` component and wired `03. Tim & Akses RBAC` / `03. Team & RBAC` tab into `AdminDashboard` (visible exclusively when `actor.role === 'owner'`).
- Wired `provider.admins.listAdmins()`, `upsertAdmin()`, and `setAdminActive()` with `validateAdminProfileInput` validation and explicit bootstrapped-owner anti-lockout protection on `mohammedrezzafahlevi@gmail.com`.

### 6. Design System & Responsive Hardening (`/apps/web/app/globals.css`)
- Added AVATAR token-aligned architectural styles for the Inquiry Tracker, CALO toggle stack, E-ISP inline cash/settlement/dry-run panels, and Admin Team & RBAC panel.
- Fixed a mobile horizontal overflow (`scrollWidth: 801 -> 390`) on `/id/products/calo` when routing trace rows are present by adding horizontal scroll containment to `.eisp-table-wrap`.

### 7. Standalone Go E-ISP Daemon (`v0.2.0`) & Next.js Bridge Parity (`/apps/e-isp`, `/apps/web/app/api/eisp/route.ts`)
- Upgraded `apps/e-isp` (`ledger.go`, `http.go`, `cmd/eisp/main.go`, `ledger_test.go`) to `v0.2.0` with full contract parity: 0.70% QRIS MDR & net settlement fields, `RecordCashPayment` (`AUTO_CASH` restore + `409 DUPLICATE_PAYMENT_CONFLICT`), idempotent `SettleTechnicianCash`, `PreviewIsolateOverdue` (FNV-1a snapshot token + `rollback-restore.rsc`), `IsolateOverdueBatchSafe` (`409 STALE_BATCH_SNAPSHOT`), and `--dry-run` / `--confirm-token` CLI flags.
- Wired `POST /api/eisp` Go daemon proxy forwarding for `record-cash-payment` (`/api/v1/eisp/cash/pay`), `settle-technician-cash` (`/api/v1/eisp/cash/settle`), `preview-isolate-overdue` (`/api/v1/eisp/execute`), and structured `409` domain error passthrough (`forwardDaemonJson`), verified via loopback HTTP contract tests in `backend-contracts.test.ts`.

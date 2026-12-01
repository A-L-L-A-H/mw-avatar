# AVATAR — Schema, Rules & Persistence Migration Status

**Last Verified**: 2026-12-01  
**Firestore Database**: `ai-studio-mwavatar-9c19adb0-5292-42f8-a848-57ea972a4f5b`

---

## 1. Schema & Collection Evolution (Prompts 05–07)

| Collection / Schema Artifact | Change Summary | Codebase Status | Remote Firestore Status |
| --- | --- | --- | --- |
| `/inquiries/{inquiryId}` | Added `lookupHash` compatibility while keeping all PII admin-only | **Implemented** (`@avatar/db`, `firestore.rules`) | Live collection active; updated rules pending owner deploy |
| `/inquiry_status/{lookupHash}` | New zero-PII public status shadow (`referenceCode`, `statusLabel`, `updatedAt` only; `list` denied, `get` by 64-char SHA-256 hash allowed) | **Implemented & Tested** (`test:db` 9/9) | **Requires deploying updated `firestore.rules`** before public `get` works on remote Firestore |
| `/inquiry_conversions/{inquiryId}` | New atomic 1:1 conversion lock preventing duplicate project creation | **Implemented & Tested** (`test:db` 9/9) | **Requires deploying updated `firestore.rules`** |
| `/projects/{projectId}` | Extended `discipline` enum with `'e-isp'` and `'calo'` (`PROJECT_DISCIPLINES`) | **Implemented & Tested** (`@avatar/db`, `ProjectsPanel`, `firestore.rules`) | **Requires deploying updated `firestore.rules`** to accept `'e-isp'`/`'calo'` writes remotely |
| `/admins/{uid}` | Owner-only RBAC roster (`listAdmins`, `upsertAdmin`, `setAdminActive`) with bootstrapped-owner anti-lockout (`mohammedrezzafahlevi@gmail.com`) | **Implemented & Tested** (`TeamPanel`, `AdminRepository`, `firestore.rules`) | **Requires deploying updated `firestore.rules`** |
| `apps/radar` JSON Snapshot | Backward-compatible v0.1.0 -> v0.2.0 migration preserving legacy devices | **Implemented** | Local self-hosted daemon |
| `apps/e-isp` Ledger State & Go Daemon (`v0.2.0`) | Added `paymentMethod`, `mdrFeeIdr`, `netAmountIdr`, `collectedBy`, `cashSettledAt`, `settlementBatchId`, `AUTO_CASH` trigger, 2-phase safe isolir dry-run (`preview-isolate-overdue`), `confirmBatchToken` (`409 STALE_BATCH_SNAPSHOT`), and `/api/eisp` Go daemon HTTP bridge parity | **Implemented & Web/Bridge Tested** (`test:web` 43/43; Go unit tests added in `ledger_test.go`, `go test` requires external Go toolchain) | In-memory per-tab sandbox & standalone Go daemon (`v0.2.0`) |

---

## 2. Deployment Action Required for `firestore.rules`

- **Local Validation**: `npm run rules:lint` -> **PASS (0 errors)** against `/firestore.rules`.
- **Container Deploy Blocker**: Executing `deploy_firebase` / `DeployRules` RPC in this AI Studio container returned `GraphQL errors: The caller does not have permission`.
- **Required Next Step (by Project Owner)**:
  ```bash
  firebase deploy --only firestore:rules
  ```
  Run from an authenticated owner session (`mohammedrezzafahlevi@gmail.com`) with Firebase Rules Admin / Owner IAM role on the target project. No destructive data migration is needed; all new fields and collections are strictly additive and backward-compatible.

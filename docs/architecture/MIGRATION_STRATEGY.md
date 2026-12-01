# AVATAR — MIGRATION STRATEGY & ROLLBACK PLAYBOOK

**Date**: 2026-12-01  
**Golden Rule**: *No destructive schema, rule, or data migration without (1) pre-flight backup, (2) staging validation, (3) impact analysis, and (4) a tested step-by-step rollback path.* All planned migrations follow the **Expand → Verify → Contract** pattern.

---

## 1. Migration Sequence Overview

| ID | Migration Scope | Risk Level | Downtime | Reversibility | Prerequisite |
| :---: | :--- | :---: | :---: | :---: | :--- |
| **M1** | Consolidate `@avatar/db` (`F-12`): retire duplicate `apps/web/lib/domain` & `repositories` shims | Low | `0` | Instant (`git revert`) | Full `test:db` + `test:web` green |
| **M2** | Firestore Rules & Blueprint Expansion (`PROP-04a`, `PROP-01`): add `'e-isp'` & `'calo'` disciplines + `/inquiry_conversion_locks` + `/inquiry_status` | Medium | `0` | Fully Reversible (additive rules first) | `npm run rules:lint` zero errors + Staging DB test |
| **M3** | Workbench Sandbox Cutover (`PROP-02`): migrate RADAR & E-ISP web simulators from server `globalThis` singletons to browser session state | Low | `0` | Instant (feature toggle / revert) | TS engine parity tests green |
| **M4** | CALO Quota & API Hardening (`PROP-03a`/`03b`): remove `reset-key`, add IP-cap, SSE streaming & optional persistent KV store | Medium | `0` | Reversible (non-breaking `stream` opt-in; `reset-key` permanently retired) | Sanitizer & SDK streaming integration tests |
| **M5** | Local Go Daemon Snapshot Schema Upgrades (`RADAR v0.2→v0.3`, `E-ISP v0.1→v0.2`): additive `omitempty` JSON fields (`PROP-05`/`06`) | Low–Medium | `< 5s` restart | Automatic pre-migration `.bak` rollback | Go backward-compat snapshot unit tests |

---

## 2. Detailed Migration Playbooks

### M1 · `@avatar/db` Code Consolidation (`F-12`)
- **Impact Analysis**: Code-only refactor; zero database schema or user-visible changes. Touches imports in `apps/web/components/admin/*`, `apps/web/components/contact/*`, and `apps/web/app/api/inquiries/route.ts`.
- **Execution**:
  1. Re-point all `apps/web` imports to `@avatar/db`.
  2. Delete redundant `apps/web/lib/domain/operations.ts` and `apps/web/lib/repositories/*` (retain or merge `operations.test.ts` into `packages/db/src/__tests__/`).
  3. Run `npm run test:db && npm run test:web && npm run lint && npm run build`.
- **Rollback**: Single `git revert` commit.

---

### M2 · Firestore Rules, Blueprint & Atomic Conversion Migration (`PROP-04a` + `PROP-01`)
- **Pre-Flight Backup**: Export production Firestore collections (`/admins`, `/inquiries`, `/projects`) to encrypted GCS backup bucket (or JSON snapshot) prior to deploying rule changes.
- **Impact Analysis**:
  - **Existing Data**: `100%` backward compatible — existing `/projects` documents with `discipline in ['connect','host','build','run','radar','mixed']` remain valid; adding `'e-isp'` and `'calo'` is purely additive.
  - **Existing Converted Projects**: Any pre-existing project with non-empty `sourceInquiryId` will be backfilled into `/inquiry_conversion_locks/{sourceInquiryId}` via a one-time idempotent owner script/action so historical inquiries cannot be re-converted.
- **Expand → Verify → Contract Steps**:
  1. **Expand**: Update `firebase-blueprint.json` and `firestore.rules` to allow `'e-isp'`/`'calo'` disciplines, `/inquiry_conversion_locks/{inquiryId}`, and `/inquiry_status/{lookupHash}`.
  2. **Validate**: Run `npm run rules:lint` (zero errors/warnings) + Red Team rule checklist on Staging Firestore DB.
  3. **Deploy Rules First**: Deploy updated `firestore.rules` via `DeployRules` RPC BEFORE deploying new frontend code (so UI never hits permission errors on new collections/disciplines).
  4. **Deploy App**: Ship atomic `writeBatch` conversion (`PROP-04a`) and zero-PII status shadow write (`PROP-01`).
  5. **Backfill**: Create `/inquiry_conversion_locks/{sourceInquiryId}` for existing converted projects (idempotent skip if already present).
- **Rollback Plan**:
  - Revert frontend revision first; if rule regression occurs, restore previous `firestore.rules` commit and re-run `DeployRules`. Additive lock/status documents are harmlessly ignored by older UI builds.

---

### M3 · Public Workbench Sandbox Cutover (`PROP-02`)
- **Impact Analysis**: Eliminates cross-visitor `globalThis` collisions on `/products/radar` and `/products/e-isp`; preserves live Go daemon proxy when `RADAR_API_URL` / `EISP_API_URL` is configured.
- **Execution**:
  1. Update `/api/radar` and `/api/eisp` to return `{ source: 'client-sandbox' }` when daemon env var is unset instead of mutating server memory.
  2. Execute `radar-engine.ts` and `eisp-engine.ts` inside client React state / `sessionStorage`.
  3. Verify with 2-context Playwright isolation test (`LT-01`).
- **Rollback**: Revert web deployment revision (`< 5 min`).

---

### M4 · CALO Security Cutover & Streaming Rollout (`PROP-03a` → `PROP-03b`)
- **Impact Analysis**:
  - **Breaking Change (Intentional Security Fix)**: Any external script abusing `POST /api/calo { action: "reset-key" }` will immediately receive `410 Gone` / `400 Bad Request`. Zero legitimate users affected.
  - **Non-Breaking Additions**: `stream: true` is strictly opt-in; existing `stream: false` / omitted JSON clients remain 100% compatible.
  - **Trace Privacy Hardening**: Removing `promptPreview` from shared `/api/calo` trace list removes cross-visitor prompt leakage cleanly.
- **Execution**:
  1. Deploy `PROP-03a` (`reset-key` removal + IP cap + drop `promptPreview`) immediately as P0.
  2. Deploy `PROP-03b` (SSE streaming + 45s lane cooldown + TPM/RPM quota store) behind automated zero-vendor sanitizer CI gate.
- **Rollback**: Roll back `PROP-03b` independently without ever re-enabling `reset-key`!

---

### M5 · Local Go Daemon Snapshot Schema Upgrades (`RADAR` & `E-ISP`)
- **Pre-Flight Safety (Built Into Go Binary)**:
  1. Before writing a newly upgraded schema version (`v0.1.0 → v0.2.0` for E-ISP; `v0.2.0 → v0.3.0` for RADAR), the daemon automatically copies the existing on-disk JSON file to `<file>.pre-upgrade-v0.1.0.bak` (`0600`) if not already backed up.
  2. All new fields (`paymentMethod`, `mdrFeeIdr`, `netAmountIdr`, `collectedBy`, `cashSettledAt`, `rollbackCommand`, `batchSnapshotHash`) use Go JSON `omitempty` and safe zero-value defaults (`paymentMethod = "QRIS"` if `qrisRef != ""`, `mdrFeeIdr = 0`, `netAmountIdr = amountIdr`).
- **Verification**: Unit tests load real fixture snapshots from `v0.1.0` and assert 100% record preservation + accounting balance check.
- **Rollback**: Stop binary → install previous binary release → `cp eisp-ledger.json.pre-upgrade-v0.1.0.bak eisp-ledger.json` → start binary (`RTO < 2 min`).

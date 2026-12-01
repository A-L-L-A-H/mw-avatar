# AVATAR Business Logic & Contract Test Matrix

All core business rules, security invariants, financial calculations, privacy redactions, and API error contracts are verified by automated tests built on Node's native `node:test` runner (`npx --yes tsx --test`).

---

## 1. Test Execution Commands

| Suite | Command | Scope |
| --- | --- | --- |
| **Database & Domain Contracts** | `npm run test:db` | `@avatar/db` domain rules, Firestore mappers, `AdminRepository` anti-lockout, zero-PII status shadows, atomic 1:1 inquiry-to-project conversion |
| **Backend & Product Engines** | `npm run test:web` | RADAR engine, E-ISP engine, CALO engine, Prompt 06 backend contracts (`backend-contracts.test.ts`), workshop utilities, handbook & operations domain |
| **Design Token System** | `npm run test:ui` | `@avatar/ui` token generation & integrity checks |
| **Firestore Security Rules Lint** | `npm run rules:lint` | `@firebase/eslint-plugin-security-rules` static security audit on `firestore.rules` |
| **TypeScript + Next.js Production Build** | `npm run build` | Full type-check and bundle verification across `apps/web` and workspace packages |

---

## 2. Business Rule Traceability Matrix

| Domain | Rule / Security Invariant | Automated Test File | Assertion Verified |
| --- | --- | --- | --- |
| **Operations (`@avatar/db`)** | `e-isp` & `calo` are first-class project disciplines | `packages/db/src/__tests__/repository.test.ts` | `mapTopicToDiscipline` maps RADAR, E-ISP, CALO, and MikroTik topics accurately |
| **RBAC Anti-Lockout** | Bootstrapped owner (`mohammedrezzafahlevi@gmail.com`) cannot be deactivated | `packages/db/src/__tests__/repository.test.ts` | `setAdminActive(owner.uid, false)` & `upsertAdmin({ active: false })` reject; regular admin deactivation succeeds |
| **Public Status Shadow** | Public status tracking exposes zero PII & tracks admin updates | `packages/db/src/__tests__/repository.test.ts` | `getPublicStatusByHash` omits `email`/`name`/`message`, transitions `Received` -> `Under Review` -> `Active Project`, rejects malformed hashes |
| **Atomic 1:1 Conversion** | Inquiry converts to at most one project; replays are idempotent; rejected inquiries cannot convert | `packages/db/src/__tests__/repository.test.ts` | 1st call creates project + note + activity + `accepted`; 2nd call returns `alreadyConverted: true` with identical `project.id`; rejected inquiry throws |
| **Firestore Path Safety** | Invalid/traversal document IDs rejected before touching Firestore | `packages/db/src/__tests__/repository.test.ts` | `../escape` and `bad/id` rejected without invoking DB accessor |
| **CALO Rate Limiter** | Enforces RPM, TPM, and Daily caps; refunds quota on dual-lane `502` | `apps/web/lib/backend-contracts.test.ts` | `refund()` restores RPM/TPM/Daily; `recordActualTokens()` enforces TPM ceiling; 60s rollover resets minute counters only |
| **CALO Circuit Breaker** | 3 failures in 60s -> `OPEN_COOLDOWN` (45s) -> `HALF_OPEN` -> `CLOSED` | `apps/web/lib/backend-contracts.test.ts` | Blocks during cooldown, allows single probe after 45s, re-opens on probe failure, closes on probe success |
| **CALO Zero-Vendor Policy** | Zero third-party AI vendor or upstream model names in outputs/streams | `apps/web/lib/backend-contracts.test.ts` | `sanitizeCaloOutput()` scrubs vendor strings; `executeCaloStream()` emits valid OpenAI SSE chunks ending in `data: [DONE]` with zero vendor strings |
| **CALO Guest Key Cap** | Max 3 guest keys minted per hour per IP | `apps/web/lib/backend-contracts.test.ts` | Keys 1–3 succeed; 4th returns `ok: false` with positive `retryAfterSeconds` |
| **RADAR Privacy Export** | Anonymized exports scrub all IPv4, MAC, and owner PII while preserving exact totals | `apps/web/lib/backend-contracts.test.ts` | Regex checks confirm zero IPv4/MAC across CSV, JSON, and Markdown exports; `totalBytes` and `totalQueries` match raw overview exactly |
| **E-ISP Cash & MDR Ledger** | 0.7% MDR (`70 bps`) on QRIS, 0 MDR on cash, idempotent technician settlement | `apps/web/lib/backend-contracts.test.ts` | `calculateMdrFee(100000) === 700`; cash tracks `cashCollectedIdr`/`cashUnsettledIdr`; second `settleTechnicianCash` settles `0` |
| **E-ISP Duplicate Payment Guard** | Terminal `PAID` invoice cannot be paid again via cash or QRIS | `apps/web/lib/backend-contracts.test.ts` | Throws `EispDomainError` with code `DUPLICATE_PAYMENT_CONFLICT` (`409`) |
| **E-ISP 2-Phase Safe Isolir** | Stale overdue snapshot rejected if any subscriber paid after dry-run | `apps/web/lib/backend-contracts.test.ts` | `previewIsolateOverdue` returns `batchSnapshotToken` + `rollbackScript`; paying 1 invoice causes `isolateAllOverdue` with old token to throw `STALE_BATCH_SNAPSHOT` (`409`) |
| **Inquiry Webhook** | Honest `unconfigured` mode, SSRF protocol guard, zero-PII payload, 1h dedupe, 3× retry -> dead-letter | `apps/web/lib/backend-contracts.test.ts` | Empty URL -> `unconfigured`; `file://` rejected; payload excludes `email`; replay -> `deduplicated`; 503×3 increments `deadLetterCount` |
| **API Kit & Log Hygiene** | Canonical error envelope (`X-Request-Id`, `Retry-After`) & PII log redaction | `apps/web/lib/backend-contracts.test.ts` | `apiErrorResponse` sets headers and `requestId`; `scrubLogFields` masks `email`, `prompt`, `apiKey` |

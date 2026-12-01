# AVATAR API Error Catalog

Every backend route handler uses `apiErrorResponse()` from `apps/web/lib/api-kit.ts`, ensuring uniform HTTP status semantics, zero stack trace exposure, correlation IDs (`X-Request-Id`), and deterministic machine-readable codes.

---

## 1. Standard Error Response Schema

```json
{
  "error": {
    "code": "string_machine_code",
    "message": "Clear, actionable description safe to display or log.",
    "field": "optional_input_field",
    "retryAfterSeconds": 30
  },
  "requestId": "req_0123456789ab"
}
```

---

## 2. HTTP Error Code Matrix

| HTTP Status | `error.code` | Route(s) | Trigger Condition | Client Recovery Action |
| --- | --- | --- | --- | --- |
| `400` | `invalid_json` | All `POST` routes | Malformed JSON body | Fix JSON serialization before retrying. |
| `400` | `invalid_input` | `/api/inquiries`, `/api/inquiries/notify`, `/api/radar`, `/api/eisp`, `/api/calo/v1/chat/completions` | Missing required fields, length bounds exceeded, invalid email/enum, or empty messages array | Highlight `error.field` in UI and prompt user correction. |
| `400` | `unknown_action` | `/api/calo`, `/api/radar`, `/api/eisp` | Unrecognized `action` discriminator | Verify client payload against `API_REFERENCE.md`. |
| `401` | `unauthorized` | `/api/calo/v1/chat/completions` | Missing or malformed `Authorization: Bearer avt_guest_*` / `X-CALO-Key` | Mint a guest key via `POST /api/calo` (`action: "mint-key"`). |
| `403` | `permission_denied` | Firestore Client SDK (`@avatar/db`) | Unauthenticated or non-admin user attempted admin collection read/write, or non-owner attempted admin mutation | Sign in via Firebase Google Auth with an active admin account. |
| `404` | `not_found` | `/api/eisp`, `/api/radar`, `@avatar/db` | Target `invoiceId`, `subscriberId`, `refId`, `deviceId`, or document ID does not exist | Refresh snapshot and remove stale UI references. |
| `409` | `duplicate_payment_conflict` | `/api/eisp` (`qris-resolve`, `record-cash-payment`) | Attempted to settle an invoice already in terminal `PAID` state (prevents QRIS + Cash double billing) | Refresh ledger snapshot; display existing payment receipt. |
| `409` | `stale_batch_snapshot` | `/api/eisp` (`isolate-overdue` with `confirmBatchToken`) | One or more overdue subscribers paid between `preview-isolate-overdue` and final confirmation | Re-run `preview-isolate-overdue` to generate a fresh `batchSnapshotToken` and review updated target list. |
| `410` | `endpoint_retired` | `/api/calo` (`action: "reset-key"`) | Legacy manual quota reset endpoint permanently retired to prevent abuse | Wait for rolling 60s/24h quota window or mint a new key within IP limits. |
| `429` | `rate_limited` | `/api/inquiries`, `/api/inquiries/notify`, `/api/calo` (`mint-key`), `/api/calo/v1/chat/completions` | Caller exceeded IP rate limit, 3 keys/hr/IP mint cap, or CALO RPM/TPM/Daily quota | Respect `Retry-After` header / `error.retryAfterSeconds` countdown before retrying. |
| `500` | `internal_error` | All routes | Unexpected runtime failure (sanitized; stack trace never returned) | Log `requestId` and retry with exponential backoff if idempotent. |
| `502` | `upstream_unavailable` | `/api/calo/v1/chat/completions` | Both primary and fallback MoE lanes failed or are in `OPEN_COOLDOWN`. Consumed quota is automatically refunded. | Wait 5–45 seconds for circuit breaker `HALF_OPEN` recovery; inspect `/api/health`. |

---

## 3. Domain & Firestore Error Mapping

### E-ISP Domain Errors (`EispDomainError`)
| `EispDomainError.code` | Mapped HTTP Status | Mapped `error.code` |
| --- | --- | --- |
| `NOT_FOUND` | `404` | `not_found` |
| `DUPLICATE_PAYMENT_CONFLICT` | `409` | `duplicate_payment_conflict` |
| `STALE_BATCH_SNAPSHOT` | `409` | `stale_batch_snapshot` |
| `INVALID_INPUT` | `400` | `invalid_input` |

### Firestore Security & Connectivity Errors (`@avatar/db`)
- Every Firestore client adapter operation validates document IDs (`isValidFirestoreDocId`) before calling the SDK, rejecting path-traversal IDs (`../`, `/`) synchronously.
- Permission failures are wrapped with structured `OperationType` (`get`, `list`, `create`, `update`, `delete`, `write`) and collection path context while stripping PII from error logs.
- Owner anti-lockout (`canDeactivateAdmin`) fails fast both in TypeScript (`AdminRepository`) and in `firestore.rules` before any write commits.

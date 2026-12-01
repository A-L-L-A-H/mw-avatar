# AVATAR Authorization & RBAC Matrix

**Security Model:** Deny-by-default (`firestore.rules` Master Gate + explicit server-side route checks).  
**Identity Provider:** Firebase Authentication (Google Sign-In via `signInWithPopup`).  
**Bootstrapped Owner:** `mohammedrezzafahlevi@gmail.com` (verified email, immune to self-lockout/deactivation).

---

## 1. Actor Roles

| Role | Identification Mechanism | Trust Boundary |
| --- | --- | --- |
| **Public Visitor** | Unauthenticated browser / HTTP client | Untrusted; IP rate-limited; zero access to PII collections |
| **CALO Guest Key Holder** | `Authorization: Bearer avt_guest_*` | Untrusted; constrained by per-key RPM/TPM/Daily limits and 3 keys/hr/IP mint cap |
| **Sandbox Operator** | `X-Avatar-Sandbox-Session` header | Untrusted; isolated inside per-session LRU state (`max 200`, 30-min TTL) |
| **Active Admin (`role: 'admin'`)** | Firebase Auth JWT + active `/admins/{uid}` record | Trusted studio staff; full inquiry & project operations; cannot alter `/admins` roster |
| **Bootstrapped Owner (`role: 'owner'`)** | Verified owner email or active `/admins/{uid}` with `role == 'owner'` | Highest privilege; manages `/admins` roster; protected by anti-lockout rules |

---

## 2. HTTP Route Authorization Matrix

| Endpoint | Method | Public Visitor | Guest Key Holder | Active Admin | Bootstrapped Owner | Guardrail |
| --- | --- | --- | --- | --- | --- | --- |
| `/api/health` | `GET` | Allow | Allow | Allow | Allow | Zero PII, zero secrets, zero vendor names |
| `/api/inquiries` | `POST` | Allow | Allow | Allow | Allow | 5 req/10m/IP, honeypot, `Idempotency-Key` |
| `/api/inquiries/notify` | `POST` | Allow | Allow | Allow | Allow | 12 req/10m/IP, 1h `referenceCode` dedupe, zero PII |
| `/api/calo` | `GET` | Allow | Allow | Allow | Allow | Traces strictly privacy-redacted |
| `/api/calo` (`mint-key`) | `POST` | Allow | Allow | Allow | Allow | 3 keys/hour/IP cap |
| `/api/calo` (`reset-key`) | `POST` | Deny (`410`) | Deny (`410`) | Deny (`410`) | Deny (`410`) | Permanently retired |
| `/api/calo/v1/models` | `GET` | Allow | Allow | Allow | Allow | Public specialist catalog |
| `/api/calo/v1/chat/completions` | `POST` | Deny (`401`) | Allow | Allow | Allow | RPM/TPM/Daily quota + output vendor scrub |
| `/api/radar` | `GET`/`POST` | Allow | Allow | Allow | Allow | Isolated per `X-Avatar-Sandbox-Session` |
| `/api/eisp` | `GET`/`POST` | Allow | Allow | Allow | Allow | Isolated per `X-Avatar-Sandbox-Session` |

---

## 3. Firestore Collection Security Matrix (`firestore.rules`)

| Collection Path | Operation | Public Visitor | Active Admin | Bootstrapped Owner | Invariants Enforced in Rules |
| --- | --- | --- | --- | --- | --- |
| `/admins/{adminId}` | `get` | Deny | Self only | Allow | Non-owners cannot read peer admin docs |
| `/admins/{adminId}` | `list` | Deny | Deny | Allow | Roster enumeration restricted to Owner |
| `/admins/{adminId}` | `create` | Deny | Deny | Allow | Valid schema (`uid`, `email`, `role`, `active`) |
| `/admins/{adminId}` | `update` | Deny | Deny | Allow | **Anti-lockout:** Cannot deactivate or demote bootstrapped owner |
| `/admins/{adminId}` | `delete` | Deny | Deny | Allow | **Anti-lockout:** Cannot delete bootstrapped owner document |
| `/inquiries/{inquiryId}` | `create` | Allow | Allow | Allow | Exact 16-field schema; forced `status == 'new'`, `priority == 'medium'`, `assignedTo == ''` |
| `/inquiries/{inquiryId}` | `get`/`list`/`update`/`delete` | Deny | Allow | Allow | PII completely isolated from public reads; immutable `referenceCode` & `createdAt` |
| `/inquiries/{inquiryId}/notes/{noteId}` | `get`/`list`/`create`/`update`/`delete` | Deny | Allow | Allow | Parent inquiry must exist; `authorUid == request.auth.uid` on create |
| `/inquiry_status/{lookupHash}` | `get` | Allow | Allow | Allow | Direct `get` only; `lookupHash` must be 64-char SHA-256 hex; zero PII fields |
| `/inquiry_status/{lookupHash}` | `list` | Deny | Allow | Allow | Prevents public enumeration of submitted inquiries |
| `/inquiry_status/{lookupHash}` | `create` | Allow | Allow | Allow | Forced `statusLabel == 'Received'`; zero PII fields (`referenceCode`, `statusLabel`, `updatedAt`) |
| `/inquiry_status/{lookupHash}` | `update`/`delete` | Deny | Allow | Allow | Only admins advance public status shadow |
| `/inquiry_conversion_locks/{inquiryId}` | `get`/`list` | Deny | Allow | Allow | Admin-only lock inspection |
| `/inquiry_conversion_locks/{inquiryId}` | `create` | Deny | Allow | Allow | Create-once lock guaranteeing 1:1 inquiry-to-project idempotency; `convertedByUid == request.auth.uid` |
| `/inquiry_conversion_locks/{inquiryId}` | `update`/`delete` | Deny | Deny | Deny | **Strictly immutable** audit lock |
| `/projects/{projectId}` | `get`/`list`/`create`/`update`/`delete` | Deny | Allow | Allow | Valid discipline (`connect`, `host`, `build`, `run`, `radar`, `e-isp`, `calo`, `mixed`) |
| `/projects/{projectId}/tasks/{taskId}` | `get`/`list`/`create`/`update`/`delete` | Deny | Allow | Allow | Parent exists or created in same `writeBatch` (`exists \|\| existsAfter`) |
| `/projects/{projectId}/activity/{activityId}` | `get`/`list`/`create` | Deny | Allow | Allow | Parent exists or created in same `writeBatch` (`exists \|\| existsAfter`); append-only audit trail |
| `/projects/{projectId}/activity/{activityId}` | `update`/`delete` | Deny | Deny | Deny | Immutable project activity log |

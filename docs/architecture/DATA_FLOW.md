# AVATAR — DATA FLOW & CONSISTENCY ARCHITECTURE

**Date**: 2026-12-01  
**Design Principle**: *Choose the exact consistency guarantee required per workflow—never enforce slow global consensus where local/eventual consistency suffices, and never tolerate eventual consistency on money, RBAC, or 1:1 conversions.*

---

## 1. Per-Workflow Consistency & Source-of-Truth Matrix

| Workflow | Authoritative Source of Truth | Consistency Model | Concurrency Control | Caching & Invalidation |
| :--- | :--- | :--- | :--- | :--- |
| **W1 · Public Inquiry Intake** | Cloud Firestore (`/inquiries/{id}`) | **Strong** for Inquiry + `/inquiry_status/{hash}` (`writeBatch`); **Eventual** (async) for Owner Webhook (`PROP-01`) | `Idempotency-Key` + deterministic doc ID prevents duplicate submits on double-click | No read cache (admin list queries Firestore directly; manual/event refresh) |
| **W2 · Inquiry → Project Conversion** | Cloud Firestore (`/projects/{id}` + `/inquiry_conversion_locks/{inquiryId}`) | **Strong Atomic (`writeBatch`)** across Lock, Project, Inquiry status, Public status shadow, Inquiry Note, Project Activity | Deterministic `/inquiry_conversion_locks/{inquiryId}` (`!exists()` rule) rejects concurrent admin race conditions | Optimistic UI update rolled back on batch error; fresh read after commit |
| **W3 · Admin RBAC Update/Revocation** | Cloud Firestore (`/admins/{uid}`) | **Strong** (Firestore server-side `get()` inside `firestore.rules`) | Owner-only single-doc update + anti-lockout check | **Zero stale RBAC cache**: Firestore evaluates `/admins/$(request.auth.uid).active == true` on every privileged request |
| **W4 · Public Web Sandboxes (`RADAR`/`E-ISP`)** | Visitor Browser Tab (`sessionStorage` / React State) (`PROP-02`) | **Local Immediate** (per-tab isolation) | Zero cross-user contention (each visitor has own browser runtime) | Ephemeral tab storage; instant `Reset Sandbox` clears session |
| **W5 · Live Local `RADAR` Daemon** | Local `<dataDir>/radar-state.json` | **Strong In-Process (`sync.RWMutex`)** + atomic temp-file rename | Single Go process write lock (`mu.Lock()`) | In-memory map + rolling slice (`max 2000`); instant read snapshots (`mu.RLock()`) |
| **W6 · Live Local `E-ISP` Ledger & Isolir** | Local `<dataDir>/eisp-ledger.json` | **Strong In-Process (`sync.RWMutex`)** for ledger & payment lock; **Eventual** for `RADAR → E-ISP` discovery pull | `sync.RWMutex` + Terminal `PAID` lock + `batchSnapshotHash` stale-check on batch isolir | Local snapshot cached in Go memory; RouterOS state synced via queued/confirmed `.rsc` jobs |
| **W7 · `CALO` Public MoE Gateway** | Server Quota Store (`CaloGuestKeyQuota`) + Upstream MoE Capacity | **Best-Effort Bounded** (in-memory on single node) → **Strong Atomic Counter** (when backed by KV/Redis under multi-instance scaling) | Atomic check-and-increment before inference; atomic refund on `502` total failure | `Cache-Control: no-store, max-age=0` on all completions (`calo-server.ts:506`); `/v1/models` cacheable `60s` |
| **W8 · Static Brand Assets & Editorial Pages** | `apps/web/public/*` + Next.js Build Output | **Eventual (Immutable CDN)** | Read-only static artifacts | Long-lived CDN immutable cache for hashed `_next/static/*`; `revalidate` / static headers for PNG kit |

---

## 2. Critical Read/Write Request Lifecycles

### 2.1 Public Inquiry Submission + Owner Alert (`PROP-01` Target)
```
Browser (/contact)
  │ 1. POST /api/inquiries (payload + Idempotency-Key + honeypot='')
  ▼
Next.js Route Handler (/api/inquiries)
  │ 2. Validate schema (@avatar/db) + IP sliding rate limit (5/10m)
  │ 3. Compute lookupToken (6-char random) & lookupHash = SHA256(ref:token)
  │ 4. Return validated payload + signed/verified write bundle (Starter Tier client-SDK compatible)
  ▼
Browser → Firestore writeBatch (2 docs atomically):
  ├─ create /inquiries/{deterministicId}         (status='new', priority='medium', assignedTo='')
  └─ create /inquiry_status/{lookupHash}         (referenceCode, statusLabel='Received', updatedAt)
  │
  ▼ (On Firestore commit success)
Browser → POST /api/inquiries/notify (referenceCode, category, topic — zero PII body!)
  │ 5. Next.js validates referenceCode format + dedupe key → fires async Owner Webhook (3s timeout, 3x exp retry)
  └─ Always returns 202 Accepted cleanly (webhook failure never rolls back saved inquiry)
```
*(Architectural Note — see `ADR-002`: Because Firebase Starter Tier projects do not allow IAM-privileged `firebase-admin` Firestore writes, keeping the atomic `writeBatch` on the client SDK guarded by hardened `firestore.rules` while executing validation, rate limiting, and non-blocking owner webhook dispatch in Next.js API routes works reliably on both Starter Tier and Blaze deployments without requiring IAM service accounts!)*

### 2.2 Atomic Inquiry-to-Project Conversion (`PROP-04a` Target)
```
Admin Browser (/admin)
  │ 1. Click "Convert to Project" on inquiryId
  │ 2. Pre-check: getDoc(/inquiry_conversion_locks/{inquiryId})
  │    ├─ Exists? -> Stop immediately; open existing projectId with informational toast (Idempotent!)
  │    └─ Missing? -> Execute single Firestore writeBatch:
  │         (a) create /inquiry_conversion_locks/{inquiryId}   [Rule: !exists() guarantees 1:1 under concurrency]
  │         (b) create /projects/{projectId}                   [discipline in allowlist incl. e-isp, calo]
  │         (c) update /inquiries/{inquiryId}                  [status: 'accepted', updatedAt: serverTimestamp()]
  │         (d) create /inquiries/{inquiryId}/notes/{noteId}   [kind: 'status_change', "Converted to PRJ-XXXX"]
  │         (e) create /projects/{projectId}/activity/{actId}  ["Created from inquiry AVT-XXXXXX"]
  │         (f) update /inquiry_status/{lookupHash}            [statusLabel: 'Active Project' if hash known]
  ▼
Firestore Server Commit
  ├─ All 5-6 writes succeed atomically, OR
  └─ Concurrent second admin hits lock collision -> entire batch aborts cleanly with zero duplicate project!
```

### 2.3 E-ISP 2-Phase Batch Isolir & Concurrent Payment Race Guard (`PROP-05`)
```
Operator UI (/products/e-isp or Local E-ISP UI)
  │ 1. POST /api/eisp { action: "preview-isolate-overdue" }
  │    └─ Go Ledger acquires RLock -> collects all OVERDUE+ACTIVE subscribers
  │    └─ Generates forward isolate-YYYYMMDD.rsc + rollback-restore-YYYYMMDD.rsc
  │    └─ Computes batchSnapshotHash = SHA256(sorted subscriberIds + invoiceStatuses)
  ▼
Human Operator Review Modal (Mandatory Approval Gate)
  │ 2. Operator inspects affected count, downloads rollback-restore.rsc, clicks Confirm
  │ 3. POST /api/eisp { action: "isolate-overdue", confirmBatchToken: batchSnapshotHash }
  ▼
Go Ledger acquires Write Lock (mu.Lock)
  │ 4. Re-computes live hash of currently OVERDUE+ACTIVE subscribers
  │    ├─ Hash MISMATCH (e.g., subscriber paid QRIS/Cash 10s ago!)
  │    │    └─ ABORT with 409 STALE_BATCH_SNAPSHOT -> forces fresh preview (zero accidental isolir!)
  │    └─ Hash MATCH
  │         └─ Transitions subscribers -> ISOLATED, appends ExecutionJobs w/ rollbackCommand
  │         └─ Atomic write eisp-ledger.json.tmp -> rename -> eisp-ledger.json
  ▼
Return Executed Batch Summary + Rollback Verification Link
```

### 2.4 CALO Public MoE Request & Streaming Data Flow (`PROP-03b`)
```
Developer SDK / Playground
  │ POST /api/calo/v1/chat/completions { model: "dukun-kode", messages, stream: true }
  │ Header: Authorization: Bearer calo-guest-xxxx
  ▼
Next.js Route Handler (apps/web/app/api/calo/v1/chat/completions/route.ts)
  ├─ [Step 1] Validate alias, messages, prompt char limit (400 on error)
  ├─ [Step 2] Atomic Quota Check (RPM + TPM + UTC Daily on keyHash) -> 429 + Retry-After on exceed
  ├─ [Step 3] Check Primary MoE Lane Circuit State (CLOSED vs OPEN_COOLDOWN 45s)
  │    ├─ CLOSED -> Open upstream stream/call on Primary Lane
  │    │    └─ On 429/5xx before first token -> record lane failure (trip 45s cooldown at 3/60s) -> Hop to Fallback Lane
  │    └─ OPEN_COOLDOWN -> Bypass directly to Fallback Lane (failover = true)
  ├─ [Step 4] Zero-Vendor Sanitizer wraps every SSE chunk / JSON body / error message
  ├─ [Step 5] On dual-lane 502 failure -> Refund caller's daily quota counter atomically
  └─ [Step 6] Emit SSE stream (text/event-stream) or JSON + X-Calo-* & X-RateLimit-* headers + Cache-Control: no-store
```

---

## 3. Known Race Conditions & Architectural Mitigations

| Race Condition Scenario | Current Risk | Architectural Mitigation |
| :--- | :--- | :--- |
| **Two visitors mutate RADAR/E-ISP web demo simultaneously** | High (verified `globalThis` singleton bug) | `PROP-02`: Execute public simulators exclusively in client browser tab state; zero shared server memory. |
| **Admin double-clicks "Convert to Project" or 2 admins convert same inquiry** | High (verified non-atomic 2-call write in `admin-shell.tsx:416`) | `PROP-04a`: Single `writeBatch` gated by `/inquiry_conversion_locks/{inquiryId}` (`!exists()` rule). |
| **Subscriber pays QRIS/Cash while operator reviews Batch Isolir modal** | Medium (field outage risk) | `PROP-05`: `batchSnapshotHash` verification under Go `sync.RWMutex` write lock aborts stale batch (`409`). |
| **Subscriber pays QRIS right after paying Cash to field technician** | Medium (ledger corruption risk) | Terminal `PAID` invoice lock rejects second settlement and raises explicit `DUPLICATE_PAYMENT_CONFLICT` notice. |
| **Power loss on RT/RW Net mini-PC / Armbian STB during ledger write** | Medium (JSON corruption) | Write to `.tmp` (`0600`) + `fsync` + atomic `os.Rename` + retained `.bak` snapshot. |
| **Burst parallel requests with same CALO guest key** | Low–Medium (counter skew across serverless instances) | Atomic increment before upstream dispatch; migrate quota store from `globalThis` to persistent KV when horizontally scaled (`ADR-004`). |

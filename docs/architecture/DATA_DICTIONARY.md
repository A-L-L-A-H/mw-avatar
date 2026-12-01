# AVATAR — DATA DICTIONARY

**Date**: 2026-12-01  
**Synchronization Standard**: Firestore field names, types, and length limits match `firebase-blueprint.json` and `firestore.rules` verbatim. Planned additive fields from Prompt 04 are explicitly marked `[PLANNED: PROP-XX]`.

---

## 1. Cloud Firestore — Workshop Operations

### 1.1 `AdminProfile` (`/admins/{adminId}`)
| Field | Type | Required | Constraints / Enum | Mutability | PII | Notes |
| :--- | :--- | :---: | :--- | :--- | :---: | :--- |
| `uid` | `string` | Yes | `1..128`, `^[a-zA-Z0-9_\-]+$`, `== adminId` | Immutable | No | Firebase Auth UID |
| `email` | `string` | Yes | Email format, `5..200` | Immutable | **Yes** | Verified Google account email |
| `displayName` | `string` | Yes | `1..120` | Owner-mutable | **Yes** | Display name in `/admin` |
| `role` | `string` | Yes | `owner \| admin` | Owner-mutable | No | RBAC tier |
| `active` | `boolean` | Yes | `true \| false` | Owner-mutable | No | `false` revokes access immediately; owner anti-lockout |
| `createdAt` | `timestamp` | Yes | `== request.time` on create | Immutable | No | Server timestamp |
| `updatedAt` | `timestamp` | Yes | `== request.time` on write | System-updated | No | Server timestamp |

### 1.2 `Inquiry` (`/inquiries/{inquiryId}`)
| Field | Type | Required | Constraints / Enum | Mutability | PII | Notes |
| :--- | :--- | :---: | :--- | :--- | :---: | :--- |
| `referenceCode` | `string` | Yes | `4..32` (format `AVT-XXXXXX`) | Immutable | No | Publicly shown receipt ID |
| `name` | `string` | Yes | `2..120` | Immutable | **Yes** | Submitter full name |
| `email` | `string` | Yes | Email format, `5..200` | Immutable | **Yes** | Submitter contact email |
| `organization` | `string` | Yes | `0..160` | Admin-mutable | Low | Company/ISP/community name |
| `category` | `string` | Yes | `contact \| project_proposal \| collaboration \| partnership \| general` | Admin-mutable | No | Intake classification |
| `topic` | `string` | Yes | `1..120` | Admin-mutable | No | Subject line / product reference |
| `projectScope` | `string` | Yes | `0..300` | Admin-mutable | No | Brief scope summary |
| `budgetRange` | `string` | Yes | `0..80` | Admin-mutable | **Yes** | Sensitive commercial estimate |
| `timeline` | `string` | Yes | `0..80` | Admin-mutable | No | Desired schedule |
| `message` | `string` | Yes | `10..4000` | Immutable | **Yes** | Client brief body |
| `locale` | `string` | Yes | `en \| id` | Immutable | No | Submission language |
| `status` | `string` | Yes | `new \| reviewing \| qualified \| in_discussion \| proposal_sent \| accepted \| rejected \| archived` | Admin-mutable | No | Must be `'new'` on public create |
| `priority` | `string` | Yes | `low \| medium \| high \| urgent` | Admin-mutable | No | Must be `'medium'` on public create |
| `assignedTo` | `string` | Yes | `0..160` | Admin-mutable | Low | Must be `''` on public create |
| `createdAt` | `timestamp` | Yes | `== request.time` | Immutable | No | Server timestamp |
| `updatedAt` | `timestamp` | Yes | `== request.time` | System-updated | No | Server timestamp |

### 1.3 `InquiryNote` (`/inquiries/{inquiryId}/notes/{noteId}`)
| Field | Type | Required | Constraints / Enum | Mutability | PII | Notes |
| :--- | :--- | :---: | :--- | :--- | :---: | :--- |
| `inquiryId` | `string` | Yes | `== parent inquiryId`, `1..128` | Immutable | No | Foreign key to parent |
| `kind` | `string` | Yes | `internal_note \| follow_up \| status_change` | Immutable | No | Note classification |
| `content` | `string` | Yes | `1..2000` | Admin-mutable | Internal | Never exposed publicly |
| `dueDate` | `string` | Yes | `0..32` (ISO date or `''`) | Admin-mutable | No | Optional follow-up date |
| `completed` | `boolean` | Yes | `true \| false` | Admin-mutable | No | Follow-up completion flag |
| `authorUid` | `string` | Yes | `== request.auth.uid` | Immutable | No | Enforced by `firestore.rules:99` |
| `authorEmail` | `string` | Yes | `3..200` | Immutable | **Yes** | Admin attribution |
| `createdAt` / `updatedAt` | `timestamp` | Yes | `== request.time` | Immutable / Updated | No | Server timestamps |

### 1.4 `InquiryPublicStatus` (`/inquiry_status/{lookupHash}`) `[PLANNED: PROP-01]`
| Field | Type | Required | Constraints / Enum | Mutability | PII | Notes |
| :--- | :--- | :---: | :--- | :--- | :---: | :--- |
| `referenceCode` | `string` | Yes | `4..32` (`AVT-XXXXXX`) | Immutable | No | Receipt reference only |
| `statusLabel` | `string` | Yes | `Received \| Under Review \| Proposal Sent \| Active Project \| Archived` | Admin-synced | No | Coarse sanitized public status |
| `updatedAt` | `timestamp` | Yes | `== request.time` | Admin-synced | No | Last status update time |

### 1.5 `InquiryConversionLock` (`/inquiry_conversion_locks/{inquiryId}`) `[PLANNED: PROP-04a]`
| Field | Type | Required | Constraints / Enum | Mutability | PII | Notes |
| :--- | :--- | :---: | :--- | :--- | :---: | :--- |
| `inquiryId` | `string` | Yes | `== docId` | Immutable | No | Guarantees max 1 conversion per inquiry |
| `projectId` | `string` | Yes | `prj_...` | Immutable | No | Target project document ID |
| `projectCode` | `string` | Yes | `PRJ-XXXX` | Immutable | No | Target project code |
| `convertedByUid` | `string` | Yes | `== request.auth.uid` | Immutable | No | Admin actor UID |
| `createdAt` | `timestamp` | Yes | `== request.time` | Immutable | No | Conversion timestamp |

### 1.6 `Project` (`/projects/{projectId}`)
| Field | Type | Required | Constraints / Enum | Mutability | PII | Notes |
| :--- | :--- | :---: | :--- | :--- | :---: | :--- |
| `code` | `string` | Yes | `2..32` (`PRJ-XXXX`) | Immutable | No | Human-readable project key |
| `title` | `string` | Yes | `2..160` | Admin-mutable | No | Project title |
| `clientName` | `string` | Yes | `1..160` | Admin-mutable | Low | Client / org label |
| `summary` | `string` | Yes | `0..2000` | Admin-mutable | Internal | Scope & context |
| `discipline` | `string` | Yes | Current: `connect\|host\|build\|run\|radar\|mixed`; `[PLANNED: PROP-04a]` add `e-isp\|calo` | Admin-mutable | No | Must sync `firestore.rules:120` & blueprint |
| `status` | `string` | Yes | `planning \| active \| on_hold \| completed \| archived` | Admin-mutable | No | Delivery lifecycle |
| `priority` | `string` | Yes | `low \| medium \| high \| urgent` | Admin-mutable | No | Priority flag |
| `ownerName` | `string` | Yes | `0..120` | Admin-mutable | Low | Lead name |
| `ownerUid` | `string` | Yes | `== request.auth.uid` on create | Immutable | No | Creator UID |
| `sourceInquiryId` | `string` | Yes | `0..128` (`''` if manual) | Admin-mutable | No | Back-reference to originating inquiry |
| `targetDate` | `string` | Yes | `0..32` | Admin-mutable | No | Target delivery date |
| `createdAt` / `updatedAt` | `timestamp` | Yes | `== request.time` | Immutable / Updated | No | Server timestamps |

### 1.7 `ProjectTask` (`/projects/{projectId}/tasks/{taskId}`) & `ProjectActivity` (`/projects/{projectId}/activity/{entryId}`)
- **`ProjectTask`**: `projectId` (immutable FK), `kind` (`task | milestone`), `title` (`2..200`), `description` (`0..2000`), `status` (`todo | in_progress | review | done | blocked`), `priority`, `assignee` (`0..120`), `dueDate` (`0..32`), `ownerUid` (immutable), `createdAt`, `updatedAt`.
- **`ProjectActivity`** *(Strictly Append-Only — `update: false`)*: `projectId` (immutable FK), `message` (`2..1000`), `authorUid` (`== request.auth.uid`), `authorEmail` (`3..200`), `createdAt`.

---

## 2. Local Edge Store — `RADAR` (`radar-state.json`)

| Entity | Key Fields | Constraints / Privacy Notes |
| :--- | :--- | :--- |
| **`Device`** | `id`, `ip`, `mac`, `hostname`, `label`, `owner`, `group`, `interface`, `rxBytes` (`int64`), `txBytes` (`int64`), `queryCount`, `topCategory`, `lastSeen`, `routerSource` | Local LAN only; pseudonymized (`HOST-01`, `MAC-REDACTED`) when exported with `anonymize=true` (`PROP-06`). |
| **`Observation`** | `id`, `timestamp`, `sourceIp`, `deviceId`, `deviceLabel`, `domain` (`<=253` chars), `category`, `matchedRule`, `protocol`, `port`, `rxBytes`, `txBytes`, `signalType` (`dns\|connection\|dhcp\|mikrotik-syslog`), `router` | Rolling cap `2,000` records. Strictly metadata—zero URL query strings or decrypted payload content. |
| **`RouterProfile`** | `id`, `name`, `vendor` (`mikrotik`), `host`, `protocol` (`http\|https`), `port`, `username`, `passwordEnvVar`, `pollIntervalSec`, `location`, `enabled`, `lastCheckedAt`, `lastCheckOk`, `lastCheckNote` | **Security Rule**: `passwordEnvVar` stores only an env var name (e.g., `RADAR_MIKROTIK_PASS`), never the password itself. |
| **`SuperuserRecord`** | `username` (`3..64`), `email`, `passwordHash` (PBKDF2-HMAC-SHA256), `createdAt`, `updatedAt` | `passwordHash` is strictly omitted from all HTTP JSON API responses. |
| **`SetupState` & `EnvMonitorConfig`** | `completed`, `completedAt`, `legacyDetected`, `envMonitoringAutoEnabled`, `includeHostInterfaces`, `includeRuntimeMetrics`, `includeCollectorHealth`, `includeStorageHealth` | Controls first-run lock and real-signal-only host telemetry (`envmon`). |

---

## 3. Local Edge Store — `E-ISP` (`eisp-ledger.json`)

| Entity | Key Fields | Constraints / Financial Rules |
| :--- | :--- | :--- |
| **`RouterNode`** | `id`, `name`, `host`, `mode` (`pppoe\|hotspot\|hybrid`), `discovered`, `mapped`, `lastSyncAt`, `online`, `pendingDiscovered[]` | Synced from local RADAR daemon via LAN HTTP. |
| **`BillingPlan`** | `id`, `name`, `profile`, `isolateProfile`, `priceIdr` (`int64 > 0`), `bandwidth` | Integer Rupiah only; profile names sanitized before RouterOS interpolation. |
| **`Subscriber`** | `id`, `name`, `username`, `accessType` (`pppoe\|hotspot\|dhcp`), `routerId`, `routerName`, `ip`, `mac`, `planId`, `planName`, `priceIdr`, `dueDay` (`1..28`), `phone`, `status` (`ACTIVE\|ISOLATED`) | PII (`name`, `phone`) stays strictly on operator's local host—never sent to AVATAR cloud. |
| **`Invoice`** | `id`, `subscriberId`, `subscriber`, `username`, `routerId`, `period` (`YYYY-MM`), `amountIdr` (`int64`), `dueDate`, `status` (`UNPAID\|OVERDUE\|PAID`), `paidAt`, `qrisRef` + **`[PLANNED: PROP-05]`**: `paymentMethod` (`QRIS\|CASH\|TRANSFER`), `mdrFeeIdr` (`int64`), `netAmountIdr` (`int64`), `collectedBy` (`string`), `cashSettledAt` (`string`), `settlementBatchId` (`string`) | Unique `(subscriberId, period)`. Terminal `PAID` lock prevents duplicate settlement. All additive `PROP-05` fields use JSON `omitempty` for backward compatibility. |
| **`QrisSession`** | `refId`, `invoiceId`, `subscriberId`, `merchantName`, `amountIdr`, `payload` (EMVCo CRC16-CCITT), `status` (`PENDING\|PAID\|FAILED\|EXPIRED`), `createdAt`, `expiresAt`, `resolvedAt` | `payload` checksum validated via ISO/IEC 13239 `CRC16-CCITT`. |
| **`ExecutionJob`** | `id`, `routerId`, `subscriberId`, `username`, `accessType`, `action` (`ISOLATE\|RESTORE\|SYNC_PROFILE`), `trigger` (`MANUAL\|AUTO_QRIS\|CASH\|BATCH_OVERDUE`), `command`, `status` (`QUEUED\|EXECUTED\|FAILED`), `createdAt`, `executedAt` + **`[PLANNED: PROP-05]`**: `rollbackCommand`, `batchSnapshotHash` | Commands strictly stripped of RouterOS injection tokens (`;`, `\n`, `\r`, `"`, `$`, `[`, `]`). |

---

## 4. Hosted Public MoE Gateway — `CALO`

| Entity | Key Fields | Constraints / Security Notes |
| :--- | :--- | :--- |
| **`CaloModelAlias`** | `id` (`calo-kilat`, `dukun-kode`, `calo-nalar`, `pujangga-kilat`, `pawang-data`, `calo-hemat`), `moeLaneId`, `moeFallbackLaneId`, `systemInstruction`, `thinkingHigh` | Internal upstream binding is strictly server-side private; public API exposes only `id` and internal `moeLaneId`. |
| **`CaloGuestKeyQuota`** | `keyHash` (`SHA-256` of `calo-guest-*`), `rpmLimit`, `rpmTimestamps[]`, `tpmLimit` `[PROP-03b]`, `tpmLedger[]` `[PROP-03b]`, `dailyLimit`, `dailyUsed`, `dayUtc` (`YYYY-MM-DD`) | Raw guest key is masked in traces (`calo-guest-xxxx...`); zero user PII. |
| **`CaloLaneHealth`** `[PROP-03b]` | `laneId`, `state` (`CLOSED\|OPEN_COOLDOWN\|HALF_OPEN`), `consecutiveErrors`, `windowStartMs`, `cooldownUntilMs`, `lastSuccessAt` | Trips to `OPEN_COOLDOWN` (`45s`) after 3 consecutive upstream `429`/`5xx` errors within `60s`. |
| **`CaloRoutingTrace`** | `id`, `timestamp`, `alias`, `upstreamModel` (strictly internal `moeLaneId`), `mode` (`moe-live\|moe-preview`), `failover`, `status` (`200\|429\|502`), `latencyMs`, `estimatedTokens`, `keyPrefix` | Rolling in-memory cap (`25`). `[HARDENING]`: Drop `promptPreview` in production public traces so visitor prompts are never visible to other visitors! |

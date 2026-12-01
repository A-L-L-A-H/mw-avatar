# AVATAR — ENTITY RELATIONSHIP DIAGRAMS (ERD)

**Date**: 2026-12-01  
**Scope**: Complete visual entity relationships across (1) Cloud Workshop Operations (Firestore), (2) Local Edge Network & ISP Billing (`RADAR` + `E-ISP`), and (3) Hosted Public MoE Gateway (`CALO`).

---

## 1. Cloud Workshop Operations ERD (Firestore Enterprise)

```mermaid
erDiagram
    ADMIN_PROFILE {
        string uid PK "docId == uid"
        string email
        string displayName
        string role "owner | admin"
        boolean active
        timestamp createdAt
        timestamp updatedAt
    }

    INQUIRY {
        string id PK "inq_..."
        string referenceCode UK "AVT-XXXXXX"
        string name "PII"
        string email "PII"
        string organization
        string category "contact|project_proposal|collaboration|partnership|general"
        string topic
        string projectScope
        string budgetRange
        string timeline
        string message "PII"
        string locale "en | id"
        string status "new..archived"
        string priority "low..urgent"
        string assignedTo
        timestamp createdAt
        timestamp updatedAt
    }

    INQUIRY_NOTE {
        string id PK "note_..."
        string inquiryId FK "parent subcollection"
        string kind "internal_note|follow_up|status_change"
        string content
        string dueDate
        boolean completed
        string authorUid FK
        string authorEmail
        timestamp createdAt
        timestamp updatedAt
    }

    INQUIRY_PUBLIC_STATUS {
        string lookupHash PK "SHA256(ref:token) [PROP-01]"
        string referenceCode
        string statusLabel "Sanitized public label (Zero PII)"
        timestamp updatedAt
    }

    INQUIRY_CONVERSION_LOCK {
        string inquiryId PK "1:1 idempotency lock [PROP-04a]"
        string projectId FK
        string projectCode
        string convertedByUid FK
        timestamp createdAt
    }

    PROJECT {
        string id PK "prj_..."
        string code UK "PRJ-XXXX"
        string title
        string clientName
        string summary
        string discipline "connect|host|build|run|radar|e-isp|calo|mixed"
        string status "planning|active|on_hold|completed|archived"
        string priority "low..urgent"
        string ownerName
        string ownerUid FK
        string sourceInquiryId FK "nullable / empty string"
        string targetDate
        timestamp createdAt
        timestamp updatedAt
    }

    PROJECT_TASK {
        string id PK "tsk_..."
        string projectId FK "parent subcollection"
        string kind "task | milestone"
        string title
        string description
        string status "todo|in_progress|review|done|blocked"
        string priority "low..urgent"
        string assignee
        string dueDate
        string ownerUid FK
        timestamp createdAt
        timestamp updatedAt
    }

    PROJECT_ACTIVITY {
        string id PK "act_... (append-only)"
        string projectId FK "parent subcollection"
        string message
        string authorUid FK
        string authorEmail
        timestamp createdAt
    }

    INQUIRY ||--o{ INQUIRY_NOTE : "contains (subcollection)"
    INQUIRY ||--o| INQUIRY_PUBLIC_STATUS : "projects zero-PII shadow"
    INQUIRY ||--o| INQUIRY_CONVERSION_LOCK : "guarded 1:1 conversion"
    INQUIRY_CONVERSION_LOCK |o--|| PROJECT : "links atomically"
    ADMIN_PROFILE ||--o{ INQUIRY_NOTE : "authors (authorUid)"
    ADMIN_PROFILE ||--o{ PROJECT : "owns (ownerUid)"
    ADMIN_PROFILE ||--o{ PROJECT_TASK : "creates (ownerUid)"
    ADMIN_PROFILE ||--o{ PROJECT_ACTIVITY : "logs (authorUid)"
    PROJECT ||--o{ PROJECT_TASK : "contains (subcollection)"
    PROJECT ||--o{ PROJECT_ACTIVITY : "records (subcollection)"
```

---

## 2. Local Edge Daemons ERD (`RADAR` × `E-ISP` — Private Operator LAN)

```mermaid
erDiagram
    RADAR_ROUTER_PROFILE {
        string id PK
        string name
        string vendor "mikrotik"
        string host
        string protocol "http | https"
        int port
        string username
        string passwordEnvVar "Env var name only"
        int pollIntervalSec
        boolean enabled
        boolean lastCheckOk
    }

    RADAR_DEVICE {
        string id PK
        string ip
        string mac
        string hostname
        string label
        string owner
        string group
        string interface
        int64 rxBytes
        int64 txBytes
        int queryCount
        string topCategory
        timestamp lastSeen
        string routerSource
    }

    RADAR_OBSERVATION {
        string id PK
        timestamp timestamp
        string sourceIp
        string deviceId FK
        string domain "Normalized DNS/SNI only"
        string category
        string matchedRule
        string protocol
        int port
        int64 rxBytes
        int64 txBytes
        string signalType "dns|connection|dhcp|mikrotik-syslog"
        string router
    }

    EISP_ROUTER_NODE {
        string id PK
        string name
        string host
        string mode "pppoe|hotspot|hybrid"
        int discovered
        int mapped
        boolean online
        string lastSyncAt
    }

    EISP_BILLING_PLAN {
        string id PK
        string name
        string profile "RouterOS active profile"
        string isolateProfile "RouterOS isolir profile"
        int64 priceIdr "Integer Rupiah"
        string bandwidth
    }

    EISP_SUBSCRIBER {
        string id PK
        string name
        string username "PPPoE/Hotspot user"
        string accessType "pppoe|hotspot|dhcp"
        string routerId FK
        string planId FK
        string ip
        string mac
        int dueDay
        string phone
        string status "ACTIVE | ISOLATED"
    }

    EISP_INVOICE {
        string id PK
        string subscriberId FK
        string routerId FK
        string period "YYYY-MM (unique w/ subscriberId)"
        int64 amountIdr
        string dueDate
        string status "UNPAID|OVERDUE|PAID"
        string paymentMethod "QRIS|CASH|TRANSFER [PROP-05]"
        int64 mdrFeeIdr "[PROP-05]"
        int64 netAmountIdr "[PROP-05]"
        string collectedBy "[PROP-05 technician]"
        string cashSettledAt "[PROP-05 cashier verify]"
        string paidAt
        string qrisRef
    }

    EISP_QRIS_SESSION {
        string refId PK
        string invoiceId FK
        string subscriberId FK
        string merchantName
        int64 amountIdr
        string payload "EMVCo CRC16-CCITT"
        string status "PENDING|PAID|FAILED|EXPIRED"
        string createdAt
        string expiresAt
        string resolvedAt
    }

    EISP_EXECUTION_JOB {
        string id PK
        string routerId FK
        string subscriberId FK
        string action "ISOLATE|RESTORE|SYNC_PROFILE"
        string trigger "MANUAL|AUTO_QRIS|CASH|BATCH_OVERDUE"
        string command "Sanitized RouterOS cmd"
        string rollbackCommand "[PROP-05]"
        string batchSnapshotHash "[PROP-05]"
        string status "QUEUED|EXECUTED|FAILED"
        string createdAt
        string executedAt
    }

    RADAR_ROUTER_PROFILE ||--o{ RADAR_DEVICE : "discovers on LAN"
    RADAR_DEVICE ||--o{ RADAR_OBSERVATION : "emits metadata (cap 2000)"
    RADAR_DEVICE ||..o{ EISP_SUBSCRIBER : "synced via LAN HTTP pull"
    EISP_ROUTER_NODE ||--o{ EISP_SUBSCRIBER : "serves"
    EISP_BILLING_PLAN ||--o{ EISP_SUBSCRIBER : "prices"
    EISP_SUBSCRIBER ||--o{ EISP_INVOICE : "billed per YYYY-MM"
    EISP_INVOICE ||--o{ EISP_QRIS_SESSION : "generates EMVCo QRIS"
    EISP_SUBSCRIBER ||--o{ EISP_EXECUTION_JOB : "targets RouterOS action"
    EISP_ROUTER_NODE ||--o{ EISP_EXECUTION_JOB : "executes on"
```

---

## 3. CALO Hosted Public MoE Gateway State ERD

```mermaid
erDiagram
    CALO_MODEL_ALIAS {
        string id PK "calo-kilat|dukun-kode|..."
        string moeLaneId "Internal primary lane ID"
        string moeFallbackLaneId "Internal fallback lane ID"
        string specialty "Public persona description"
        boolean streamingSupported "true [PROP-03b]"
    }

    CALO_GUEST_KEY_QUOTA {
        string keyHash PK "SHA256(calo-guest-*)"
        int rpmLimit
        int tpmLimit "[PROP-03b]"
        int dailyLimit
        int dailyUsed
        string dayUtc "YYYY-MM-DD"
        timestamp updatedAt
    }

    CALO_LANE_HEALTH {
        string laneId PK "moe-express-01|moe-reasoning-02"
        string state "CLOSED|OPEN_COOLDOWN|HALF_OPEN"
        int consecutiveErrors
        timestamp cooldownUntil
        timestamp lastSuccessAt
    }

    CALO_ROUTING_TRACE {
        string id PK "calo-tr-XXXX (rolling 25 in-mem)"
        string aliasId FK
        string laneId FK "Zero external vendor names"
        string mode "moe-live | moe-preview"
        boolean failover
        int status "200 | 429 | 502"
        int latencyMs
        int estimatedTokens
        string keyPrefix "Masked prefix only"
        timestamp timestamp
    }

    CALO_MODEL_ALIAS ||--o{ CALO_ROUTING_TRACE : "routed by"
    CALO_LANE_HEALTH ||--o{ CALO_ROUTING_TRACE : "executed on"
    CALO_GUEST_KEY_QUOTA ||--o{ CALO_ROUTING_TRACE : "metered against"
```

---

## 4. Relationship Cardinality & Cascade Summary

| Parent → Child | Cardinality | Enforcement Layer | Delete Behavior |
| :--- | :---: | :--- | :--- |
| `Inquiry` → `InquiryNote` | `1 : N` | Firestore Subcollection + `exists()` Rule | Atomic `writeBatch` cascade delete (`firebase/index.ts:185`) |
| `Inquiry` → `InquiryPublicStatus` | `1 : 0..1` | Firestore `writeBatch` (`PROP-01`) | Deleted in same batch when parent `Inquiry` is deleted |
| `Inquiry` → `Project` (via `InquiryConversionLock`) | `1 : 0..1` | Firestore Lock Doc + `writeBatch` (`PROP-04a`) | Deleting Inquiry NEVER deletes an active Project; `sourceInquiryId` kept for audit |
| `Project` → `ProjectTask` | `1 : N` | Firestore Subcollection + `exists()` Rule | Batch delete tasks before deleting draft project |
| `Project` → `ProjectActivity` | `1 : N` | Firestore Subcollection (Append-Only) | Retained with project; `allow update: if false` |
| `Subscriber` → `Invoice` | `1 : N` | Unique `(subscriberId, period)` check in Go/TS | Financial history never hard-deleted |
| `Invoice` → `QrisSession` | `1 : N` | Multiple expired attempts allowed; max 1 `PAID` | Terminal lock once `Invoice.status == 'PAID'` |

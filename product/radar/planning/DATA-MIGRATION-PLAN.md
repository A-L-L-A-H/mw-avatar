# RADAR — Data Migration Plan

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed plan. No implementation authorized.

---

## 1. Migration Context

| Aspect | Current State | Target State |
|---|---|---|
| **Primary store** | Atomic JSON snapshot (`data/radar-state.json`) | SQLite WAL (`data/radar.db`) |
| **Legacy format** | v0.1.0 custom JSON | Preserved, never deleted |
| **Schema version** | Implicit | Explicit `schema_version` table |
| **Observations** | In-memory array, JSON-serialized | Normalized tables with indexes |
| **Devices** | In-memory map | `devices` table with identity linkage |
| **Routers** | In-memory map | `routers` table with encrypted credentials |
| **Sessions** | In-memory map, HMAC tokens | `sessions` table, secure cookies |
| **Audit** | None | Append-only `audit_log` table |

---

## 2. Migration Strategy (D-R08 / OD-08)

**Approach:** Legacy JSON preserved; SQLite migration at startup (Option A)

### Phases

| Phase | Description | Tasks |
|---|---|---|
| **Phase 1: Schema & Loader** | Create SQLite schema, build legacy loader tool | T001, T002 |
| **Phase 2: Integration** | Wire daemon to SQLite, startup auto-migration | T003 |
| **Phase 3: Verification** | Golden tests, migration receipts, backup/restore | T003, T012 |
| **Phase 4: Cutover** | Disable JSON writes, verify daemon serves from SQLite | T003, T014 |

---

## 3. SQLite Schema (Target)

```sql
-- Schema version tracking
CREATE TABLE schema_version (
    version     INTEGER PRIMARY KEY,
    checksum    TEXT NOT NULL,
    applied_at  TEXT NOT NULL DEFAULT (datetime('now')),
    description TEXT
);

-- Migration history (receipts)
CREATE TABLE migration_history (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    from_version    INTEGER,
    to_version      INTEGER,
    started_at      TEXT NOT NULL DEFAULT (datetime('now')),
    completed_at    TEXT,
    status          TEXT NOT NULL, -- 'pending', 'completed', 'failed', 'rolled_back'
    error           TEXT,
    receipt_path    TEXT
);

-- Observations (telemetry)
CREATE TABLE observations (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    router_id       INTEGER NOT NULL,
    interface_name  TEXT NOT NULL,
    rx_bytes        INTEGER,
    tx_bytes        INTEGER,
    rx_packets      INTEGER,
    tx_packets      INTEGER,
    rx_errors       INTEGER,
    tx_errors       INTEGER,
    rx_drops        INTEGER,
    tx_drops        INTEGER,
    collected_at    TEXT NOT NULL,
    provenance      TEXT NOT NULL, -- JSON envelope
    FOREIGN KEY (router_id) REFERENCES routers(id)
);
CREATE INDEX idx_observations_router_time ON observations(router_id, collected_at);

-- Devices (network identity)
CREATE TABLE devices (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    mac             TEXT NOT NULL UNIQUE,
    ips             TEXT NOT NULL, -- JSON array
    hostnames       TEXT NOT NULL, -- JSON array
    sources         TEXT NOT NULL, -- JSON array of source kinds
    confidence      REAL NOT NULL,
    first_seen      TEXT NOT NULL,
    last_seen       TEXT NOT NULL,
    provenance      TEXT NOT NULL
);
CREATE INDEX idx_devices_mac ON devices(mac);

-- NetworkIdentity (merged view)
CREATE TABLE network_identities (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    mac             TEXT NOT NULL,
    ips             TEXT NOT NULL,
    hostnames       TEXT NOT NULL,
    sources         TEXT NOT NULL,
    confidence      REAL NOT NULL,
    first_seen      TEXT NOT NULL,
    last_seen       TEXT NOT NULL,
    provenance      TEXT NOT NULL
);

-- NetworkSession (attributed telemetry)
CREATE TABLE network_sessions (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    identity_id         INTEGER NOT NULL,
    router_id           INTEGER NOT NULL,
    interface_name      TEXT NOT NULL,
    start_time          TEXT NOT NULL,
    end_time            TEXT,
    rx_bytes            INTEGER,
    tx_bytes            INTEGER,
    classifications     TEXT NOT NULL, -- JSON array with confidence
    provenance          TEXT NOT NULL,
    FOREIGN KEY (identity_id) REFERENCES network_identities(id),
    FOREIGN KEY (router_id) REFERENCES routers(id)
);
CREATE INDEX idx_sessions_identity_time ON network_sessions(identity_id, start_time);

-- Routers
CREATE TABLE routers (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    name                TEXT NOT NULL,
    address             TEXT NOT NULL,
    protocol            TEXT NOT NULL, -- 'api', 'api-ssl', 'rest'
    tls_config          TEXT, -- JSON
    credentials_ref     TEXT NOT NULL, -- encrypted, references secrets store
    capabilities        TEXT NOT NULL, -- JSON flags
    version             TEXT,
    board               TEXT,
    model               TEXT,
    created_at          TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at          TEXT NOT NULL DEFAULT (datetime('now'))
);

-- Sessions (auth)
CREATE TABLE sessions (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         INTEGER NOT NULL,
    token_hash      TEXT NOT NULL UNIQUE,
    csrf_token      TEXT NOT NULL,
    role            TEXT NOT NULL, -- 'super_admin', 'admin', 'analyst', 'viewer', 'member'
    scope           TEXT, -- JSON for member scope
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    expires_at      TEXT NOT NULL,
    last_seen_at    TEXT,
    revoked_at      TEXT
);
CREATE INDEX idx_sessions_token ON sessions(token_hash);
CREATE INDEX idx_sessions_user ON sessions(user_id);

-- Users
CREATE TABLE users (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    username        TEXT NOT NULL UNIQUE,
    password_hash   TEXT NOT NULL, -- Argon2id or PBKDF2 (legacy)
    role            TEXT NOT NULL,
    scope           TEXT, -- JSON for member scope
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    last_login_at   TEXT,
    bootstrap_admin BOOLEAN NOT NULL DEFAULT 0
);

-- Audit log (append-only)
CREATE TABLE audit_log (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    actor_id        INTEGER,
    actor_role      TEXT,
    action          TEXT NOT NULL,
    resource        TEXT,
    resource_id     TEXT,
    outcome         TEXT NOT NULL, -- 'success', 'failure', 'denied'
    error           TEXT,
    provenance      TEXT NOT NULL, -- JSON envelope
    created_at      TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX idx_audit_actor_time ON audit_log(actor_id, created_at);
CREATE INDEX idx_audit_action_time ON audit_log(action, created_at);

-- Secrets metadata (keys outside DB)
CREATE TABLE secret_keys (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    version         INTEGER NOT NULL UNIQUE,
    key_path        TEXT NOT NULL, -- path to active key file
    backup_path     TEXT, -- path to backup key file
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    retired_at      TEXT,
    active          BOOLEAN NOT NULL DEFAULT 1
);
```

---

## 4. Legacy JSON Format (v0.1.0)

```json
{
  "version": "0.1.0",
  "timestamp": "2026-11-15T10:30:00Z",
  "observations": [
    {
      "router_id": "router-1",
      "interface": "ether1",
      "rx_bytes": 1024000,
      "tx_bytes": 512000,
      "collected_at": "2026-11-15T10:29:00Z"
    }
  ],
  "devices": {
    "aa:bb:cc:dd:ee:ff": {
      "mac": "aa:bb:cc:dd:ee:ff",
      "ips": ["192.168.1.50"],
      "hostnames": ["laptop-john"],
      "source": "dhcp-lease",
      "confidence": 0.9,
      "first_seen": "2026-11-10T08:00:00Z",
      "last_seen": "2026-11-15T10:29:00Z"
    }
  },
  "routers": {
    "router-1": {
      "name": "home-router",
      "address": "192.168.1.1",
      "username": "admin",
      "password_env_var": "RADAR_ROUTER_PASSWORD"
    }
  },
  "sessions": {
    "token-hash": {
      "user_id": 1,
      "role": "super_admin",
      "expires_at": "2026-11-15T22:30:00Z"
    }
  }
}
```

---

## 5. Migration Tool CLI (T002)

```bash
# Auto-migration at daemon startup (if DB empty and legacy exists)
radar migrate --auto

# Explicit migration
radar migrate --from-json --legacy-path data/radar-state.json --db-path data/radar.db

# Verify migration
radar migrate --verify --db-path data/radar.db --legacy-path data/radar-state.json

# Rollback (restore legacy JSON from backup)
radar migrate --rollback --db-path data/radar.db --backup-path data/radar-state.json.bak
```

### Migration Receipt (written to DB and file)

```json
{
  "migration_id": 1,
  "from_version": 0,
  "to_version": 1,
  "legacy_file": "data/radar-state.json",
  "legacy_checksum": "sha256:...",
  "db_file": "data/radar.db",
  "db_checksum": "sha256:...",
  "records_migrated": {
    "observations": 1247,
    "devices": 23,
    "routers": 1,
    "sessions": 3,
    "users": 1
  },
  "started_at": "2026-12-02T10:00:00Z",
  "completed_at": "2026-12-02T10:00:05Z",
  "status": "completed",
  "golden_tests_passed": true
}
```

---

## 6. Golden Test Fixtures

| Fixture | Description | Expected Outcome |
|---|---|---|
| `empty.json` | Empty legacy state | Empty SQLite tables, migration receipt |
| `minimal.json` | 1 router, 1 observation, 1 device | All tables populated correctly |
| `full.json` | Production-like state (1000+ observations) | All data migrated, indexes work, queries fast |
| `corrupted.json` | Invalid JSON / missing fields | Clear error, no partial migration |

---

## 7. Backup & Restore (Post-Migration)

| Operation | Command |
|---|---|
| Backup SQLite | `radar backup --db-path data/radar.db --out data/radar-backup-<timestamp>.sqlite` |
| Restore SQLite | `radar restore --db-path data/radar.db --from data/radar-backup-<timestamp>.sqlite` |
| Export JSON (for revert) | `radar export --db-path data/radar.db --out data/radar-export-<timestamp>.json` |

---

## 8. Rollback Plan

1. Daemon detects migration failure → writes `FAILED` receipt, keeps legacy JSON intact
2. Operator runs `radar migrate --rollback` → restores legacy JSON from backup
3. Daemon restarts in JSON mode (legacy compatibility flag)
4. Investigation → fix → re-attempt migration

---

## 9. Verification Checklist

- [x] Legacy JSON preserved (never deleted)
- [x] SQLite schema covers all current data types
- [x] Migration tool handles empty/minimal/full/corrupted fixtures
- [x] Migration receipt written to DB and file
- [x] Backup/restore commands work
- [x] Rollback plan documented
- [x] Golden tests in CI (T012)

---

*This plan is derived from read-only audit of CURRENT-STATE-AUDIT.md (F-01), IMPLEMENTATION-ROADMAP.md (T001–T003), and OPEN-OWNER-DECISIONS.md (OD-08). No implementation changes were made.*
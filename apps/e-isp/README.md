# AVATAR E-ISP (`apps/e-isp`)

Standalone portable ISP & RT/RW Net billing engine written in zero-dependency Go (stdlib only).

**Architecture Boundary:**
- `apps/radar` (`127.0.0.1:8787`) = **Mata Router** (MikroTik discovery, DNS/DHCP/PPPoE telemetry, analytics).
- `apps/e-isp` (`127.0.0.1:8788`) = **Kasir & Eksekutor Portabel** (consumes router discovery from RADAR via HTTP or offline JSON file, issues monthly bills & EMVCo QRIS with CRC16-CCITT, auto-restores isolated lines on payment, and exports sanitized RouterOS v7 `.rsc` execution packs).

## Quick Start

```bash
# 1. Run RADAR daemon (router reader)
npm run radar:serve

# 2. Run E-ISP standalone billing daemon (pairs with RADAR)
npm run eisp:serve

# 3. Or execute one-shot CLI operations anytime from a laptop / mini PC / STB
cd apps/e-isp
go run ./cmd/eisp sync --radar http://127.0.0.1:8787 --data ./data/eisp-ledger.json
go run ./cmd/eisp bill --data ./data/eisp-ledger.json
# Set EISP_NOTIFICATION_TOKEN_KEY to a secret of at least 32 bytes first
go run ./cmd/eisp scheduler --data ./data/eisp-ledger.json
go run ./cmd/eisp isolate-overdue --dry-run --data ./data/eisp-ledger.json
go run ./cmd/eisp script --data ./data/eisp-ledger.json
```

## HTTP API Endpoints (`v0.2.0`)

- `GET  /api/v1/health` — Daemon health & RADAR target status
- `GET  /api/v1/eisp/overview` — Full ledger snapshot (including MDR, Net Revenue, QRIS/Cash/Unsettled breakdown)
- `POST /api/v1/eisp/sync` — Pull router discovery from RADAR
- `POST /api/v1/eisp/invoices/generate` — Issue monthly billing cycle invoices
- `POST /api/v1/eisp/qris` — Create / resolve EMVCo QRIS sessions (`AUTO_QRIS` restore + 0.70% MDR + `409 DUPLICATE_PAYMENT_CONFLICT`)
- `POST /api/v1/eisp/cash/pay` — Record offline technician cash collection (`AUTO_CASH` restore + `409 DUPLICATE_PAYMENT_CONFLICT`)
- `POST /api/v1/eisp/cash/settle` — Idempotent technician cash settlement (`SET-YYYYMMDD-NNN`)
- `POST /api/v1/eisp/execute` — Single actions, `preview-isolate-overdue` (dry-run + `rollback-restore.rsc`), `isolate-overdue` (with `confirmBatchToken` -> `409 STALE_BATCH_SNAPSHOT` guard), and `run-queue`
- `POST /api/v1/eisp/scheduler/run` — Generate a billing cycle and return zero-PII overdue reminder tokens; requires `EISP_NOTIFICATION_TOKEN_KEY` (at least 32 bytes) and `EISP_API_TOKEN` when configured
- `GET  /api/v1/eisp/notifications/overdue` — Return zero-PII portal reminder drafts; requires `EISP_NOTIFICATION_TOKEN_KEY` (at least 32 bytes) and `EISP_API_TOKEN` when configured
- `GET  /api/v1/eisp/script` — Export copy-ready RouterOS v7 `.rsc` execution bundle

## Web Bridge Configuration

Set `EISP_API_URL=http://127.0.0.1:8788` in `apps/web` server environment to connect `/api/eisp` directly to your local `apps/e-isp` daemon. When unset or unreachable, the web workbench falls back cleanly to its deterministic portable simulator.

# AVATAR — Unfinished Work, External Blockers & Post-Launch Backlog

**Last Verified**: 2026-12-01  
**Transparency Principle**: No mock, unconfigured service, or blocked deployment is hidden. Every remaining operational action or future enhancement is listed below with its exact blocker and next step.

---

## 1. Environment & Permission Blockers (External to Codebase)

| Item | Current State | Exact Blocker | Required Action |
| --- | --- | --- | --- |
| **Deploy Updated `firestore.rules`** | Rules updated and verified with `npm run rules:lint` (`0` errors) | Container session lacks Cloud IAM permission (`GraphQL errors: The caller does not have permission`) | Project owner (`mohammedrezzafahlevi@gmail.com`) must run `firebase deploy --only firestore:rules` from an authorized CLI/Console session so `/inquiry_status/{lookupHash}`, `/inquiry_conversions/{id}`, `/admins/{uid}`, and `e-isp`/`calo` project disciplines take effect remotely |
| **Live Authenticated Admin Browser Walkthrough** | Auth Gate verified in browser (`0` errors); repository CRUD, RBAC, and anti-lockout verified via `npm run test:db` (9/9) | Headless container has no interactive Google OAuth session cookie for `mohammedrezzafahlevi@gmail.com` | Owner should sign in once at `/id/admin` after deploying `firestore.rules` to verify live Google Auth + `03. Tim & Akses RBAC` tab against remote Firestore |
| **Execute `go test` on Standalone `apps/e-isp` (`v0.2.0`)** | Full Go parity implemented (`ledger.go`, `http.go`, `cmd/eisp/main.go`, `ledger_test.go`) and Next.js HTTP bridge verified via Node loopback contract test | Go compiler toolchain (`go`) is not installed in this web container | Run `npm run eisp:test` on any machine with Go 1.22+ before building the standalone binary |

---

## 2. Optional Environment Configuration (Feature Upgrades When Set)

These features work transparently in preview/simulator/unconfigured mode right now and automatically switch to live mode when their server-side environment variables are provided in deployment:

1. **`GEMINI_API_KEY` (Server-only)** — Upgrades AVATAR CALO from `moe-preview` to `moe-live` real-time MoE streaming inference.
2. **`RADAR_API_URL` + `RADAR_API_TOKEN`** — Connects RADAR Live Workbench to a self-hosted `apps/radar` Go daemon polling real MikroTik routers.
3. **`EISP_API_URL` + `EISP_API_TOKEN`** — Connects E-ISP Workbench to a self-hosted `apps/e-isp` Go daemon for live billing and MikroTik RouterOS execution.
4. **`AVATAR_ALERT_WEBHOOK_URL` + `AVATAR_ALERT_WEBHOOK_SECRET`** — Activates zero-PII webhook alerts on `POST /api/inquiries/notify` (currently reports honest `status: 'unconfigured'`).

---

## 3. Recommended Post-Launch Enhancements (Non-Blocking)

- **Distributed Quota Store for Multi-Replica Deployments**: Current CALO RPM/TPM/Daily limiter and `/api/inquiries` idempotency cache use process memory (ideal for single-instance deployment). If horizontally scaled across multiple serverless/container replicas, swap the in-memory store for Redis/Upstash behind the existing interface.
- **Real PSP QRIS Webhook Adapter**: Swap the E-ISP QRIS simulator (`qris-resolve`) with a production Indonesian PSP webhook verifier (e.g., Midtrans/Xendit/Doku) in `apps/e-isp` when going live with paid ISP billing.
- **Automated CI Workflow**: Run `npm run rules:lint && npm run test:db && npm run test:web && npm run test:ui && npm run lint && npm run build` on pull requests.

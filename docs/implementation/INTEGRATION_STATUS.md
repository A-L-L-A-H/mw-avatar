# AVATAR — Integration Status & Environment Truth Table

**Last Verified**: 2026-12-01  
**Policy**: Every integration is documented with its exact runtime mode, required configuration, fallback behavior, and verified status. No unconfigured integration is portrayed as live.

| Integration | Purpose | Env / Config Source | Current Runtime Status | Fallback / Degraded Behavior |
| --- | --- | --- | --- | --- |
| **Firebase Auth & Cloud Firestore** | Admin Google Sign-In, `/admins/{uid}` RBAC, `/inquiries`, `/inquiry_status/{lookupHash}`, `/inquiry_conversions/{id}`, `/projects` | `/apps/web/firebase-applet-config.json` (DB `ai-studio-mwavatar-9c19adb0-5292-42f8-a848-57ea972a4f5b`) | **Provisioned & Wired** (Client SDK); `firestore.rules` linted locally (`0` errors), **pending owner deploy** | Contact form falls back to email draft / clipboard copy if Firestore is temporarily unreachable |
| **AVATAR CALO MoE Upstream Inference** | Live AI inference behind the 5 CALO MoE specialist aliases | `GEMINI_API_KEY` (server-only env var) | **Transparent `moe-preview` Mode** when `GEMINI_API_KEY` is unset/placeholder; auto-upgrades to `moe-live` when configured | Runs deterministic MoE preview streaming (`X-Calo-Mode: moe-preview`) with real RPM/TPM/Daily limiter, circuit breaker, and SSE framing |
| **AVATAR RADAR Local Go Daemon (`apps/radar`)** | Live MikroTik syslog/DNS/DHCP telemetry bridge | `RADAR_API_URL`, `RADAR_API_TOKEN` (optional, SSRF-validated) | **Offline Go-Compatible Mirror** when unset; bridges automatically to Go daemon when set | Uses isolated per-tab sandbox mirror (`X-Avatar-Sandbox-Session`), transparently labeled `ENGINE: OFFLINE MIRROR (GO-COMPATIBLE)` |
| **AVATAR E-ISP Local Go Daemon (`apps/e-isp`)** | Live ISP billing & MikroTik RouterOS v7 execution bridge | `EISP_API_URL`, `EISP_API_TOKEN` (optional, SSRF-validated) | **Portable Simulator Mode** when unset; bridges automatically to Go daemon when set | Uses isolated per-tab sandbox simulator (`X-Avatar-Sandbox-Session`), transparently labeled `PORTABLE SIMULATOR MODE · ZERO VPS` |
| **Owner Inquiry Alert Webhook** | Real-time zero-PII notification on new public inquiries | `AVATAR_ALERT_WEBHOOK_URL`, `AVATAR_ALERT_WEBHOOK_SECRET` (optional) | **Honest `unconfigured` Mode** when unset | `POST /api/inquiries/notify` returns `{ delivered: false, status: 'unconfigured' }` without failing user submission |
| **QRIS Payment Gateway** | EMVCo CRC16-CCITT checkout & settlement testing | Portable simulator in `eisp-engine.ts` | **Deterministic EMVCo Simulator** | Clearly labeled `Kasir QRIS Simulator` / `QRIS Checkout Simulator`; ready to swap with real PSP adapter via `EISP_API_URL` |

---

## Security & Secret Hygiene Audit

- Zero API keys or private secrets in client bundles (`NEXT_PUBLIC_*` contains only public display email/non-secret metadata).
- Server logs pass through `scrubLogFields()` in `/apps/web/lib/api-kit.ts`, masking `email`, `authorization`, `apiKey`, `token`, `prompt`, `message`, and `secret` fields.
- CALO output passes through `sanitizeCaloOutput()`, enforcing zero third-party AI vendor or upstream model disclosure across JSON responses, SSE streams, headers, and UI.
- SSRF guard (`validateRadarDaemonUrl`) blocks cloud metadata (`169.254.169.254`), link-local, IPv6-mapped IPv4, and `0.0.0.0` targets.

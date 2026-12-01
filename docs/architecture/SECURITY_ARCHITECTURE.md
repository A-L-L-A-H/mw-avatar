# AVATAR — SECURITY & PRIVACY ARCHITECTURE

**Date**: 2026-12-01  
**Security Posture**: *Defense-in-Depth, Least Privilege, Zero-PII Public Surfaces, and Privacy-by-Architecture.*  
*(Note: Zero literal secrets or API keys appear in this document; all secret configurations use placeholder environment variable names only.)*

---

## 1. Trust Boundaries Diagram

```
[ZONE 0: UNTRUSTED PUBLIC INTERNET]
  Visitor Browser · Bots · External OpenAI SDK Clients
       │
       ├──(Boundary A: HTTPS + Security Headers + Rate Limits + Schema Validation)──┐
       ▼                                                                            ▼
[ZONE 1: AVATAR WEB APPLICATION (Next.js Server)]           [ZONE 2: MANAGED FIREBASE BAAS]
  • Route Handlers (/api/inquiries, /api/calo/*)              • Firebase Auth (Google OAuth)
  • Server-Only Secrets (process.env.*)                       • Cloud Firestore Enterprise
  • Zero-Vendor Sanitizer                                     • Eight-Pillar firestore.rules
       │                                                        (Default Deny + RBAC Gate)
       └──(Boundary B: Server-Only TLS Outbound)──▶ [ZONE 3: EXTERNAL UPSTREAM APIs]
                                                      • Upstream Public MoE Capacity
                                                      • Owner Alert Webhook Target

═════════════════════ AIR-GAP / PRIVATE LAN BOUNDARY ═══════════════════════════════

[ZONE 4: OPERATOR PRIVATE LAN (RADAR + E-ISP Go Daemons)]
  • Local PBKDF2-HMAC-SHA256 Superuser Auth (RADAR)
  • Atomic 0600 JSON Files (Zero Cloud Sync)
  • RouterOS v7 REST HTTPS / Syslog (Read-Only RADAR; Human-Gated .rsc E-ISP)
```

---

## 2. STRIDE Threat Model & Concrete Mitigations

| Threat Category | Concrete Attack Vector in AVATAR | Current Status | Required / Verified Mitigation |
| :--- | :--- | :--- | :--- |
| **Spoofing** | Forging admin identity to read `/inquiries` or modify `/projects` | **Mitigated** | `firestore.rules:27-41` requires `request.auth != null`, `email_verified == true`, AND (`isOwnerEmail()` OR `/admins/$(uid).active == true`). |
| **Tampering** | Public visitor forging `status: 'accepted'` or modifying existing inquiry | **Mitigated** | `firestore.rules:188-194` forces `status == 'new'`, `priority == 'medium'`, `assignedTo == ''`, `createdAt == request.time`; updates/deletes require `isAdmin()`. |
| **Tampering (RouterOS)** | Malicious subscriber username containing `; /system reboot` injected into `.rsc` script | **Mitigated** | `E-ISP` command builder strips `;`, `\n`, `\r`, `"`, `$`, `[`, `]` before generating RouterOS commands; unit-tested. |
| **Tampering (CSV)** | Malicious LAN hostname `=HYPERLINK(...)` triggering Excel formula execution in RADAR export | **Mitigated** | `RADAR` CSV exporter neutralizes leading `=`, `+`, `-`, `@` characters. |
| **Repudiation** | Admin modifying/deleting project audit logs or forging `authorUid` | **Mitigated** | `firestore.rules:99,158,297` enforces `authorUid == request.auth.uid` and `allow update: if false` on `/projects/{id}/activity`. |
| **Information Disclosure** | Visitor A sees Visitor B's pasted MikroTik logs (`globalThis` singleton) or CALO `promptPreview` (`calo-server.ts:305`) | **OPEN (P0)** | `PROP-02` moves public RADAR/E-ISP simulators strictly into browser tab state; drop `promptPreview` from shared CALO trace store (`PROP-03a`). |
| **Information Disclosure (Vendor Leak)** | CALO error/header/SSE chunk leaks external AI vendor or upstream model ID | **Partially Mitigated** | Add mandatory zero-vendor response/error sanitizer + automated CI regression tests across JSON, SSE, headers, and `502` errors (`PROP-03b`). |
| **Information Disclosure (Status Lookup)** | Brute-forcing `AVT-XXXXXX` codes to enumerate client inquiries | **Planned (`PROP-01`)** | `/inquiry_status/{lookupHash}` keyed on `SHA-256(ref:token)` + IP rate limit (`10/10m`) + uniform `404` + strictly zero PII fields. |
| **Denial of Service / Quota Abuse** | Calling `POST /api/calo { action: "reset-key" }` to bypass rate limits infinitely | **OPEN (P0)** | **`PROP-03a`**: Permanently delete public `reset-key` endpoint; IP-cap `mint-key` (`3/hr/IP`); enforce RPM + TPM + Daily caps. |
| **SSRF** | Configuring `RADAR_API_URL` or `EISP_API_URL` to cloud metadata (`169.254.169.254`) | **Mitigated** | `validateRadarDaemonUrl` (`apps/web/lib/workshop-utils.ts`) blocks link-local, metadata, `0.0.0.0`, and non-http(s) schemes; keep env-only (never user-supplied URLs!). |
| **Elevation of Privilege** | Admin self-promoting to `owner` or Owner accidentally locking themselves out | **Mitigated + Planned** | `firestore.rules:164-179` limits `/admins/*` writes strictly to `isOwnerEmail()`; `PROP-04b` adds UI + rule anti-lockout guard against owner self-deactivation. |

---

## 3. Role-Based Access Control (RBAC) Matrix

| Resource / Action | Public Visitor | Developer (Guest Key) | Verified Admin (`admin`) | Primary Owner (`owner`) | Local Daemon Operator |
| :--- | :---: | :---: | :---: | :---: | :---: |
| Editorial pages, `/about`, PNG kit | Read | Read | Read | Read | N/A |
| Web Sandboxes (`RADAR` / `E-ISP`) | Local Tab Only | Local Tab Only | Local Tab Only | Local Tab Only | Live LAN Daemon |
| `POST /api/inquiries` & `/inquiries` create | Create (`status=new`) | — | Create | Create | — |
| `GET /api/inquiries/status` (zero-PII) | Read w/ `ref+token` | — | Read | Read | — |
| `/inquiries` read/update/delete & `/notes` | Deny | Deny | Read / Write | Read / Write | Deny |
| `/projects`, `/tasks`, `/activity` | Deny | Deny | Read / Write (`activity` append-only) | Read / Write | Deny |
| `/admins/{uid}` list/create/update/revoke | Deny | Deny | Self `get` only | Full CRUD (anti-lockout) | Deny |
| `/api/calo/v1/chat/completions` | Quota-capped | Quota-capped | Quota-capped | Quota-capped | N/A (Hosted Only) |
| Local `RADAR` & `E-ISP` LAN APIs | Air-gapped | Air-gapped | Air-gapped | Air-gapped | PBKDF2 Superuser / LAN |

---

## 4. Secrets Management & Configuration Policy

- **Zero Hardcoded Secrets**: Never commit API keys, webhook tokens, or router passwords to Git, client bundles, or Markdown docs.
- **Strict Server-Only Prefix Rule**: Private secrets MUST NEVER use `NEXT_PUBLIC_`. All server secrets live exclusively in runtime environment variables declared as empty placeholders in `.env.example`:
  - `GEMINI_API_KEY=` — Server-side only (internal CALO MoE inference capacity; never disclosed in UI or API responses).
  - `AVATAR_ALERT_WEBHOOK_URL=` — Server-side only (Owner inquiry notification webhook).
  - `CALO_KV_URL=` / `CALO_KV_TOKEN=` — Optional server-side persistent quota store for multi-instance deployments.
  - `RADAR_API_URL=` / `EISP_API_URL=` — Optional local-deployment daemon proxy targets (never exposed to public internet deployments).
  - `RADAR_MIKROTIK_PASS=` (or operator-chosen `passwordEnvVar`) — Local host env var on operator's machine; `radar-state.json` stores only the variable *name*.
- **Client-Safe Public Config**: Firebase web SDK config (`firebase-applet-config.json`) contains only public project identifiers; security is enforced strictly by Firebase Auth + `firestore.rules`.

---

## 5. Encryption, Data Minimization & Secure File Handling

1. **Encryption in Transit**: All cloud traffic enforces HTTPS (`Strict-Transport-Security: max-age=63072000`); RouterOS v7 REST API defaults to HTTPS (`protocol: "https"`).
2. **Encryption at Rest**: Cloud Firestore encrypts all data at rest by default (Google-managed AES-256). Local Go daemon state files (`radar-state.json`, `eisp-ledger.json`) are written with strict POSIX `0600` owner-only permissions (`memory.go:496`) inside `0750` directories.
3. **Data Minimization & Privacy Covenant**:
   - **Zero-PII Telemetry (`PROP-07`)**: No cookies, no IP logging, no user prompts, no MikroTik logs in analytics.
   - **RADAR Ethical Wall**: Never decrypts HTTPS or reads chat/URL query parameters.
   - **PII Split Isolation**: Client inquiry PII lives strictly in `/inquiries`; internal admin notes live in `/inquiries/{id}/notes`; public status lookups read strictly from zero-PII `/inquiry_status/{lookupHash}`.
4. **Secure File & Asset Handling**:
   - Static brand PNG assets are build-time vetted files inside `apps/web/public/` (zero untrusted user file uploads).
   - Generated `.rsc`, `.csv`, `.json`, and `.md` exports use strict sanitization and `Content-Disposition: attachment` headers.

---

## 6. Incident Response Dependencies

| Incident Type | Immediate Containment Action | Recovery & Verification |
| :--- | :--- | :--- |
| **Compromised Admin Account** | Owner opens `/admin` Tab 03 (or Firebase Console) → sets `/admins/{uid}.active = false` | Instant revocation on next Firestore request; inspect `/notes` & `/activity` filtered by `authorUid`. |
| **CALO Abuse / Spend Spike** | Lower `CALO_RPM_LIMIT` / `CALO_DAILY_LIMIT` env vars OR rotate `GEMINI_API_KEY` (gracefully degrades to `moe-preview` mode without crashing site) | Audit IP/keyHash abuse pattern; tighten IP mint cap. |
| **Accidental E-ISP Batch Isolir** | Run auto-generated `rollback-restore-YYYYMMDD.rsc` on MikroTik RouterOS | Verify all lines return `ACTIVE` in E-ISP ledger; audit `batchSnapshotHash` log. |
| **Firestore Rule Regression** | Run `npm run rules:lint` → revert `firestore.rules` to last known-good commit → deploy via `DeployRules` | Verify Eight-Pillar unit tests pass before re-enabling write paths. |

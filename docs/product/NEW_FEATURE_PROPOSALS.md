# AVATAR — NEW FEATURE PROPOSALS

**Guiding Principle**: *Build Value, Not Feature Count.* Every proposal below either closes a verified architectural/security vulnerability, unlocks existing built-but-disconnected backend capability, or directly solves a documented operator/client workflow bottleneck.

---

## CATEGORY 1 — CORE & SECURITY-FOUNDATIONAL FEATURES

### PROP-01 · Atomic Server-Backed Inquiry Pipeline & Self-Service Brief Tracker (`AVT-XXXXXX`)
- **Concept**: Move inquiry creation from split client-write to a unified, idempotent server-verified pipeline with instant owner notification webhook and a zero-PII public status lookup page (`/contact/status` or inline tab) using `referenceCode` + 6-char lookup token.
- **Problem Statement**: Currently `/api/inquiries` validates input then hands off to client-side Firestore write (bypassable rate limits, zero admin alerts, zero client confirmation visibility).
- **Target Users & Roles**: Prospective clients (Public Visitor), AVATAR Owner & Admins (`owner`, `admin`).
- **User & Business Value**: Clients know their brief wasn't swallowed by a void; AVATAR stops missing high-intent leads due to manual `/admin` polling.
- **Jobs-to-be-Done**: *"When I submit a weird technical brief to AVATAR, I want immediate proof it reached a human and a way to check its status without sending awkward follow-up emails."*
- **Primary Workflow**: Submit `/contact` → server validates + checks persistent rate limit + idempotency key → writes `/inquiries/{id}` + creates minimal public status shadow `/inquiry_status/{lookupHash}` (no PII, only `referenceCode`, `status`, `updatedAt`) → fires async owner alert webhook (Telegram/Email) → returns `AVT-XXXXXX` + lookup link.
- **Alternate Workflow**: If webhook fails, inquiry still succeeds cleanly; failed webhook logged to retry queue with dead-letter visibility in `/admin`.
- **Functional Requirements**: Idempotency header (`Idempotency-Key`), honeypot + sliding rate limit, zero-PII status projection, webhook dispatcher with timeout (`3s`) and 3x exponential retry.
- **Business Rules & Constraints**: Public status lookup MUST NEVER expose `email`, `name`, `message`, `budgetRange`, or internal notes — only sanitized status (`Received`, `Under Review`, `Proposal Sent`, `Active Project`, `Archived`) and last updated timestamp.
- **Data Entities & Lifecycle**: `Inquiry` (`new → reviewing → qualified → in_discussion → proposal_sent → accepted | rejected → archived`), `InquiryPublicStatus` (created on submit, synced on admin status change, purged/anonymized on delete).
- **API Requirements**: `POST /api/inquiries` (full validated write + webhook dispatch), `GET /api/inquiries/status?ref=AVT-XXXXXX&token=...`.
- **Permissions & Security**: Server-validated write (or Firebase App Check + strict Firestore rules), constant-time token comparison, `429` with `Retry-After` on brute-force lookup attempts.
- **Failure & Edge Cases**: Duplicate double-click submit (handled by idempotency key), invalid/expired lookup token (generic 404 without leaking whether ref exists), webhook outage (non-blocking).
- **Accessibility**: `role="status"` confirmation banner, keyboard-copyable reference code, plain-language status labels paired with `AvatarStatusLabel`.
- **Maintenance Impact**: Low — reuses existing Firestore + single webhook env var (`AVATAR_ALERT_WEBHOOK_URL`).
- **Dependencies & Complexity**: Medium (`@avatar/db`, `firestore.rules`, Firebase Admin SDK or hardened server route).
- **Acceptance Criteria**: Duplicate submits within 5m produce 1 document; owner receives alert within 10s; public status lookup returns 0 PII fields; invalid ref+token returns uniform 404.
- **Success Metrics**: Median time-to-first-admin-triage; inquiry submission success rate (`>= 99%`).
- **Rollout & Rollback**: Feature-flag webhook & public status projection; rollback keeps existing `/contact` client flow intact.

---

### PROP-02 · Session-Isolated Web Sandboxes for RADAR & E-ISP Workbenches
- **Concept**: Replace process-wide `globalThis.__avatarRadarState` and `globalThis.__avatarEispState` singletons with per-session isolated sandbox state (browser `sessionStorage`/client state for simulator mode, reserving server proxy strictly for verified live Go daemons).
- **Problem Statement**: Currently, two concurrent visitors on `/products/radar` or `/products/e-isp` overwrite each other's presets, logs, and QRIS settlements in real time.
- **Target Users & Roles**: Public evaluators, RT/RW Net operators testing presets, demo presenters.
- **User & Business Value**: Reliable, glitch-free live demos without cross-user state corruption; reduces server memory footprint to zero for simulator sessions.
- **Jobs-to-be-Done**: *"When I test my router's MikroTik log snippet or E-ISP QRIS simulator, I don't want someone else's clicks to wipe or expose my test data."*
- **Primary Workflow**: Web workbench checks live Go daemon health (`GET /api/radar?mode=probe`); if `local-mirror`/`portable-simulator`, pure TS engines (`radar-engine.ts`, `eisp-engine.ts`) execute deterministically inside the visitor's browser session with instant reset and zero cross-visitor leakage.
- **Alternate Workflow**: When operator deploys locally with `RADAR_API_URL` / `EISP_API_URL`, API route proxies authenticated requests directly to the local Go daemon.
- **Business Rules**: Raw pasted MikroTik logs in simulator mode NEVER leave the user's browser — strengthening AVATAR's *"nggak kepo privasi"* promise!
- **Data Entities**: Ephemeral browser `RadarSandboxState` and `EispSandboxState` (max 2000 observations / 500 lines), optional JSON export/import.
- **API Requirements**: `/api/radar` & `/api/eisp` return `{ source: 'go-daemon' }` when live daemon is configured, or `{ source: 'client-sandbox' }` hint so UI runs pure TS locally.
- **Permissions & Security**: Eliminates cross-tenant data leakage of pasted MikroTik logs on public web instances.
- **Failure & Edge Cases**: `sessionStorage` quota exceeded (graceful fallback to in-memory React state), daemon offline mid-session (explicit banner offering fallback to sandbox without silent overwrite).
- **Accessibility**: Explicit `AvatarStatusLabel` indicating `MODE: LOCAL SANDBOX` vs `MODE: LIVE GO DAEMON`.
- **Maintenance Impact**: Negative (reduces server state bugs and memory leaks).
- **Dependencies & Complexity**: Low–Medium (pure TS engines already exist and have 100% passing unit tests!).
- **Acceptance Criteria**: Two simultaneous browser sessions mutating RADAR/E-ISP never affect each other; pasted logs in sandbox mode trigger zero outbound network payloads.
- **Success Metrics**: Zero cross-session state bug reports; workbench completion rate.
- **Rollout & Rollback**: Direct swap in `radar-workbench.tsx` & `eisp-workbench.tsx`; trivially revertible.

---

## CATEGORY 2 — INTELLIGENT & GATEWAY HARDENING (`CALO MoE`)

### PROP-03 · CALO Production MoE Hardening: SSE Streaming, Persistent Quota, Circuit Breaker & `reset-key` Removal
- **Concept**: Upgrade `/api/calo/v1/chat/completions` to support true OpenAI-compatible Server-Sent Events (`stream: true`), remove the unauthenticated `reset-key` abuse endpoint, enforce token-aware (`RPM + TPM + Daily`) quotas with persistent backing, and add a 45-second upstream lane cooldown circuit breaker.
- **Problem Statement**: Any script can currently bypass CALO's fair quota via `{ action: "reset-key" }`; streaming SDK clients (`openai.chat.completions.create({ stream: true })`) fail to stream; repeated upstream 429/503 errors cause cascading latency without cooldowns.
- **Target Users & Roles**: Public developers, indie builders, Playground visitors.
- **User & Business Value**: Makes CALO a genuinely usable drop-in OpenAI-compatible public MoE endpoint while protecting AVATAR's hosted inference budget from abuse.
- **Jobs-to-be-Done**: *"When I point my OpenAI SDK or editor plugin to AVATAR CALO, I want streaming responses and automatic failover that behave like a real production gateway."*
- **Primary Workflow**: Client sends `POST /api/calo/v1/chat/completions` with `Authorization: Bearer calo-guest-...` and `stream: true` → quota gate checks RPM/TPM/Daily → router picks healthy primary MoE lane (or bypasses cooled-down lane directly to fallback) → streams `data: {"id":...,"object":"chat.completion.chunk",...}\n\n` ending in `data: [DONE]\n\n` with `X-Calo-Expert-Lane` & rate-limit headers.
- **Alternate Workflow**: Non-streaming (`stream: false`) returns existing JSON format; rate limit returns structured OpenAI `429 rate_limit_error` + `Retry-After`.
- **Business Rules & Constraints**:
  - **Strict Zero Vendor Disclosure**: Streaming chunks, errors, and headers MUST ONLY expose `calo` alias IDs (`calo-kilat`, `dukun-kode`, etc.) and internal lane IDs (`moe-express-01`, `moe-reasoning-02`) — never external AI vendor names.
  - `mint-key` throttled per IP (`3 keys / hour / IP`) to prevent infinite key-farming.
  - `reset-key` endpoint permanently removed from public API.
  - Circuit breaker: 3 consecutive upstream 429/5xx within 60s places primary lane into 45s cooldown, routing directly to fallback lane cleanly.
- **Data Entities**: `CaloGuestKeyQuota` (`keyHash`, `rpmWindow`, `tpmWindow`, `dailyCount`, `dayUtc`), `CaloLaneHealth` (`laneId`, `consecutiveErrors`, `cooldownUntil`).
- **API Requirements**: `POST /api/calo/v1/chat/completions` (add `stream?: boolean`), `GET /api/calo/v1/models` (expose `streaming: true`, `architecture: 'mixture-of-experts'`).
- **Permissions & Security**: Bearer guest key required; prompt length cap enforced; zero secret exposure.
- **Failure & Edge Cases**: Client disconnects mid-stream (abort upstream controller cleanly), upstream stalls mid-stream (emit clean error chunk + close stream without hanging).
- **Accessibility**: Playground renders streaming output in an `aria-live="polite"` region without jittering scroll position when user scrolls up.
- **Maintenance Impact**: Low–Medium; automated circuit breaker reduces manual incident interventions.
- **Dependencies & Complexity**: Medium (`apps/web/lib/calo-server.ts`, `calo-engine.ts`, `calo-playground.tsx`).
- **Acceptance Criteria**: `reset-key` returns `400/410`; OpenAI Node & Python SDKs stream cleanly with `stream: true`; simulated primary outage triggers automatic cooldown failover with zero vendor strings leaked.
- **Success Metrics**: Streaming completion success rate; 429 abuse attempts blocked; P95 time-to-first-token (TTFT).
- **Rollout & Rollback**: Ship `reset-key` removal immediately (P0); roll out SSE streaming behind `stream === true` opt-in parameter so existing non-streaming callers are 100% unaffected.

---

## CATEGORY 3 — OPERATIONAL & ADMIN TOOLING

### PROP-04 · Atomic Inquiry-to-Project Conversion, Admin Team RBAC UI & Discipline Alignment
- **Concept**: Fix the non-atomic inquiry conversion race condition using a single idempotent transaction + automatic audit note, add Tab `03. Team & RBAC` in `/admin` for `owner`-only admin management (already permitted by `firestore.rules:164-180`!), and align project disciplines (`e-isp`, `calo`) across rules, `@avatar/db`, and UI.
- **Problem Statement**: Double-clicking "Convert to Project" creates duplicate projects; onboarding a new admin requires raw Firebase Console JSON editing; projects for E-ISP and CALO cannot be tagged with their true discipline due to `firestore.rules:120` omission.
- **Target Users & Roles**: AVATAR Owner (`owner`), Verified Team Admins (`admin`).
- **User & Business Value**: Zero duplicate projects, 2-minute safe admin onboarding/revocation inside the app, complete audit trail.
- **Jobs-to-be-Done**: *"When I qualify a client inquiry or bring a new engineer onto the workshop, I want one safe click with guaranteed consistency—not manual database surgery."*
- **Primary Workflow (Conversion)**: Admin clicks "Convert to Project" → checks if project with `sourceInquiryId === inquiry.id` already exists (idempotent guard; if exists, opens existing project instead of duplicating) → executes single Firestore `writeBatch`: (1) creates `/projects/{projectId}`, (2) updates `/inquiries/{id}` to `status: 'accepted'`, (3) appends `/inquiries/{id}/notes/{noteId}` (`kind: 'status_change'`, `"Converted to project PRJ-..."`), (4) appends `/projects/{projectId}/activity/{entryId}` (`"Created from inquiry AVT-..."`).
- **Primary Workflow (RBAC Tab)**: Owner opens Tab `03. Team & RBAC` → views active/inactive `/admins` → adds admin by verified UID + email + displayName + role (`admin`) → toggles `active: false` to revoke access instantly without deleting history.
- **Business Rules**: Non-owner admins see Tab 03 as read-only or hidden (`isOwnerEmail()` enforced by `firestore.rules`); Owner cannot deactivate themselves (anti-lockout guard!).
- **Data Entities**: Existing `admins/{uid}`, `inquiries/{id}`, `inquiries/{id}/notes/{noteId}`, `projects/{projectId}`, `projects/{projectId}/activity/{entryId}` — zero new collections needed!
- **Permissions & Security**: `firestore.rules` updated strictly to add `'e-isp'` and `'calo'` to `isValidProject` discipline allowlist; `rules:lint` + `deploy_firebase` required.
- **Failure & Edge Cases**: Partial network failure (Firestore `writeBatch` is all-or-nothing atomic); owner accidental self-demotion (blocked client + rule check).
- **Accessibility**: Confirmation dialog with keyboard focus trap (`Esc` to cancel) before revoking an admin or converting an inquiry.
- **Maintenance Impact**: Eliminates manual Firebase Console maintenance completely.
- **Dependencies & Complexity**: Low–Medium (`packages/db`, `firestore.rules`, `apps/web/components/admin/*`).
- **Acceptance Criteria**: Repeated conversion clicks on the same inquiry produce exactly 1 project; new admin added via UI can log in immediately; toggling `active: false` blocks access on next request.
- **Success Metrics**: Duplicate converted projects = `0`; admin onboarding setup time reduced from manual doc crafting to `< 2 minutes`.
- **Rollout & Rollback**: Deploy updated `firestore.rules` first (additive allowlist), then ship atomic batch & Tab 03 UI.

---

## CATEGORY 4 — FIELD OPERATOR VALUE (`E-ISP` & `RADAR`)

### PROP-05 · E-ISP Hybrid Cash-via-Technician Reconciliation, MDR Transparency & `.rsc` Rollback Bundle
- **Concept**: Extend E-ISP's portable ledger with (1) **Technician Cash Settlement ("Setor Tunai")** with receipt tracking and daily cash-vs-QRIS reconciliation summary, (2) **Optional MDR Fee Pass-Through / Absorption Calculator**, and (3) **Pre-Flight Dry-Run + Auto-Generated `.rsc` Rollback Script** before any batch `isolate-overdue` execution.
- **Problem Statement**: Field research confirms Indonesian RT/RW Net operators lose track of cash collected by field technicians, get surprised by QRIS MDR erosion on Rp50k–Rp100k plans, and fear running batch isolir without an instant undo script if a billing sync error occurs.
- **Target Users & Roles**: RT/RW Net owners, billing cashiers, field technicians.
- **User & Business Value**: Directly solves the #1 real-world cash leakage and operational anxiety in Indonesian community ISPs while keeping E-ISP 100% local and zero-VPS.
- **Jobs-to-be-Done**: *"When 15 customers pay cash to my technician and 20 pay via QRIS on the 20th of the month, I want one clean ledger showing who paid how, net revenue after MDR, and a safe undo script before I touch MikroTik isolir."*
- **Primary Workflow**: Operator records cash payment (`method: 'CASH'`, `collectedBy: 'Teknisi Budi'`, `settledToCashier: false`) → triggers polite WA receipt & auto-restore job → end-of-day Cashier clicks **"Verifikasi Setoran Tunai"** (`settledToCashier: true`, immutable timestamp). Before batch isolir, modal shows exact affected count + downloadable `rollback-restore-YYYYMMDD.rsc` BEFORE unlocking execute button.
- **Business Rules**:
  - An invoice can only transition `UNPAID/OVERDUE → PAID` once (idempotent payment lock preventing double-recording QRIS + Cash).
  - Batch isolir affecting `> 0` active lines requires explicit confirmation gate + automatically generates paired rollback `.rsc`.
- **Data Entities**: Extend `Invoice` (`paymentMethod: 'QRIS' | 'CASH' | 'TRANSFER'`, `mdrFeeIdr`, `netAmountIdr`, `collectedBy`, `cashSettledAt`), `BatchExecutionBundle` (`forwardRsc`, `rollbackRsc`, `affectedSubscriberIds`).
- **API Requirements**: `POST /api/eisp` actions `record-cash-payment`, `settle-technician-cash`, `preview-isolate-overdue` (dry-run returning affected list + rollback script).
- **Failure & Edge Cases**: Customer pays QRIS right after technician takes cash (flag `DUPLICATE_PAYMENT_CONFLICT` notice for credit-to-next-month rather than silently overwriting).
- **Accessibility**: High-contrast `AvatarNotice` warnings (`role="alert"`) and tabular `IDR` reconciliation columns.
- **Maintenance Impact**: Low — pure deterministic Go + TS ledger extensions with unit tests.
- **Dependencies & Complexity**: Medium (`apps/e-isp/internal/eisp/ledger.go`, `apps/web/lib/eisp-engine.ts`, `eisp-workbench.tsx`).
- **Acceptance Criteria**: Cash vs QRIS totals reconcile to exact Rupiah (`collectedGross - mdrFee = netCollected`); batch isolir always produces a valid syntax-tested rollback `.rsc`; double payment raises explicit conflict alert.
- **Success Metrics**: `[HYPOTHESIS-01]` Operator interview validation + simulator dry-run completion rate.
- **Rollout & Rollback**: Backward-compatible optional JSON fields in E-ISP ledger (`omitempty`).

---

### PROP-06 · RADAR RouterOS v7 REST API Pre-Flight Diagnostics & Privacy-Anonymized Report Mode
- **Concept**: Surface RADAR Go's already-implemented Phase-5 operational routes (`/api/v1/routers`, `/api/v1/routers/test`, `/api/v1/environment`) inside the RADAR Workbench with RouterOS v7 REST API presets + add a **Privacy Anonymize Toggle** (`192.168.88.x → [HOST-04]`) when exporting shareable reports for clients or bosses.
- **Problem Statement**: Half of RADAR Go's operational engine (`envmon`, router test, setup status) is invisible in `apps/web`; sharing network usage reports with management currently exposes raw internal LAN IPs and device hostnames.
- **Target Users & Roles**: Network engineers, office IT managers, ISP operators.
- **User & Business Value**: Turns RADAR from a passive log viewer into a complete local router diagnostic bench while making privacy-safe management reporting effortless.
- **Jobs-to-be-Done**: *"Before I deploy RADAR on a client's MikroTik RouterOS v7, I want to verify connectivity safely and export a clean executive report without exposing employee device names."*
- **Primary Workflow**: Connect local RADAR daemon → click **"Test Router Connection"** (RouterOS v7 REST HTTPS or legacy syslog check) → inspect host CPU/RAM/disk environment telemetry (`envmon`) → toggle **"Anonymize Devices"** → export sanitized Markdown/CSV/JSON report.
- **Business Rules**: Router credentials NEVER stored in browser `localStorage` or transmitted to public cloud servers — strictly local loopback/LAN Go daemon only; anonymized reports deterministically hash device labels per export (`DEV-01`, `DEV-02`) preserving category totals.
- **API Requirements**: Expose `/api/radar` proxy actions `router-test` and `environment` strictly when `RADAR_API_URL` points to validated local daemon (with Bearer auth forwarding); add `anonymize=true` flag to `GET /api/radar?report=...`.
- **Failure & Edge Cases**: Daemon requires superuser login (surface clean Bearer auth prompt, never swallow `401`); RouterOS v7 self-signed TLS cert warning (explicit diagnostic guidance).
- **Accessibility**: `AvatarInstrumentBay` chassis with tabular metrics and non-color-only connectivity states (`CONNECTED`, `AUTH REQUIRED`, `OFFLINE`).
- **Maintenance Impact**: Low — Go endpoints already built and unit-tested (`envmon_test.go`, `http_test.go`).
- **Dependencies & Complexity**: Low–Medium (`apps/web/app/api/radar/route.ts`, `radar-engine.ts`, `radar-workbench.tsx`).
- **Acceptance Criteria**: Live Go daemon `environment` & `routers/test` render inside workbench; `anonymize=true` removes 100% of raw IPs, MACs, and owner names from CSV/JSON/MD exports while keeping byte/query sums identical.
- **Success Metrics**: Report export adoption; zero raw IP leaks in anonymized exports (unit-tested).
- **Rollout & Rollback**: Additive query flag & conditional daemon-only panel.

---

## CATEGORY 5 — INSTRUMENTATION & FUTURE / EXPERIMENTAL

### PROP-07 · Privacy-First Product Funnel & Workbench Telemetry (`zero-PII`)
- **Concept**: Add lightweight, cookie-free custom product events (`track()` via Vercel Analytics or self-hosted `/api/telemetry` aggregate counters) measuring activation across workbenches, handbook onboarding completion, PNG pack downloads, and contact conversion — without tracking personal identities or raw user prompts/logs.
- **Problem Statement**: AVATAR currently has zero baseline metrics for activation, feature adoption, or conversion funnels.
- **Target Users & Roles**: AVATAR Product Owner / Engineering.
- **Business Rules**: Strictly aggregate event names + coarse properties (`product: 'radar' | 'e-isp' | 'calo'`, `locale: 'id' | 'en'`, `action: 'preset_loaded' | 'qris_settled' | 'brief_submitted'`). NEVER capture prompt text, MikroTik logs, emails, or IPs.
- **Complexity**: Low. **Rollout**: Immediate P1 foundation to establish 30-day baselines before setting numerical KPI targets.

### PROP-08 · *(Future / Experimental — P3/P4)* Automated E-ISP Payment Gateway Webhook Bridge (QRIS Live Callback Adapter)
- **Concept**: Optional pluggable adapter spec (Duitku / Xendit / Midtrans / Bank Mutasi) allowing local E-ISP daemons behind CGNAT to receive verified QRIS `PAID` webhooks via lightweight outbound polling or encrypted tunnel without opening inbound router ports.
- **Status**: **P4 Future Opportunity** — gated behind `[HYPOTHESIS-01]` validation with real Indonesian RT/RW Net operators first (must confirm which aggregator operators actually use and acceptable MDR fee structures before building).

# AVATAR — PRODUCT PRIORITIZATION & ROADMAP SCORING

**Date**: 2026-12-01  
**Core Philosophy**: *Build Value, Not Feature Count.*  
**Intellectual Honesty Rule**: AVATAR currently lacks custom funnel telemetry (`PROP-07`). Therefore, every Reach and Impact estimate based on market/user assumptions is explicitly tagged **`[HYPOTHESIS]`** with conservative Confidence (`35%–55%`). Verified security fixes, concurrency bug fixes, and architectural debt carry high Confidence (`90%–100%`) because they are directly verified in code.

---

## 1. Transparent Scoring Methodology

We combine **RICE** (for execution efficiency) with a **Weighted Strategic Score** (to ensure security blockers and architectural simplicity are never buried under vanity features):

### A. RICE Formula
$$\text{RICE} = \frac{\text{Reach (1–10)} \times \text{Impact (0.25–3.0)} \times \text{Confidence (0.3–1.0)}}{\text{Effort (person-weeks, 0.25–4.0)}}$$

- **Reach (1–10 relative scale over 90 days)**: `10` = affects every visitor/admin/API caller; `5` = affects a core product segment; `2` = niche/future cohort.
- **Impact**: `3.0` = Critical (closes exploit/data-corruption/blocker), `2.0` = High (core workflow transformation), `1.0` = Medium (clear productivity/trust gain), `0.5` = Low.
- **Confidence**: `0.9–1.0` = Code-verified fact; `0.6–0.8` = Strong secondary evidence; `0.3–0.5` = `[HYPOTHESIS]` awaiting user research validation.
- **Effort**: Realistic solo/lean-team engineering weeks including unit tests, rules lint, and QA.

### B. Weighted Strategic Score (0–100)
- **User / Operator Value**: `30%`
- **Security / Data Integrity Risk Reduction**: `25%`
- **Competitive Differentiation**: `25%`
- **Low Maintenance Simplicity** *(higher = lower ongoing ops burden)*: `20%`

---

## 2. Prioritized Initiative Matrix

| Priority | ID | Initiative | Reach | Impact | Confidence | Effort (wks) | RICE | Strategic Score | Evidence Status |
| :---: | :---: | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| **P0** | **PROP-03a** | **CALO Security Hotfix**: Remove unauthenticated `reset-key` bypass + IP-cap `mint-key` (`3/hr/IP`) | 9 | 3.0 | 1.00 | 0.25 | **108.0** | **92** | `[VERIFIED EXPLOIT]` |
| **P0** | **PROP-02** | **Session-Isolated Web Sandboxes** for RADAR & E-ISP (eliminate shared `globalThis` singleton collisions) | 9 | 2.5 | 0.95 | 0.50 | **42.8** | **88** | `[VERIFIED BUG]` |
| **P0** | **PROP-04a** | **Atomic Inquiry-to-Project Conversion** (`writeBatch` + `sourceInquiryId` guard) + `firestore.rules` discipline alignment (`e-isp`, `calo`) | 6 | 3.0 | 0.95 | 0.50 | **34.2** | **87** | `[VERIFIED BUG]` |
| **P0** | **F-12** | **Consolidate `@avatar/db`** (remove duplicate `apps/web/lib/domain` & `repositories` shims) | 7 | 2.0 | 1.00 | 0.50 | **28.0** | **84** | `[VERIFIED DEBT]` |
| **P1** | **PROP-07** | **Zero-PII Product Funnel & Workbench Telemetry** (establish 30-day real baselines) | 10 | 2.0 | 0.90 | 0.50 | **36.0** | **83** | `[VERIFIED GAP]` |
| **P1** | **PROP-01** | **Atomic Server-Backed Inquiry Pipeline**, Owner Alert Webhook & Zero-PII `AVT-XXXXXX` Status Tracker | 8 `[H]` | 2.0 | 0.70 | 1.00 | **11.2** | **82** | `[VERIFIED GAP + HYPOTHESIS-04]` |
| **P1** | **PROP-03b** | **CALO Production MoE Upgrade**: True OpenAI SSE `stream: true`, TPM+RPM persistent quota, 45s lane cooldown circuit breaker | 8 `[H]` | 2.5 | 0.65 | 1.50 | **8.7** | **85** | `[VERIFIED GAP + HYPOTHESIS-03]` |
| **P1** | **PROP-04b** | **Owner-Only Team & RBAC UI (`Tab 03`)** inside `/admin` with anti-lockout guard | 4 | 2.0 | 0.95 | 0.75 | **10.1** | **78** | `[VERIFIED GAP]` |
| **P2** | **PROP-05** | **E-ISP Field Operator Pack**: Technician Cash Reconciliation ("Setor Tunai"), MDR Calculator & Batch Isolir Dry-Run + `.rsc` Rollback | 6 `[H]` | 2.5 `[H]` | 0.55 | 1.50 | **5.5** | **80** | `[HYPOTHESIS-01]` |
| **P2** | **PROP-06** | **RADAR Go Phase-5 Web Bridge**: RouterOS v7 REST API Pre-Flight Diagnostics (`routers/test`, `envmon`) + Privacy-Anonymized Report Export | 6 `[H]` | 2.0 `[H]` | 0.55 | 1.25 | **5.3** | **76** | `[VERIFIED BACKEND + HYPOTHESIS-02]` |
| **P3** | **EXP-01** | **CALO Guest API Developer Beta** (OpenAI Node/Python SDK cookbook + latency/failover benchmark cohort) | 5 `[H]` | 1.5 `[H]` | 0.45 | 0.50 | **6.8** | **64** | `[HYPOTHESIS-03]` |
| **P4** | **PROP-08** | **E-ISP Live QRIS Payment Aggregator Webhook Bridge** (Duitku/Xendit/Midtrans CGNAT-safe adapter) | 5 `[H]` | 2.5 `[H]` | 0.35 | 3.00 | **1.5** | **58** | `[HYPOTHESIS-01 — GATED]` |

*(Note: `[H]` denotes Reach or Impact inputs derived from unvalidated hypotheses that MUST be re-scored after `USER_RESEARCH_VALIDATION_PLAN.md` interviews and 30-day `PROP-07` telemetry.)*

---

## 3. Priority Tier Definitions & Execution Sequence

### Tier P0 — Blockers, Security & Data Integrity (Execute First — ~1.75 Weeks)
Zero research dependency; every item fixes a confirmed vulnerability, cross-user collision, race condition, or schema drift already present in the repository:
1. **`PROP-03a`**: Permanently delete `action === 'reset-key'` from `apps/web/app/api/calo/route.ts` and IP-throttle `mint-key`.
2. **`PROP-02`**: Move RADAR & E-ISP public web simulators to session-isolated client execution while keeping `/api/radar` & `/api/eisp` cleanly proxied for live Go daemons.
3. **`PROP-04a`**: Convert `admin-shell.tsx` inquiry conversion to a single atomic Firestore `writeBatch` with `sourceInquiryId` idempotency guard + align `firestore.rules:120` to include `'e-isp'` and `'calo'`.
4. **`F-12`**: Delete duplicate `apps/web/lib/domain` and `apps/web/lib/repositories` shims so `@avatar/db` is the single source of truth.

### Tier P1 — High-Value Foundations & Measurement (Weeks 2–4)
Unlocks product observability, stops lead leakage, and makes CALO & `/admin` production-grade:
1. **`PROP-07`**: Ship zero-PII product funnel & workbench telemetry immediately so the 30-day baseline clock starts ticking.
2. **`PROP-01`**: Unify server-validated `/api/inquiries` + owner alert webhook + zero-PII `AVT-XXXXXX` status lookup.
3. **`PROP-03b`**: Ship CALO SSE streaming (`stream: true`), persistent RPM+TPM quota, and 45-second lane cooldown circuit breaker (strictly zero external AI vendor names).
4. **`PROP-04b`**: Build Owner-only `Tab 03 · Team & RBAC` in `/admin` (leveraging existing `firestore.rules:164-180`).

### Tier P2 — Strategic Operator Differentiation (Weeks 5–7 — Gated by Research Signal)
High-leverage differentiators for Indonesian RT/RW Net & IT operators, refined by early interview findings from `USER_RESEARCH_VALIDATION_PLAN.md`:
1. **`PROP-05`**: E-ISP Technician Cash Settlement ("Setor Tunai"), MDR calculator, and 2-phase Batch Isolir Dry-Run + `.rsc` rollback bundle.
2. **`PROP-06`**: Surface RADAR Go's already-implemented Phase-5 `/api/v1/routers/test` & `/api/v1/environment` inside the web workbench + Privacy-Anonymized Report Export (`anonymize=true`).

### Tier P3 — Controlled Experiments (Week 7+)
1. **`EXP-01`**: Run a lightweight 15-developer CALO SDK streaming beta (Node/Python/cURL) to validate drop-in ergonomics and quota ceilings before considering paid/tier models.

### Tier P4 — Future Opportunities (Explicitly Parked Until Validated)
1. **`PROP-08`**: Live QRIS Aggregator Webhook Bridge (CGNAT-safe polling/tunnel adapter). Parked until at least 8/10 interviewed RT/RW Net operators confirm their preferred aggregator and willingness to absorb MDR + adapter setup.

---

## 4. Explicitly Rejected / Deferred Bloat (*"Build Value, Not Feature Count"*)

To protect AVATAR's lean architecture, privacy principles, and zero-template DNA, the following common SaaS/ISP features are **explicitly rejected**:

| Rejected / Deferred Idea | Why It Looks Tempting | Why AVATAR Explicitly Rejects It |
| :--- | :--- | :--- |
| **Cloud Multi-Tenant RADIUS SaaS for E-ISP** | Competitors (MixRadius/Billingvro) sell cloud RADIUS subscriptions. | Destroys AVATAR's core **local-first, zero-VPS, CGNAT-immune** moat and creates massive 24/7 cloud support overhead. |
| **Local Downloadable CALO Binary / Desktop App** | RADAR & E-ISP ship as local Go binaries. | Explicitly violates AVATAR product policy: **CALO is strictly a hosted public MoE AI service** (retire standalone `apps/calo` CLI references). |
| **HTTPS MITM / Deep Packet Inspection (DPI) in RADAR** | Promises deeper traffic inspection. | Directly violates AVATAR's core ethical covenant (*"nggak kepo privasi"*) and introduces severe legal/security liability. |
| **Embedded "Ask AI" Floating Chatbot on Landing Pages** | Generic AI-slop SaaS trend. | Adds noise, undermines editorial Swiss craft, and cannibalizes CALO's focused Playground experience. |
| **Heavy Message Brokers (Kafka/RabbitMQ) or Microservices** | Looks "enterprise" on architecture diagrams. | Unjustified operational burden for a lean workshop; Firestore `writeBatch` + Go mutex/atomic files solve 100% of current needs reliably. |
| **Browser Walled-Garden Forced Isolir Portal** | Legacy ISP pattern. | Verified field failure on modern iOS/Android phones that auto-failover to 4G/5G cellular when Wi-Fi loses internet; WhatsApp-first payment links work regardless of connection state. |

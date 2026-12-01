# AVATAR — PRODUCT OPPORTUNITY DISCOVERY

**Date**: 2026-12-01  
**Evidence Discipline**: Verified market/codebase facts are labeled **`[VERIFIED]`** (with source or file reference). Unvalidated assumptions about user behavior, willingness to pay, or adoption rates are explicitly labeled **`[HYPOTHESIS]`** with concrete validation methods mapped in `USER_RESEARCH_VALIDATION_PLAN.md`.

---

## 1. Competitive & Open-Source Landscape Synthesis

### Domain A — Indonesian RT/RW Net & Mini-ISP Billing (`E-ISP` + `RADAR`)
- **`[VERIFIED]` Competitor Reality** *(Sources: MikHmon, MixRadius, RLRadius, Billingvro, Payreless documentation & operator guides)*:
  - **MikHmon**: Lightweight, runs locally via MikroTik API without mandatory RADIUS server, wildly popular for Hotspot vouchers, **but lacks built-in postpaid monthly billing, structured EMVCo QRIS auto-unisolate, and multi-POP ledger auditability** without fragile third-party add-ons.
  - **MixRadius / RLRadius / Billingvro**: Comprehensive cloud RADIUS + WhatsApp gateway + payment gateway bundles, **but impose recurring per-subscriber/per-router cloud SaaS fees, require stable cloud-to-router connectivity (breaking under CGNAT without extra VPN/CHR tunnels), and create vendor lock-in / migration pain**.
- **`[VERIFIED]` Field Pain Points in Indonesian RT/RW Net Operations**:
  1. **CGNAT / No Dedicated Public IP**: Upstream ISP links often sit behind CGNAT, making cloud-to-MikroTik callbacks unreliable without paid CHR/WireGuard relays.
  2. **Broken Mobile Walled-Garden Isolir Pages**: Smartphones automatically fail over to cellular data when Wi-Fi loses internet, causing local isolir redirect pages to fail silently.
  3. **QRIS MDR & Micro-Margin Erosion**: MDR/gateway admin fees (Rp1.000+ or %) cut sharply into Rp50.000–Rp100.000/month subscriber tiers unless transparently allocated or reconciled.
  4. **Cash-via-Technician Reconciliation Chaos**: Subscribers frequently pay cash to field technicians ("titip bayar") or transfer exact/wrong amounts at midnight, causing ledger mismatch between manual cash books and automated QRIS/router states.
- **AVATAR Structural Advantage**: `RADAR × E-ISP` is **local-first, zero-VPS, CGNAT-immune** (runs inside the operator's own LAN on a laptop/mini-PC/Armbian STB) while generating clean RouterOS `.rsc` bundles and polite WhatsApp billing messages.
- **`[HYPOTHESIS-01]`**: Small-to-mid RT/RW Net operators (30–250 subscribers) will adopt a portable local billing + cash-reconciliation tool faster if it supports **hybrid QRIS + Technician Cash Settlement ("Setor Tunai") + WhatsApp-first payment links** rather than relying on fragile browser walled-garden redirects. *(Validate via 10 operator interviews.)*

---

### Domain B — Local Privacy-Respecting Network Analytics (`RADAR`)
- **`[VERIFIED]` Competitor Reality** *(Sources: MikroTik RouterOS v7 docs, LibreNMS, ntopng)*:
  - **LibreNMS**: Strong SNMP health/interface graphing, but **cannot read DNS/SNI domain activity** and suffers from RouterOS v7 SNMP OID restructuring gaps.
  - **ntopng + nProbe**: Deep DNS/SNI visibility, but **heavy to deploy (typically needs managed switch SPAN/port mirroring + dedicated Linux probe)** and carries high privacy/compliance risk if operators retain raw user browsing histories without anonymization.
  - **MikroTik RouterOS v7 REST API**: Introduces native HTTP/HTTPS JSON endpoints (`/rest/...`), eliminating proprietary binary API port `8728` libraries, while requiring strict `/ip service` subnet lockdown and session limits.
- **AVATAR Structural Advantage**: RADAR is a single zero-dependency Go binary reading only observable DNS/DHCP/SNI metadata with a **hard ethical wall against HTTPS/chat decryption** and built-in RouterOS script generation.
- **`[HYPOTHESIS-02]`**: Office IT leads and RT/RW Net operators will trust and deploy RADAR more readily if it ships **native RouterOS v7 REST API one-click connection testing** (exposing the already-built Go Phase-5 `/api/v1/routers/test` & `/api/v1/environment` endpoints) plus **configurable privacy retention & IP anonymization** for shareable management reports. *(Validate via moderated usability test + MikroTik community feedback.)*

---

### Domain C — Public OpenAI-Compatible MoE AI Gateway (`CALO`)
- **`[VERIFIED]` Industry Patterns** *(Sources: LiteLLM, OpenRouter, Portkey architecture docs)*:
  - Production AI gateways converge on **4 pillars**: (1) **Token-aware rate limiting (RPM + TPM/ITPM/OTPM)** rather than RPM alone; (2) **Cooldown circuit breakers** (30–60s temporary bypass of 429/503 upstream lanes to stop retry storms); (3) **Scoped virtual keys** with clean attribution and non-bypassable caps; (4) **Standard OpenAI SSE streaming (`stream: true`)** for drop-in SDK compatibility.
- **`[VERIFIED]` Codebase Gaps in CALO**:
  - Current `apps/web/app/api/calo/route.ts` allows public `reset-key` bypass; lacks SSE streaming; uses volatile in-memory counters; lacks token-budget (TPM) ceilings and upstream lane cooldowns.
- **`[HYPOTHESIS-03]`**: Indonesian developers and indie builders will integrate CALO into scripts, Cursor/editor tools, and internal prototypes if `/api/calo/v1/chat/completions` supports **true OpenAI SSE streaming (`stream: true`)**, **predictable persistent guest keys**, and **machine-readable routing/quota headers** without needing a credit card. *(Validate via developer beta cohort + API error/usage telemetry.)*

---

### Domain D — AVATAR Workshop Operations & Public-to-Admin Funnel
- **`[VERIFIED]` Codebase & Workflow Friction**:
  1. **Silent Inquiry Drop-Off**: Visitors receive `AVT-XXXXXX` on `/contact` but get zero status visibility afterward; admins receive zero automated notification when a brief arrives.
  2. **Manual Firebase Console Admin Onboarding**: Owner cannot add/revoke team admins inside `/admin` despite `firestore.rules` already supporting `/admins/{uid}` CRUD.
  3. **Race Condition on Project Conversion**: Clicking "Convert to Project" executes two non-atomic client writes with no idempotency lock.
  4. **Shared Workbench State Collision**: Two simultaneous visitors testing RADAR or E-ISP on the web mutate the same server singleton.
  5. **Blind Product Strategy**: Zero custom funnel event tracking exists, so AVATAR cannot currently measure workbench-to-contact conversion or which product drives the highest-quality briefs.
- **`[HYPOTHESIS-04]`**: Adding **instant owner alert webhooks**, **self-service `AVT-XXXXXX` status lookup**, and **1-click atomic inquiry-to-project conversion** will cut admin response time and eliminate missed leads without adding maintenance overhead. *(Validate via 30-day operational telemetry once instrumented.)*

---

## 2. Opportunity Matrix (Problem → Differentiation → Validation)

| ID | Opportunity Area | Core Friction Solved | Differentiating Angle | Status |
| :---: | :--- | :--- | :--- | :--- |
| **OPP-01** | **E-ISP Hybrid Cash + QRIS Reconciliation & Rollback** | Technician cash mismatch, MDR fee confusion, risky batch isolir | Local-first Indonesian RT/RW Net reality (Cash + QRIS + WA receipt + `.rsc` rollback) | `[HYPOTHESIS-01]` |
| **OPP-02** | **RADAR Go Phase-5 Web Bridge & RouterOS v7 REST Mode** | Built Go setup/router-test/envmon endpoints unused in UI; legacy syslog friction | Zero-dependency local binary + RouterOS v7 JSON REST diagnostics + privacy anonymization | `[HYPOTHESIS-02]` |
| **OPP-03** | **CALO Hardened Public MoE Gateway (Streaming + Cooldown + Persistent Quota)** | Public `reset-key` bypass, no SSE `stream: true`, volatile quotas | Honest zero-vendor-leak MoE router with real OpenAI SDK streaming & circuit breaker | `[HYPOTHESIS-03]` |
| **OPP-04** | **Zero-Friction Lead-to-Delivery Pipeline** | Silent inquiry drop-off, non-atomic conversion, manual Firestore Console RBAC | Atomic server-backed intake, instant owner alerts, `AVT-XXXXXX` tracker, in-app RBAC | `[HYPOTHESIS-04]` |
| **OPP-05** | **Session-Isolated Web Workbenches + Privacy-Safe Funnel Analytics** | Multi-visitor singleton collisions + zero activation/conversion baselines | Clean browser-isolated sandboxes + zero-cookie aggregate product telemetry | `[VERIFIED GAP]` |

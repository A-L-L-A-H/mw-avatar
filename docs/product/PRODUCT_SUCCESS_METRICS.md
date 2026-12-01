# AVATAR — PRODUCT SUCCESS METRICS & MEASUREMENT PLAN

**Date**: 2026-12-01  
**Baseline Reality Check (Verified in Code)**:
- `apps/web/app/layout.tsx:129` mounts `@vercel/analytics/next` in production (`NODE_ENV === 'production'`), which captures **only raw pageviews and web vitals**.
- **Zero custom product activation, workbench completion, API funnel, or conversion events exist today.**
- Therefore, **all behavioral baselines are honestly marked `UNMEASURED` until `PROP-07` (Zero-PII Product Funnel Telemetry) runs for a 30-day calibration window**. We intentionally set **zero fabricated numeric growth targets** before real baselines exist; only hard engineering/security invariants carry immediate absolute targets (e.g., `0` duplicate converted projects, `0` vendor strings leaked).

---

## 1. North Star & Outcome Metrics

| Metric | Formula | Event / Data Source | Owner | Baseline Availability | Target Rationale | Caveats |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **Qualified Workshop Briefs / 30d** | `COUNT(inquiries WHERE status IN ('qualified','in_discussion','proposal_sent','accepted'))` | Firestore `/inquiries` | Owner | **MEASURABLE (Firestore)** *(volume currently uncalibrated)* | Establish 30-day baseline after `PROP-01`; target steady quarter-over-quarter lift in *qualified* ratio, not raw spam count. | Never optimize raw inquiry count alone—spam bots inflate raw counts while hurting quality. |
| **Verified Operator Workbench Completions / 30d** | `COUNT(sessions completing >= 1 end-to-end RADAR, E-ISP, or CALO core task)` | `PROP-07` zero-PII events | Product | **`UNMEASURED`** *(blocked on `PROP-07`)* | Establish 30-day baseline first; post-baseline aim for `+15–20%` relative improvement per UX release. | Excludes bot user-agents and internal dev sessions (`NODE_ENV !== 'production'`). |

---

## 2. Activation Metrics

| Metric | Formula | Event / Data Source | Owner | Baseline Availability | Target Rationale | Caveats |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **RADAR First-Value Rate** | `Sessions triggering (preset_loaded OR log_ingested) AND report_exported / Total /products/radar sessions` | `PROP-07` (`radar_action`) | Eng / Product | **`UNMEASURED`** | Establish 30-day baseline after `PROP-02` + `PROP-07`; compare sandbox vs live Go daemon activation separately. | Session-isolated sandboxes (`PROP-02`) must ship first so collisions don't distort activation. |
| **E-ISP First-Value Rate** | `Sessions triggering (qris_settled OR cash_recorded OR isolir_previewed) / Total /products/e-isp sessions` | `PROP-07` (`eisp_action`) | Eng / Product | **`UNMEASURED`** | Establish 30-day baseline after `PROP-02` + `PROP-07`; validate lift after `PROP-05` ships. | Simulator clicks are proxy validation—must pair with real RT/RW Net operator interviews (`HYPOTHESIS-01`). |
| **CALO First-Completion Rate** | `Sessions completing >= 1 HTTP 200 MoE chat completion / Total /products/calo sessions` | `PROP-07` (`calo_completion`) + API status counters | Eng | **`UNMEASURED`** | Establish 30-day baseline; track non-streaming vs SSE `stream: true` split after `PROP-03b`. | Never log prompt text or user content—only boolean success, alias ID, and latency bucket. |
| **About Handbook → Next-Step Progression** | `Sessions clicking a Product Workbench or /contact CTA from /about / Total /about sessions` | `PROP-07` (`about_cta_click`) | Product | **`UNMEASURED`** | Establish 30-day baseline to verify whether the narrative + onboarding + PNG kit drives qualified exploration. | High read time without CTA click can still be healthy for brand/press visitors—pair with scroll/download events. |

---

## 3. Feature Adoption Metrics

| Metric | Formula | Event / Data Source | Owner | Baseline Availability | Target Rationale | Caveats |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **CALO Streaming Adoption (`stream: true`)** | `COUNT(completions WHERE stream=true) / COUNT(all completions)` | `/api/calo/v1/chat/completions` aggregate counter | Eng | **`UNMEASURED`** *(feature not yet shipped)* | Track adoption among external SDK callers vs web Playground after `PROP-03b` ships. | Requires distinguishing web Playground requests from external SDK callers via coarse client header. |
| **RADAR Privacy-Anonymized Export Share** | `COUNT(exports WHERE anonymize=true) / COUNT(all RADAR exports)` | `/api/radar` + client sandbox telemetry | Product | **`UNMEASURED`** *(feature not yet shipped)* | Validates `[HYPOTHESIS-02]` demand for privacy-safe executive reporting once `PROP-06` ships. | Only measures users who export; pair with usability testing. |
| **E-ISP Hybrid Cash Reconciliation Usage** | `COUNT(record-cash-payment + settle-technician-cash events) / COUNT(total payment events)` | `E-ISP` sandbox/daemon telemetry | Product | **`UNMEASURED`** *(feature not yet shipped)* | Validates `[HYPOTHESIS-01]` hybrid cash-vs-QRIS workflow demand after `PROP-05`. | Local offline Go daemon deployments will NOT phone home—validate those via operator interviews. |
| **Brand Asset Kit Download Share** | `Downloads by asset category (Logo / Product Art / Social Kit) / Total /about asset views` | `PROP-07` (`asset_download`) | Brand / Product | **`UNMEASURED`** | Identifies which PNG pack assets deliver real partner/press utility vs dead weight. | Filter duplicate rapid clicks per session. |

---

## 4. Task Success Metrics

| Metric | Formula | Event / Data Source | Owner | Baseline Availability | Target Rationale | Caveats |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **Contact Brief Submission Success Rate** | `Successful 201 /api/inquiries / Total non-bot form submit attempts` | `/api/inquiries` server logs + client error telemetry | Eng | **`UNMEASURED`** | Hard reliability target: **`>= 99%`** for valid non-rate-limited submissions after `PROP-01`. | Exclude honeypot trips and legitimate `400` validation rejections from failure numerator. |
| **Self-Service `AVT-XXXXXX` Lookup Success** | `Valid status lookups returning 200 / Total lookup attempts (excluding brute-force 429)` | `/api/inquiries/status` counter | Eng | **`UNMEASURED`** | Establish 30-day baseline; high 404 rates indicate UX confusion copying the 6-char lookup token. | Uniform `404` on invalid ref/token prevents enumeration—measure UX clarity in usability tests. |
| **E-ISP Dry-Run → Confirmed Safe Isolir Completion** | `Confirmed isolir batches with rollback .rsc downloaded / Total dry-run previews` | `E-ISP` workbench telemetry | Product | **`UNMEASURED`** | Target high rollback download rate (`>= 80%` on live runs) proving operators trust and adopt safety nets. | Aborting a dry-run is *good* behavior when an operator spots someone who shouldn't be isolated! |

---

## 5. Retention & Repeat Utility Metrics

| Metric | Formula | Event / Data Source | Owner | Baseline Availability | Target Rationale | Caveats |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **CALO Active Guest Key 7-Day Return Rate** | `Hashed guest keys active on >= 2 distinct UTC days in 7d / Total newly minted active keys` | `PROP-03b` persistent quota store (keyHash only) | Eng / Product | **`UNMEASURED`** *(in-memory store resets on cold start today)* | Establish 30-day baseline once persistent quota ships; core indicator for `[HYPOTHESIS-03]` developer stickiness. | Cookie-free & zero-PII: tracks only salted hash of guest API key, never personal identity. |
| **Returning Workshop / Docs Visitors** | `Repeat page sessions on /products/* or /about` | `@vercel/analytics/next` | Product | **PARTIAL** *(raw pageviews only, no cohort segmentation)* | Directional reference only; never use raw pageviews alone as a product success KPI. | Privacy-preserving analytics intentionally limits cross-session user tracking. |

---

## 6. Reliability, Security & Correctness Invariants (Hard Targets)

Unlike behavioral KPIs, security and data-integrity invariants do NOT wait for a 30-day baseline—they have strict zero-tolerance targets:

| Metric | Formula | Event / Data Source | Owner | Baseline Availability | Hard Target | Caveats |
| :--- | :--- | :--- | :---: | :---: | :---: | :--- |
| **CALO Unauthenticated Quota Resets** | `COUNT(successful public reset-key mutations)` | Code audit + API route unit tests | Eng | **KNOWN FAILURE TODAY** (`api/calo/route.ts:113`) | **`0`** immediately after `PROP-03a`. | Verified in CI via automated route test expecting `400/410`. |
| **CALO External Vendor String Leaks** | `COUNT(API/SSE/header/error outputs matching forbidden external vendor tokens)` | Automated unit/integration sanitizer test suite | Eng | **VERIFIED (`0` in current JSON)** | **`0`** strictly across JSON, SSE chunks, errors, and headers. | Must include case-insensitive regression tests for every upstream error shape. |
| **Duplicate Projects from Single Inquiry** | `COUNT(projects GROUP BY sourceInquiryId HAVING count > 1)` | Firestore `/projects` integrity check + transaction tests | Eng | **AT RISK TODAY** (`admin-shell.tsx:416`) | **`0`** strictly after `PROP-04a`. | Enforced via atomic `writeBatch` + `sourceInquiryId` guard. |
| **Cross-Visitor Sandbox State Collisions** | `COUNT(session A mutations visible in session B)` | Automated Playwright 2-context test | Eng | **KNOWN FAILURE TODAY** (`globalThis` singletons) | **`0`** strictly after `PROP-02`. | Verified by running 2 parallel browser contexts against `/products/radar` & `/products/e-isp`. |
| **Anonymized RADAR Export PII Leaks** | `COUNT(raw IP/MAC/hostname strings in anonymize=true CSV/JSON/MD)` | Unit tests (`radar-engine.test.ts` + Go tests) | Eng | **`UNBUILT`** | **`0`** strictly after `PROP-06`. | Tested against adversarial hostnames and CSV formula payloads (`=CMD|...`). |
| **CALO MoE Effective Availability (Post-Failover)** | `Successful 200 completions (primary + fallback) / Total valid non-rate-limited requests` | `/api/calo/v1/chat/completions` aggregate metrics | Eng | **`UNMEASURED`** | **`>= 99.0%`** effective completion rate once 45s circuit breaker (`PROP-03b`) ships. | Upstream outages refunded from caller's daily quota. |

---

## 7. Support & Operational Burden Metrics

| Metric | Formula | Event / Data Source | Owner | Baseline Availability | Target Rationale | Caveats |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **Median Time-to-First-Admin-Triage** | `MEDIAN(first_status_change_or_note.createdAt - inquiry.createdAt)` | Firestore `/inquiries` + `/notes` | Owner | **MEASURABLE (Firestore)** *(no alerts today)* | Establish 30-day baseline pre/post `PROP-01` webhook alerts; validates `[HYPOTHESIS-04]`. | Exclude spam/archived-without-reply records or report separately. |
| **Manual Firebase Console Admin Interventions / Month** | `COUNT(admin role additions/revocations done outside /admin UI)` | Operational owner log | Owner | **100% MANUAL TODAY** | **`0`** routine RBAC edits in Firebase Console after `PROP-04b` (`Tab 03`) ships. | Emergency break-glass recovery excluded. |

---

## 8. Automation Success Metrics

| Metric | Formula | Event / Data Source | Owner | Baseline Availability | Target Rationale | Caveats |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **Owner Inquiry Webhook Delivery Rate** | `Webhooks returning 2xx within 3 retries / Total created inquiries` | `PROP-01` webhook dispatcher metadata | Eng | **`UNMEASURED`** | Hard operational target: **`>= 99%`** delivery with `0` blocked inquiry saves when webhook is down. | Must alert in `/admin` whenever dead-letter queue `> 0`. |
| **CALO Circuit Breaker Failover Success Rate** | `Requests succeeding on fallback lane during primary outage/cooldown / Total failover attempts` | `PROP-03b` lane telemetry | Eng | **`UNMEASURED`** | **`>= 95%`** clean failover without exposing external vendor error messages. | Simulated outage toggle (`simulateOutage`) tracked separately from real production incidents. |
| **E-ISP Batch Isolir Stale-Snapshot Aborts** | `COUNT(isolir executions safely aborted because a subscriber paid mid-preview)` | `E-ISP` ledger job log | Product / Eng | **`UNMEASURED`** | Any `> 0` abort represents a prevented customer outage (celebrated safety catch, not a bug!). | Distinguish stale-snapshot aborts from actual RouterOS connection errors. |

---

## 9. Business Outcome Metrics

| Metric | Formula | Event / Data Source | Owner | Baseline Availability | Target Rationale | Caveats |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **Inquiry-to-Accepted-Project Conversion Rate** | `COUNT(inquiries WHERE status='accepted') / COUNT(qualified inquiries)` | Firestore `/inquiries` & `/projects` | Owner | **MEASURABLE (Firestore)** *(small-N early workshop)* | Track rolling 90-day conversion by discipline (`connect`, `host`, `build`, `run`, `radar`, `e-isp`, `calo`, `mixed`) once `PROP-04a` discipline rules align. | Small sample sizes create high percentage volatility—always report absolute counts alongside `%` (e.g., `4 / 12`). |
| **Product-Assisted Lead Attribution** | `Inquiries referencing RADAR, E-ISP, or CALO (or submitted after workbench session) / Total inquiries` | Firestore `/inquiries.topic` + zero-PII session referral flag (`PROP-07`) | Owner / Product | **`UNMEASURED`** | Measures whether interactive workbenches genuinely generate workshop consulting/deployment business. | Keep attribution coarse (e.g., `lastVisitedProduct: 'radar' | 'e-isp' | 'calo' | 'none'`), never invasive cross-site tracking. |

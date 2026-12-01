# AVATAR — USER RESEARCH & VALIDATION PLAN

**Date**: 2026-12-01  
**Objective**: Systematically test every unvalidated product hypothesis (`HYPOTHESIS-01` through `HYPOTHESIS-04`) using lightweight, high-signal evidence before investing engineering weeks into P2–P4 features.  
**Core Rule**: Never ship P2/P4 bets (`PROP-05`, `PROP-06`, `PROP-08`) blindly on internal intuition. Every hypothesis below has an explicit **Validation Method**, **Participant Profile**, **Pass / Iterate / Kill Threshold**, and **Timeline**.

---

## 1. Hypothesis-to-Validation Traceability Matrix

| Hypothesis ID | Unvalidated Assumption | Linked Proposals | Primary Validation Methods | Decision Gate |
| :--- | :--- | :---: | :--- | :--- |
| **`HYPOTHESIS-01`** | Indonesian RT/RW Net operators (30–250 subs) prioritize **hybrid QRIS + Technician Cash Settlement ("Setor Tunai") + WhatsApp-first payment links + `.rsc` rollback** over fragile walled-garden redirects, and need MDR transparency on Rp50k–Rp100k tiers. | `PROP-05`, `PROP-08` | 1. Semi-structured Operator Interviews (`n = 10`)<br>2. Moderated E-ISP Workbench Usability Test (`n = 6`) | **Go on `PROP-05`** if `>= 7/10` confirm cash-reconciliation pain & `>= 5/6` complete dry-run + rollback cleanly.<br>**Gate `PROP-08`** unless `>= 8/10` name a common QRIS aggregator & accept MDR overhead. |
| **`HYPOTHESIS-02`** | Office IT leads & MikroTik operators adopt RADAR faster with **native RouterOS v7 REST API pre-flight diagnostics** and **privacy-anonymized management reports** (`anonymize=true`). | `PROP-06` | 1. Network Engineer Interviews (`n = 6–8`)<br>2. Moderated RADAR Usability Test (`n = 5`)<br>3. `PROP-07` export telemetry | **Go on `PROP-06`** if `>= 5/8` run RouterOS v7+ and cite reporting/privacy or setup friction as a deployment blocker. |
| **`HYPOTHESIS-03`** | Indonesian developers & indie builders will integrate CALO as a drop-in OpenAI-compatible public MoE endpoint if it offers **true SSE `stream: true`**, **predictable persistent guest keys**, and **clean failover headers** without vendor noise. | `PROP-03b`, `EXP-01` | 1. Developer Beta Cohort (`n = 15`, 14 days)<br>2. `PROP-07` + API 7-day key return telemetry<br>3. Post-beta 5-question debrief | **Iterate/Scale** if `>= 5/15` beta devs trigger completions across `>= 2` days and `>= 80%` succeed integrating OpenAI SDK streaming in `< 10 mins`. |
| **`HYPOTHESIS-04`** | Instant owner alert webhooks, self-service `AVT-XXXXXX` status lookup, and 1-click atomic conversion reduce admin response latency and client drop-off anxiety. | `PROP-01`, `PROP-04` | 1. 30-day Operational Telemetry (`PROP-07` + Firestore timestamps)<br>2. Unmoderated Contact & Lookup Task Test (`n = 5`)<br>3. Structured Inquiry Friction Tagging | **Confirm** if median admin triage time drops materially post-webhook and `>= 4/5` test visitors locate their brief status without confusion. |

---

## 2. Method 1 — Semi-Structured Field Interviews (RT/RW Net & MikroTik Operators)

- **Target Participants**:
  - **Segment A (`n = 10`)**: Indonesian RT/RW Net / community ISP owners or billing cashiers managing `30–250` active subscribers on MikroTik (mix of Hotspot + PPPoE, ideally currently using MikHmon, MixRadius, Billingvro, or manual Excel/WhatsApp).
  - **Segment B (`n = 6`)**: Office/school/café IT admins or freelance network engineers managing MikroTik RouterOS v6/v7 routers (`20–200` LAN devices).
- **Recruitment Channels**: Indonesian MikroTik/RT-RW Net Telegram & Facebook operator groups, AVATAR workshop network contacts, local ISP technicians (20–30 min voice/WhatsApp call, Bahasa Indonesia).
- **Non-Leading Interview Script (Focus on Past Behavior, Not Future Promises)**:
  1. *"Ceritakan kejadian terakhir saat tanggal jatuh tempo (misal tanggal 20) — bagian mana yang paling bikin pusing antara cek pembayaran, setoran teknisi, dan isolir di MikroTik?"* (Tests real cash/QRIS/isolir pain vs imagined pain.)
  2. *"Berapa persen pelanggan yang masih bayar tunai / titip teknisi dibanding transfer atau QRIS? Bagaimana cara mencocokkan uangnya sekarang?"* (Quantifies `HYPOTHESIS-01` cash reconciliation need.)
  3. *"Kalau pakai QRIS atau payment gateway, penyedia apa yang dipakai sekarang, dan berapa potongan biaya/MDR yang masih masuk akal untuk paket Rp50rb–Rp100rb?"* (Directly informs `PROP-05` MDR calculator and gates `PROP-08`.)
  4. *"Pernah salah isolir pelanggan atau halaman isolir tidak muncul di HP pelanggan? Bagaimana cara mengatasinya waktu itu?"* (Tests `.rsc` rollback & WhatsApp-first link premise.)
  5. *(Segment B)* *"Router MikroTik yang paling sering ditangani sekarang mayoritas RouterOS v6 atau v7? Kalau atasan/klien minta laporan pemakaian internet kantor, data apa yang boleh dan tidak boleh kelihatan?"* (Directly tests `HYPOTHESIS-02` RouterOS v7 REST + `anonymize=true`.)
- **Output Artifact**: Structured synthesis sheet logging frequency of each verified pain point (`X / 10` operators) — strictly separating observed past workarounds from polite feature compliments.

---

## 3. Method 2 — Moderated Task-Based Usability Testing

- **Participants**: `5–6` participants per major surface (can overlap with interview cohort after completing unbiased discovery questions first).
- **Environment**: Live staging/production URL on both desktop (`1440×900`) and mid-range Android mobile (`390×844` — crucial for Indonesian field operators!).
- **Core Usability Tasks (Think-Aloud Protocol, Zero Hints)**:
  1. **Task U1 (About → Orientation)**: *"Buka halaman `/about`. Dalam 60 detik, jelaskan dengan bahasamu sendiri apa bedanya RADAR, E-ISP, dan CALO, lalu unduh 1 aset logo PNG."*
     - **Pass**: Participant accurately explains all 3 products (including that CALO is a hosted public MoE AI service, not a local app) and downloads PNG without errors.
  2. **Task U2 (E-ISP Cash + Dry-Run Isolir — after `PROP-02` / prototype for `PROP-05`)**: *"Catat pembayaran tunai dari pelanggan lewat Teknisi Budi, cek selisih kas, lalu jalankan simulasi isolir pelanggan menunggak dan siapkan script rollback-nya."*
     - **Pass**: `>= 5/6` complete without accidentally executing unreviewed isolir; understands difference between unsettled technician cash and verified cashier cash.
  3. **Task U3 (RADAR Log Ingest + Anonymized Export — prototype for `PROP-06`)**: *"Masukkan contoh log MikroTik, pastikan tidak ada data yang bocor ke server luar di mode sandbox, lalu ekspor laporan yang sudah disamarkan IP-nya."*
     - **Pass**: `>= 4/5` spot the `MODE: LOCAL SANDBOX` indicator and verify zero raw IPs appear in the exported report.
  4. **Task U4 (CALO Playground + SDK Copy)**: *"Coba tanya ke salah satu spesialis CALO, mint guest key, dan salin snippet untuk dipakai di script kamu."*
     - **Pass**: `>= 4/5` understand rate limits, expert routing, and copy a working snippet in `< 3 minutes`.
  5. **Task U5 (Contact → `AVT-XXXXXX` Status Lookup — post `PROP-01`)**: *"Kirim brief proyek uji coba, catat kode referensi, lalu cek status brief tersebut di halaman status."*
     - **Pass**: `>= 4/5` retrieve status cleanly and confirm no private contact info is exposed publicly.
- **Scoring Rubric**: `0` = Failed/Abandoned, `1` = Succeeded with major confusion/hint, `2` = Succeeded cleanly & independently. Target `>= 80%` score-2 completion before declaring UX production-ready.

---

## 4. Method 3 — Zero-PII Funnel Telemetry (`PROP-07`)

- **Purpose**: Replace guesswork on web visitor behavior with clean aggregate counts over a **30-day calibration window**.
- **Strict Privacy Boundary**:
  - **Allowed**: Aggregate event name, product slug (`radar | e-isp | calo`), locale (`id | en`), coarse UI action (`preset_loaded`, `report_exported`, `qris_settled`, `completion_ok`, `brief_submitted`, `asset_downloaded`), coarse latency bucket (`<500ms`, `500-2000ms`, `>2000ms`).
  - **Strictly Forbidden**: IP addresses, cookies/cross-site IDs, emails, inquiry message text, pasted MikroTik logs, CALO prompt text, or external AI vendor names.
- **Key Funnel Questions Answered**:
  1. Which product workbench (`/products/radar`, `/products/e-isp`, `/products/calo`) drives the highest completion rate and downstream `/contact` visits?
  2. Does `/about` (narrative + onboarding + PNG kit) increase downstream product/contact engagement or act as a bounce point?
  3. What % of CALO Playground visitors mint a key and return on a second day?

---

## 5. Method 4 — Support, Inquiry & Beta Friction Tagging

- **Mechanism**: Add a lightweight manual review ritual (15 minutes every Friday inside `/admin`) tagging incoming `/inquiries` and Developer Beta (`EXP-01`) messages across 5 friction codes:
  - `TAG-SETUP`: RouterOS / local binary setup friction
  - `TAG-BILLING`: Payment / QRIS / MDR / cash reconciliation questions
  - `TAG-SDK`: CALO OpenAI SDK / streaming / quota errors
  - `TAG-TRUST`: Privacy, security, or data-handling questions
  - `TAG-CUSTOM`: Custom workshop build/consulting requests
- **Decision Use**: Any friction tag appearing in `>= 25%` of monthly inquiries/beta reports automatically triggers a P1/P2 backlog review.

---

## 6. 6-Week Lean Validation Cadence

| Week | Engineering Track (Safe P0/P1 Work) | Research & Validation Track | Gate / Decision Output |
| :---: | :--- | :--- | :--- |
| **Week 1** | Execute **P0 Blockers** (`PROP-03a`, `PROP-02`, `PROP-04a`, `F-12`) | Recruit `10` RT/RW Net operators + `6` IT/MikroTik engineers; finalize interview guide | P0 security & state bugs closed; interview calendar booked |
| **Week 2** | Ship **`PROP-07`** (Zero-PII Telemetry) + **`PROP-01`** (Atomic Inquiry + Alerts + `AVT-XXXXXX` tracker) | Conduct first `6` RT/RW Net interviews + `3` IT engineer interviews | **30-day telemetry baseline clock starts**; early pain-point log |
| **Week 3** | Ship **`PROP-03b`** (CALO SSE Streaming + Cooldown + Persistent Quota) + **`PROP-04b`** (Owner RBAC Tab 03) | Complete remaining `4` RT/RW Net + `3` IT interviews; launch `EXP-01` CALO Developer Beta (`n = 15`) | **Go/Iterate/Kill decision for `PROP-05`, `PROP-06`, and `PROP-08`** |
| **Week 4** | Build validated **`PROP-05`** (if Go) or pivot scope based on interview data | Run Moderated Usability Tests (`U1–U5`, `n = 5–6`) on desktop & mobile | Top UX defects fixed immediately before wide rollout |
| **Week 5** | Build validated **`PROP-06`** (RADAR Phase-5 Bridge + Anonymize Export) | Conclude 14-day `EXP-01` CALO Developer Beta + debrief survey | Validate `HYPOTHESIS-03` retention & SDK compatibility |
| **Week 6** | Stabilization, tests & polish | **30-Day Telemetry Calibration Review** (lock real baselines in `PRODUCT_SUCCESS_METRICS.md`) | Re-score RICE table with real data; decide next quarter priorities |

---

## 7. Ethical & Privacy Guardrails for Research

1. **Informed Consent**: Interview and usability participants explicitly consent to note-taking and are told they can skip any question (especially financial revenue/subscriber numbers).
2. **No Sensitive Customer Data**: Never ask RT/RW Net operators to share real subscriber phone numbers, real KTP/NIK data, or production MikroTik passwords during screen-shares — always use anonymized sample sheets or AVATAR sandbox presets.
3. **Zero Vendor Leakage in CALO Beta**: Beta onboarding docs and survey questions strictly describe CALO accurately as AVATAR's hosted public Mixture-of-Experts (MoE) AI router without referencing any external AI model vendors.

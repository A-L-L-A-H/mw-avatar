# AVATAR — FEATURE DEPENDENCY MAP

**Date**: 2026-12-01  
**Purpose**: Visualize technical, data, security, and sequencing dependencies across all existing and proposed AVATAR capabilities so engineering execution in Prompt 05+ has zero circular blockers.

---

## 1. System & Feature Dependency Graph

```
                         ┌─────────────────────────────────────┐
                         │  @avatar/ui (W3C DTCG 5-Layer UI)   │
                         │  [COMPLETE — Prompt 03 Verified]    │
                         └──────────────────┬──────────────────┘
                                            │ styles & primitives
          ┌─────────────────────────────────┼─────────────────────────────────┐
          ▼                                 ▼                                 ▼
┌────────────────────┐           ┌─────────────────────┐           ┌─────────────────────┐
│  RADAR (FILE 001)  │           │   CALO (FILE 003)   │           │  PUBLIC INTAKE &    │
│  apps/radar (Go)   │           │  /api/calo/v1/*     │           │  ADMIN OPS CONSOLE  │
│  + radar-engine.ts │           │  + calo-server.ts   │           │  packages/db +      │
└─────────┬──────────┘           └──────────┬──────────┘           │  firestore.rules    │
          │                                 │                      └──────────┬──────────┘
          │ router discovery                │                                 │
          ▼                                 ▼                                 ▼
┌────────────────────┐           ┌─────────────────────┐           ┌─────────────────────┐
│  E-ISP (FILE 002)  │           │ PROP-03: CALO MoE   │           │ F-12: Consolidate   │
│  apps/e-isp (Go)   │           │ Hardening (Remove   │           │ @avatar/db single   │
│  + eisp-engine.ts  │           │ reset-key, SSE, CB) │           │ source of truth     │
└─────────┬──────────┘           └─────────────────────┘           └──────────┬──────────┘
          │                                                                   │
          ▼                                           ┌───────────────────────┼───────────────────────┐
┌────────────────────┐                                ▼                       ▼                       ▼
│ PROP-02: Session-  │                     ┌────────────────────┐  ┌────────────────────┐  ┌────────────────────┐
│ Isolated Sandboxes │                     │ PROP-04: Atomic    │  │ PROP-01: Server-   │  │ PROP-07: Zero-PII  │
│ (RADAR + E-ISP)    │                     │ Convert + RBAC UI  │  │ Backed Intake +    │  │ Funnel Analytics   │
└─────────┬──────────┘                     │ + Rules Discipline │  │ Alerts + Tracker   │  │ (Baseline Setup)   │
          │                                └────────────────────┘  └────────────────────┘  └────────────────────┘
    ┌─────┴─────┐
    ▼           ▼
┌──────────┐ ┌─────────────────────────┐
│ PROP-06: │ │ PROP-05: E-ISP Cash     │
│ RADAR v7 │ │ Reconciliation, MDR &   │
│ REST &   │ │ Batch Isolir Rollback   │
│ Anonym.  │ └────────────┬────────────┘
└──────────┘              │ (gated by operator research)
                          ▼
               ┌─────────────────────────┐
               │ PROP-08 (P4): Live QRIS │
               │ Webhook Gateway Adapter │
               └─────────────────────────┘
```

---

## 2. Cross-Feature Dependency Matrix

| Initiative | Hard Prerequisites | Shared Modules Touched | Security / Rules Impact | Can Ship Independently? |
| :--- | :--- | :--- | :--- | :---: |
| **PROP-03a (Remove `reset-key` + IP `mint-key` cap)** | None | `apps/web/app/api/calo/route.ts`, `calo-playground.tsx` | Closes active public quota bypass | **Yes (Immediate P0)** |
| **PROP-02 (Session-Isolated RADAR/E-ISP Sandboxes)** | None | `radar-workbench.tsx`, `eisp-workbench.tsx`, `/api/radar`, `/api/eisp` | Stops cross-visitor log/state leakage | **Yes (Immediate P0)** |
| **F-12 (Consolidate `@avatar/db` single source)** | None | `packages/db`, `apps/web/lib/domain/*`, `apps/web/lib/repositories/*` | Eliminates schema drift risk | **Yes (Foundation P0)** |
| **PROP-04 (Atomic Conversion + RBAC Tab + Rules Disciplines)** | `F-12`, `deploy_firebase` | `firestore.rules`, `packages/db`, `components/admin/*` | Adds `'e-isp'` & `'calo'` disciplines; enforces owner-only RBAC UI | After `F-12` |
| **PROP-01 (Server Intake + Owner Alerts + `AVT` Tracker)** | `F-12`, `firestore.rules` | `/api/inquiries`, `site-shell.tsx`, `firestore.rules`, webhook env var | Adds zero-PII `/inquiry_status/{hash}`; closes client-write rate-limit bypass | After `F-12` |
| **PROP-03b (CALO SSE Streaming + TPM + Circuit Breaker)** | `PROP-03a` | `calo-server.ts`, `/api/calo/v1/chat/completions`, `calo-playground.tsx` | Zero-vendor-leak test must cover SSE chunks | After `PROP-03a` |
| **PROP-05 (E-ISP Cash Recon + MDR + `.rsc` Rollback)** | `PROP-02` | `apps/e-isp/internal/eisp/ledger.go`, `eisp-engine.ts`, `eisp-workbench.tsx` | Requires human confirmation gate before batch isolir | After `PROP-02` |
| **PROP-06 (RADAR Go Phase-5 Bridge + Anonymized Export)** | `PROP-02` | `/api/radar`, `radar-engine.ts`, `radar-workbench.tsx` | Strictly local daemon Bearer forwarding; never exposes router creds to cloud | After `PROP-02` |
| **PROP-07 (Zero-PII Funnel Telemetry)** | None | `apps/web/lib/analytics.ts`, workbenches, `ContactForm` | Strictly aggregate non-PII event schema | **Yes (Parallel P1)** |
| **PROP-08 (Live QRIS Webhook Bridge)** | `PROP-05` + Operator Interviews | `apps/e-isp`, external payment aggregator HMAC verifiers | High financial security (HMAC signature + idempotency ledger) | **No — Gated P4** |

---

## 3. Critical Architectural Coupling Notes
1. **RADAR → E-ISP Unidirectional Coupling**: E-ISP depends on RADAR's router discovery contract (`apps/e-isp/internal/radarclient/client.go`), NEVER the reverse. RADAR must remain 100% standalone so office IT users who do not run an ISP never inherit billing complexity.
2. **Firestore Rules Deployment Gate**: Any change adding `'e-isp'`/`'calo'` disciplines or `/inquiry_status/{hash}` MUST pass `npm run rules:lint` and deploy via `deploy_firebase` **before** frontend code relies on those paths.
3. **Zero-Vendor-Leak Invariant Across CALO**: Both `apps/web/lib/calo-engine.test.ts` and `apps/web/lib/about-handbook.test.ts` act as automated release gates ensuring no CALO code or docs expose external AI vendors or promise a local CALO binary.

# AVATAR — Product Architecture

**Date:** 2026-12-01  
**Scope:** Ecosystem structure, product boundaries, deployment models, and feature relationships across AVATAR's workshop services, product trio, handbook hub, and admin operations console.

---

## 1. Ecosystem Architecture Overview

AVATAR is structured as **five interconnected pillars** sharing one visual DNA (`@avatar/ui`) and one operational backbone (`@avatar/db` + Next.js App Router):

```
┌────────────────────────────────────────────────────────────────────────────┐
│                        AVATAR DIGITAL ECOSYSTEM                            │
│                    (apps/web — Bilingual id / en Hub)                      │
├──────────────────────┬───────────────────────┬─────────────────────────────┤
│ 1. WORKSHOP SERVICES │ 2. PRODUCT SUITE      │ 3. HANDBOOK & BRAND KIT     │
│    01 CONNECT        │    FILE 001: RADAR    │    /about (Full Narrative,  │
│    02 HOST           │    FILE 002: E-ISP ──▶│    User→Admin Onboarding,   │
│    03 BUILD          │       (rides RADAR)   │    19-PNG Asset Pack)       │
│    04 RUN            │    FILE 003: CALO MoE │    /workshop (Field Notes)  │
├──────────────────────┴───────────────────────┴─────────────────────────────┤
│ 4. PUBLIC INTAKE (/contact + /api/inquiries)                               │
│    Deep-linked ?topic= briefs → Validation → Firestore /inquiries          │
├────────────────────────────────────────────────────────────────────────────┤
│ 5. INTERNAL OPERATIONS CONSOLE (/admin — Firebase Auth + Firestore RBAC)   │
│    Inquiry Triage → Internal Notes → Convert to Project → Tasks & Activity │
└────────────────────────────────────────────────────────────────────────────┘
```

---

## 2. Explicit Product & Deployment Boundary Matrix

A critical outcome of the forensic audit is enforcing crystal-clear boundaries between **local-first field binaries** and **hosted public services**:

| Product | File ID | Deployment Model | Runtime Engine | Interactive Web Surface | Policy Boundary |
|---|---|---|---|---|---|
| **RADAR** | `FILE 001` | **Local-First / Self-Hosted Binary** (Laptop, Mini PC, STB, Local Server) | Zero-dep Go `1.23` (`apps/radar`) + TS mirror (`lib/radar-engine.ts`) | `/products/radar#workbench` (live MikroTik parser, domain classifier, RouterOS script generator, JSON/CSV/MD export) | Observable metadata only (DNS/DHCP/SNI). Never decrypts HTTPS or chats. Optional live bridge via `RADAR_API_URL`. |
| **E-ISP** | `FILE 002` | **Portable Local Binary** riding on top of RADAR (`RADAR × E-ISP` Duo) | Zero-dep Go `1.23` (`apps/e-isp`) + TS mirror (`lib/eisp-engine.ts`) | `/products/e-isp#workbench` (3 presets, multi-POP sync, invoice billing, EMVCo QRIS CRC16 checkout, auto-restore, `.rsc` pack export) | Requires RADAR for live router discovery; atomic JSON ledger with zero forced VPS tax. Optional bridge via `EISP_API_URL`. |
| **CALO** | `FILE 003` | **Strictly Hosted Public MoE AI Service** *(No Local App Distributed)* | Server-side Next.js API (`/api/calo/*` + `lib/calo-server.ts`) | `/products/calo#playground` (instant guest key minting, 5 specialist personas, failover simulator, routing trace, cURL/JS snippets) | Public Mixture-of-Experts router with 5 specialist personas (`calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, `penipu-halu`). **Zero external vendor disclosure. Retire/archive standalone local `apps/calo` CLI distribution.** |
| **Slot 004** | `FILE 004` | Quiet / Unannounced | — | Notice bar on `/products` | Zero vaporware; remains quiet until a field tool earns shipping status. |

---

## 3. Feature Relationships & Value Flows

1. **Discovery → Proof → Conversion Loop:**
   - Editorial Home (`/[locale]`) introduces the 4 Service Playgrounds (`CONNECT`, `HOST`, `BUILD`, `RUN`) and 3 Flagship Products (`RADAR`, `E-ISP`, `CALO`).
   - Users immediately test products via zero-gate embedded workbenches—or read the complete story + onboarding checklists in `/about`.
   - Every product and service links directly to `/contact?topic={radar|e-isp|calo|connect|host|build|run}` with automatic topic pre-selection (`resolveContactTopic`).
2. **RADAR ↔ E-ISP Product Synergy:**
   - RADAR is standalone for network visibility; E-ISP explicitly requires RADAR as its router-reading eyes (`apps/e-isp/internal/radarclient`).
   - Both `/products` and `/products/radar` highlight the official `RADAR × E-ISP` portable bundle strip.
3. **Public Inquiry → Admin Delivery Pipeline:**
   - Public visitor submits brief on `/contact` → validated + rate-limited → stored in Firestore `/inquiries/{id}` with `status: 'new'`, `priority: 'medium'`, reference code `AVT-XXXXXX`.
   - Verified AVATAR Admin logs into `/admin` → triages inquiry status, assigns priority, attaches private `/inquiries/{id}/notes/{noteId}` → clicks **"Convert to Project"** → creates `/projects/{projectId}` with `sourceInquiryId` linkage, tasks/milestones, and append-only activity audit trail.

---

## 4. Target Product Modularity (Eliminating Component Monoliths)

During P2–P3 implementation, each oversized workbench/view will be decomposed into cohesive sub-modules without changing public URLs:
- `components/radar/`: `RadarHeaderBay`, `RadarIngestConsole`, `RadarDeviceTable`, `RadarRouterOsBuilder`, `RadarReportExporter`.
- `components/eisp/`: `EispPresetBar`, `EispSubscriberLedger`, `EispQrisTerminal`, `EispExecutionQueue`, `EispRscExportPanel`.
- `components/calo/`: `CaloGuestKeyStrip`, `CaloPersonaSwitchboard`, `CaloPromptStage`, `CaloTraceInspector`, `CaloSdkSnippets`.
- `components/shell/`: `SiteHeader`, `WorkshopIndexPalette`, `ThemeToggle`, `LocaleSwitch`, `SiteFooter`, `ContactForm` (split out of the 718-line `site-shell.tsx`).

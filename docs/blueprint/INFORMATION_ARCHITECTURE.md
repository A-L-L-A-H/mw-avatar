# AVATAR — Information Architecture & Navigation Model

**Date:** 2026-12-01  
**Locales:** Bilingual first-class routing (`/id/*` Indonesian primary workshop voice, `/en/*` idiomatic English; automatic cookie + `Accept-Language` resolution via `apps/web/proxy.ts`).

---

## 1. Complete Authoritative Sitemap

```
/                                      → 307 locale redirect (/id or /en)
├── /[locale]                          → Editorial Home (Hero Monolith, Manifesto, 4 Services, Product Trio, Workshop, Handbook Bridge, CTA)
├── /[locale]/products                 → Product Shelf (RADAR 001, E-ISP 002, RADAR×E-ISP Bundle, CALO 003, Quiet Slot 004)
│   ├── /[locale]/products/radar       → RADAR Spec + Live MikroTik Workbench (#workbench)
│   ├── /[locale]/products/e-isp       → E-ISP Spec + Portable QRIS/Billing Workbench (#workbench)
│   └── /[locale]/products/calo        → CALO Public MoE Spec + Live Playground (#playground)
├── /[locale]/services                 → Four Playgrounds Overview
│   ├── /[locale]/services/connect     → 01 · CONNECT (Networks, Wi-Fi, MikroTik, Multi-site)
│   ├── /[locale]/services/host        → 02 · HOST (Private Servers, Self-hosting, Domains)
│   ├── /[locale]/services/build       → 03 · BUILD (Custom Web Apps, Internal Tools, Automation)
│   └── /[locale]/services/run         → 04 · RUN (Monitoring, Alerting, Reliable Backups)
├── /[locale]/workshop                 → Back Bench & Honest Field Notes
├── /[locale]/about                    → Unified AVATAR Handbook
│   ├── #narrative                     → End-to-End Story & Philosophy
│   ├── #ecosystem                     → Interactive Ecosystem Map (Services + RADAR/E-ISP/CALO + Admin)
│   ├── #user-onboarding               → Interactive Dual-Layer User Onboarding Checklist (localStorage persisted)
│   ├── #admin-onboarding              → Interactive Admin RBAC & Operations Onboarding Checklist
│   └── #asset-pack                    → Official 19-File PNG Brand & Risograph Asset Pack (Preview + Download)
├── /[locale]/contact                  → Public Inquiry Intake (?topic= deep-link + Mailto/Copy offline fallbacks)
├── /[locale]/admin                    → Admin Operations Console (Firebase Google Auth + RBAC; excluded from robots/sitemap)
├── /[locale]/brand-studies            → Hidden Split-A Specimen Archive (accessible via `/` palette code `99`)
└── System & Metadata Routes
    ├── /sitemap.xml                   → Bilingual hreflang sitemap (all 13 public routes × 2 locales = 26 URLs)
    ├── /robots.txt                    → Allows public routes; disallows /api/, /id/admin, /en/admin
    ├── /manifest.webmanifest          → PWA manifest with 192/512 PNG & SVG icons
    ├── /opengraph-image & /twitter-image → Dynamic OG cards
    └── Error / 404 / Loading          → Branded Sang Saka Merah + Perak Kapur recovery screens
```

---

## 2. Page Purpose & Anti-Bloat Discipline

Every single route earns its existence—zero filler pages ("Careers", "Press Releases", "Testimonials Carousel", "Pricing Matrix for Imaginary Tiers"):
- **`/[locale]` (Home):** High-impact identity statement and rapid router into Services, Products, Workshop, and Handbook.
- **`/products/*`:** Deep technical storytelling immediately proven by live browser workbenches.
- **`/services/*`:** Concrete scope, deliverables, and "what we refuse to do" honesty for each playground.
- **`/workshop`:** Real lab notes and prototypes—honest craft transparency.
- **`/about`:** Consolidates narrative, docs, user/admin onboarding, and downloadable PNG brand kit into one authoritative handbook (per confirmed user preference—no fragmented `/docs` + `/press` + `/onboarding` sprawl).
- **`/contact`:** Structured brief intake with zero friction (validates, saves to Firestore, offers instant `mailto:` and clipboard fallbacks).
- **`/admin`:** Internal inquiry triage and lightweight project delivery console—completely isolated from public chrome noise.

---

## 3. Four-Layer Navigation Model

| Layer | Trigger / Location | Purpose | Target Audience |
|---|---|---|---|
| **1. Primary Top Bar** | Sticky `SiteHeader` (`Products`, `Services`, `Workshop`, `About`, CTA `Drop a brief`) | Clean 4-item editorial navigation + locale switch (`ID`/`EN`) + light/dark toggle | First-time & returning visitors |
| **2. Keyboard Workshop Index Palette** | Press `/` anywhere (or click `PRESS /` in footer / header search icon) | Instant fuzzy-searchable 4-column obsidian index (`00`–`99`, `6A`, `6B`, `AD`) with `↑`/`↓`/`Enter`/`Esc` | Power users, engineers, repeat operators |
| **3. Contextual Cross-Links & Deep Anchors** | In-page CTAs (`#workbench`, `#playground`, `#asset-pack`, `?topic=e-isp`) | Task-oriented handoffs (e.g., RADAR → E-ISP bundle; Product → pre-filled Contact topic) | Active evaluators |
| **4. Structural Footer Index** | `SiteFooter` 3-column index (`PRODUCTS`, `SERVICES`, `ABOUT`) + `PRESS /` trigger | Complete route safety net + provenance signature | All visitors |

---

## 4. Responsive IA Strategy (Desktop vs Mobile)

- **Desktop (`>= 1024px`):**
  - Full 12-column editorial grid; sticky top header; 2-column hero (Display headline + clickable SplitAMonolith); side-by-side schematic/copy splits; 4-column `/` palette rows; split master-detail layout inside `/admin` and product workbenches.
- **Tablet (`768px – 1023px`):**
  - 8-column editorial collapse; companion cards stack cleanly to 2-up; workbench panels shift to 2-zone stacked bays with sticky section jump tabs.
- **Mobile (`< 768px`, tested at `390×844`):**
  - Full-height obsidian mobile drawer menu (`aria-expanded`, `aria-controls="primary-navigation"`).
  - Single-column broadsheet rhythm with strict `0px` horizontal overflow (`scrollWidth <= innerWidth`).
  - **P2 Upgrade Target:** Add compact horizontal instrument sub-tabs on `/products/radar`, `/products/e-isp`, `/products/calo`, and `/about` so mobile users switch directly between *Overview*, *Workbench/Tool*, and *Export/Specs* without scrolling 10+ screens.

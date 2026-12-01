# AVATAR Total Product Transformation — Brand DNA, Manifesto & Design System

> **Deliverables Covered**: Deliverable 3 (Creative Direction & Design Rationale), Deliverable 4 (Final Brand Identity Guidelines), Deliverable 5 (Product Manifesto & Narrative), Deliverable 8 (Design System Specification), & Deliverable 9 (Component & Interaction Specification)

---

## DELIVERABLE 3 — CREATIVE DIRECTION & DESIGN RATIONALE

### 3.1 Positioning: *"06°S Industrial Risograph & Editorial Hardware"*
Most developer and infrastructure websites collapse into two tired tropes: dark-purple neon SaaS templates with glowing pills, or lifeless white Tailwind grids with stock gradients. AVATAR rejects both.

AVATAR's transformed creative direction fuses **two authentic roots**:
1. **Indonesian Independent Workshop Heritage (`06°S · WIB`)**: Sang Saka Merah (`#CE1126`) + Perak Kapur (`#E6E2D8`) + Obsidian Ink (`#111214`), plain-spoken bilingual wit (*"Agak Nakal, Kerja Kelar"*), and zero-drama engineering honesty.
2. **Swiss Editorial Print & Tactile Instrument Craft**: Strict `0px` rectilinear geometry, 1px hairline grids, monumental condensed display lettering (`Barlow Condensed`), industrial monospace telemetry (`IBM Plex Mono`), the signature **22° Split-A oblique cut**, and custom **Industrial Risograph** editorial plates integrated across the Homepage and About Handbook.

### 3.2 Rationale Behind Key Decisions
- **Why Zero Rounded Pills (`border-radius: 0`)?** Sharp corners signal an engineering instrument and risograph print plate rather than a consumer lifestyle template.
- **Why Risograph Plates on the Homepage Companion Cards?** Prior to transformation, the 19 generated PNG artworks lived exclusively inside `/about`. Weaving `PLATE 002 (E-ISP × RADAR)` and `PLATE 003 (CALO MoE)` directly into the Homepage creates immediate visual continuity between the Split-A Monolith, live technical schematics, and downloadable brand pack.
- **Why Obsidian Elevated (`#0F1012` / `#111214`) Instead of Pure Black?** Eliminates white-on-black halation while keeping red (`#E51932` / `#FF5A6A`) and Perak Kapur (`#E6E2D8`) crisp under both WCAG 2.2 AA and APCA perceptual contrast.

---

## DELIVERABLE 4 — FINAL BRAND IDENTITY GUIDELINES

### 4.1 Core Marks & Geometry
- **Primary Mark (`Split-A`)**: Constructed on an exact **22° split angle** (`--split-angle: -22deg`, slash `--split-slash-angle: -68deg`). Left/top plane in Sang Saka Merah `#CE1126`, counterweight plane in Perak Kapur `#E6E2D8` or Obsidian `#111214`.
- **Clear Space & Minimum Size**: Maintain at least `0.5×` mark height around the Split-A; minimum digital size `24px` (favicon/app bar) and `30px` with `AVATAR.` wordmark.
- **Lockup & Collab Signature**: `A-L-L-A-H.COM X AVATAR.NET.ID` appears in monospace footer and index palette metadata as the authentic workshop provenance stamp.
- **Official Asset Distribution**: All **19 production PNG assets** (logos, transparent icons, app icons `192/512/1024`, social/OG banners, and 4 Industrial Risograph illustrations) are hosted under `/apps/web/public/brand/pack/` and downloadable directly from `/id/about#asset-pack` and `/en/about#asset-pack`.

### 4.2 Color System (Light & Dark Parity)
| Token | Light Value | Dark Value | Role |
|---|---|---|---|
| `--merah` | `#CE1126` | `#E51932` | Sang Saka Merah primary brand signal, 22° highlight, active rails |
| `--merah-on-dark` | `#FF4D5E` | `#FF5A6A` | WCAG AA lifted crimson for small text/codes on obsidian |
| `--perak` | `#E6E2D8` | `#ECE8DF` | Perak Kapur chalk contrast plane & secondary metallic stamp |
| `--paper` | `#FAF9F7` | `#0F1012` | Primary editorial page canvas |
| `--surface` | `#F2F0EC` | `#18191D` | Secondary tonal band / table header / toolbar fill |
| `--surface-obsidian` | `#111214` | `#0C0D0F` | Hardware/console obsidian frame (footer, palette, dark hero) |
| `--ink` | `#111214` | `#F7F6F4` | Primary high-contrast ink (`>15:1`) |
| `--muted` | `#4A4C52` | `#CBCCD2` | Secondary editorial copy (`>7:1`) |
| `--status-ok` / `warn` / `alert` | `#166534` / `#9A5800` / `#CE1126` | `#4ADE80` / `#F5B942` / `#FF5A6A` | Always paired with explicit monospace text labels |

### 4.3 Brand Voice & Red Lines
- **Tone**: Dual-layer — relaxed, candid, slightly cheeky at the headline (*"Agak nakal di gaya, bersih di niat & tangan"*), paired with crisp, verifiable technical checklists underneath.
- **Non-Negotiable Red Lines**:
  1. Never decrypt private HTTPS payloads in RADAR (metadata only).
  2. Never lock ISP operators into mandatory cloud subscriptions in E-ISP (portable, runs on RADAR).
  3. Never disclose external AI vendor names or promise a local CALO binary — CALO is honestly presented as AVATAR's **hosted public Mixture-of-Experts (MoE) AI service** with 5 specialist personas.
  4. Never use mechanical `//` prefixes or generic AI buzzwords in user-facing copy.

---

## DELIVERABLE 5 — PRODUCT MANIFESTO & NARRATIVE

> **Premise**: *"Agak Nakal di Gaya. Bersih di Niat & Tangan. Kerja Beneran Kelar."*

AVATAR is an independent systems workshop operating from `06°S (WIB)`. We build practical infrastructure and focused software for people who actually run networks, studios, servers, and local ISPs—without 80-slide enterprise theater.

- **FILE 001 · RADAR**: Local-first, zero-dependency Go network activity analytics for MikroTik routers. Reads observable DNS, DHCP, and L3/L4 traffic metadata—never snooping inside encrypted HTTPS.
- **FILE 002 · E-ISP**: Portable ISP billing and EMVCo QRIS checkout riding directly on RADAR. Pulls active PPPoE/Hotspot subscribers automatically, issues polite WhatsApp receipts, queues RouterOS scripts for offline execution, and automatically reopens isolated lines upon QRIS settlement.
- **FILE 003 · CALO**: Hosted public Mixture-of-Experts (MoE) AI router exposing an OpenAI-compatible `/api/calo/v1` gateway with 5 calibrated specialist personas (`calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, and satire fact-checker `penipu-halu`), instant free guest keys (`6 RPM / 30 req/day`), and automatic lane failover.
- **4 Workshop Disciplines**: `CONNECT` (Networking & MikroTik), `HOST` (Private Servers & Hardening), `BUILD` (Custom Apps & Automation), and `RUN` (Ongoing Calm Operations).

---

## DELIVERABLE 8 — DESIGN SYSTEM SPECIFICATION

### 8.1 Source of Truth
- **CSS Tokens**: `/packages/ui/tokens.css` (imported into `/apps/web/app/globals.css`, usable directly by Go web templates or sibling apps).
- **W3C Token Mirror**: `/packages/ui/tokens.json` (version `2.0.0`, machine-readable JSON for tooling/design sync).
- **Theme Synchronization**: Root `<html>` synchronizes both `data-theme="light|dark"` and `.dark` class server-side (`layout.tsx` reading `avatar_theme` cookie) and client-side (`ThemeToggle`), backed by `@custom-variant dark (&:where(.dark, .dark *, [data-theme='dark'], [data-theme='dark'] *));`.

### 8.2 Typography & Spacing Scale
- **Display**: `Barlow Condensed` (weights 600–900), tight leading (`0.9–1.02`), uppercase headlines with 22° crimson highlight bar (`.split-highlight`).
- **Body**: `IBM Plex Sans` (weights 400–700), `15px` base, `1.6` line-height, APCA dark-mode tracking compensation `--tracking-body: 0.01em`.
- **Telemetry / UI Chrome**: `IBM Plex Mono` (weights 400–600), uppercase micro-kickers (`10.5px–12px`, `0.10–0.14em` tracking) and tabular numerals for KPI counters & ledgers.
- **Horizontal Rhythm**: `5.5vw` editorial container margins on desktop, collapsing cleanly to `6vw` / `18px` on mobile with zero horizontal overflow at `390px`.

---

## DELIVERABLE 9 — COMPONENT & INTERACTION SPECIFICATION

| Component | Location | Key Interactive States & Craft Rules |
|---|---|---|
| **SiteHeader + SkipLink** | `components/site-shell.tsx` | 3-zone bar (`AvatarLogo` · 4 Nav Links · Locale/Theme/Contact); hidden `.skip-link` jumps straight to `#main-content` on Tab; mobile drawer toggle with `aria-expanded` & `aria-controls`. |
| **Workshop Index Palette (`/`)** | `components/site-shell.tsx` | Opens via keyboard `/` anywhere outside inputs or clicking `PRESS /` in footer. Auto-focused search input powered by pure `filterQuickRoutes`, `↑`/`↓` row cycling, `Enter` route launch, `Escape` close, live match count (`1/12`), 4-column obsidian grid (`code \| label \| group \| arrow`). |
| **AvatarStageMotion** | `components/brand/avatar-motion.tsx` | First-session 3-beat 22° Leica shutter (~940ms), click or `Escape`/`Space`/`Enter` skips immediately, `?autostart=1` bypasses for automation, `?intro=1` replays, respects `prefers-reduced-motion`. |
| **AvatarSplitSpinner** | `components/brand/avatar-motion.tsx` | Custom 3-bar 22° mechanical loader replacing generic spinning circles across buttons, `loading.tsx`, E-ISP, and CALO. |
| **RADAR / E-ISP / CALO Workbenches** | `components/{radar-workbench,eisp-workbench,calo-playground}.tsx` | Accessible `role="tablist"` / `role="radiogroup"`, live KPI hairline strips, transparent mode badges (`GO DAEMON` vs `OFFLINE MIRROR` / `MoE PREVIEW`), inline validation, and `429 Retry-After` countdown recovery. |
| **About Handbook & PNG Pack** | `components/about/{about-handbook-view,brand-asset-pack}.tsx` | Sticky 5-chapter rail with IntersectionObserver active state + scroll bar; persistent `localStorage` User & Admin onboarding checklists; category/product filtered 19-asset PNG downloader with lightbox preview. |
| **Admin Operations Console** | `components/admin/{admin-shell,inquiries-panel,projects-panel}.tsx` | Firebase Auth Google sign-in gate, strict owner/admin RBAC guard, keyboard-navigable table rows (`tabIndex={0}`, `Enter`/`Space`), private internal notes, and 1-click Inquiry → Project conversion. |
| **Error & 404 Recovery** | `app/error.tsx`, `app/not-found.tsx`, `app/loading.tsx` | Zero generic Next.js fallbacks; Sang Saka Merah + Perak Kapur Split-A 404 and 500 recovery screens with `reset()` retry and direct doors into all flagship products. |

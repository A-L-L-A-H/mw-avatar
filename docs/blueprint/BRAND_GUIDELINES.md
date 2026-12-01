# AVATAR — Authoritative Brand Guidelines

**Version:** 2.0 (Aligned to Direction A — *Tactile Press & Telemetry Bench*)  
**Date:** 2026-12-01  
**Source of Truth:** `packages/ui/tokens.json` → `packages/ui/tokens.css` → `apps/web/public/brand/`

---

## 1. Brand Foundation & Provenance

- **Primary Name:** `AVATAR` (always uppercase in display/lockup contexts; wordmark punctuated by a crimson terminal period: `AVATAR.`).
- **Co-Origin Stamp:** `A-L-L-A-H.COM X AVATAR.NET.ID` (used in intro cadence, collector emblem, and workshop provenance strips).
- **Geographic Anchor:** `06°S · WIB` (Jakarta / West Java workshop meridian).
- **Primary Taglines:**
  - Indonesian: *Agak Nakal, Kerja Kelar.* / *Nakal di Gaya, Adem di Hati.*
  - English: *A Little Rogue, Still Gets The Job Done.* / *Cheeky in Style, Clean Hands in the Work.*

---

## 2. Logo & Two-Tone Split-A System

### 2.1 Anatomy of the Split-A Emblem (`48×48` Construction Grid)
- **Upper 50% (`y: 0–24`):** Sang Saka Merah (`#CE1126` light / `#E51932` reversed on dark).
- **Lower 50% (`y: 24–48`):** Perak Kapur (**canonical `#E6E2D8`** light / `#ECE8DF` reversed on dark) — warm pearl-silver representing *Putih* with crisp physical presence on light paper. *(Remediation note: update `avatar-logo.tsx:14` from `#D8D3C8` to canonical `#E6E2D8` during P1 implementation.)*
- **Structural Contour:** `1.45px` mitered hairline (`#111214` on light; `0.9px` `#0D0E10` on dark) so the lower half never disappears against light backgrounds.
- **Signature `22°` Horizon Crossbar:** Locks upper Merah and lower Perak together (`#111214` light / `#FFFFFF` dark) terminated by a solid crimson signal block on the right edge.

### 2.2 Approved Lockups & Minimum Sizes
| Asset | File Path | Usage | Min Size |
|---|---|---|---|
| Primary Mark (Light) | `/brand/avatar-mark.svg`, `/brand/pack/avatar-mark-merah-perak-512.png` | Light paper (`#FAF9F7`, `#F2F0EC`) | `20px` digital / `10mm` print |
| Reversed Mark (Dark) | `/brand/avatar-mark-reversed.svg`, `/brand/pack/avatar-mark-dark-512.png` | Obsidian (`#111214`, `#0F1012`) | `20px` digital |
| Monochrome Ink Mark | `/brand/pack/avatar-mark-mono-ink-512.png` | Thermal receipts, single-ink stamps, hardware silkscreen | `16px` digital |
| Horizontal Lockup | `/brand/avatar-lockup.svg`, `/brand/pack/avatar-lockup-horizontal-{light,dark}.png` | Site headers, press kits, decks | `110px` width |
| Stacked Lockup | `/brand/avatar-stacked.svg`, `/brand/pack/avatar-lockup-stacked-800.png` | Square covers, zine backs, merch | `120px` width |

### 2.3 Clearspace & Forbidden Misuse
- **Clearspace:** Minimum `0.25 × emblem height` clear margin on all four sides.
- **Never:** Apply drop shadows, neon outer glows, rounded pill containers, color gradients inside the Split-A, rotate the `22°` geometry to arbitrary angles, or replace Sang Saka Merah with orange/pink/purple.

---

## 3. Canonical Color Palette & Naming Governance

### 3.1 Core 3-Ink Brand Palette
| Role | Token Name | Light Mode Hex | Dark Mode Hex | Usage |
|---|---|---|---|---|
| **Sang Saka Merah** | `--merah` | `#CE1126` | `#E51932` | Primary signal, active border, Split-A top, primary alert CTA |
| **Merah Deep** | `--merah-deep` | `#9E0B1C` | `#B80D22` | Active press state / deep crimson rule |
| **Merah On Dark** | `--merah-on-dark` | `#FF4D5E` | `#FF5A6A` | Lifted crimson text/labels on Obsidian (APCA-compliant) |
| **Perak Kapur** | `--perak` | `#E6E2D8` | `#ECE8DF` | Split-A lower half, Risograph chalk highlight, inverted tags |
| **Archival Paper** | `--paper` | `#FAF9F7` | `#0F1012` | Primary page canvas (warm paper light / glare-free obsidian dark) |
| **Workshop Surface** | `--surface` | `#F2F0EC` | `#18191D` | Secondary panels, ledger cells, specimen backing |
| **Obsidian Ink** | `--ink` | `#111214` | `#F7F6F4` | Primary typography, structural hairlines, hardware chassis |
| **Muted Ink** | `--muted` | `#4A4C52` | `#CBCCD2` | Secondary copy, descriptions |
| **Dust / Metadata** | `--dust` | `#66686E` | `#A5A7AD` | Coordinates, timestamps, inactive indices |

### 3.2 Mandatory Legacy Deprecation (From Forensic Audit)
To permanently end palette drift, the following legacy names **must be retired in P1**:
- `--acid` and `--orange` → replace with `--merah` / `--merah-on-dark`.
- `.orange-dot` → rename to `.merah-dot`.
- `.button-acid` → rename to `.button-merah`.

---

## 4. Typography System & Font Parity

| Role | Typeface | Weights | Tracking / Leading | Usage |
|---|---|---|---|---|
| **Display Poster** | `Barlow Condensed` | `700`, `800`, `900` | Leading `0.88–0.95`, uppercase, tight tracking `-0.01em` | Hero headlines, section titles, Split-A shutter beats |
| **Editorial Body** | `IBM Plex Sans` | `400`, `500`, `600`, `700` | Leading `1.55–1.65`; Dark mode optical tracking `+0.01em` | Narratives, onboarding checklists, descriptions, forms |
| **Instrument Mono** | `IBM Plex Mono` | `400`, `500`, `600` | `font-variant-numeric: tabular-nums`; uppercase `0.08em` for kickers | Kickers (`01 · HOW WE ROLL`), IPs, QRIS payloads, HTTP headers, timestamps |

### Punctuation & Editorial Micro-Syntax
- **Always use middle dot (`·`)** for metadata separators (`01 · HOW WE ROLL`, `REF · AVT-042`, `RADAR · FILE 001`).
- **Never use double slashes (`//`)** or inconsistent single slashes (`/`) in UI kickers or reference stamps. *(Remediation: update `apps/web/app/[locale]/[...slug]/page.tsx:62-63,171` from `/` to `·`.)*

### Asset Pipeline Font Parity Rule
`scripts/build-brand-pack.mjs` must bundle local `.ttf`/`.woff` copies of **Barlow Condensed Bold**, **IBM Plex Sans**, and **IBM Plex Mono** (under `packages/ui/fonts/` or `scripts/fonts/`) so all 19 generated PNG lockups, app icons, and OG cards match web typography 1:1 across Linux, macOS, and Windows.

---

## 5. Illustration & Visual Asset Language

### 5.1 Industrial Risograph Editorial Plates (`6 Plates`)
- Strict 3-ink risograph discipline: Sang Saka Merah + Obsidian Ink + Perak Kapur/Paper ground.
- Subtle analog halftone dot grain and print registration tension—zero glossy 3D renders, zero cyan/purple neon.
- Framed in `0px` `1px solid var(--line)` borders with an obsidian top/bottom serial plate strip (`PLATE 001`–`PLATE 006`).

### 5.2 Technical Vector Schematics (`RADAR`, `E-ISP`, `CALO`)
- Dark obsidian instrument canvas (`var(--surface-obsidian)`), `1px` datum gridlines, `22°` Split-A directional connector slashes, tabular monospace labels.
- Must consume CSS custom properties rather than hardcoded hex attributes so light/dark and token updates cascade automatically.

### 5.3 Official 19-File PNG Brand Asset Pack (`/about#asset-pack`)
- **6 Logo & Mark PNGs:** Transparent marks (`merah-perak`, `dark`, `mono-ink`) + horizontal light/dark + stacked lockups.
- **6 Product & Story Risograph Art PNGs:** Workshop `16:9`, Journey `16:9`, Collector Emblem `1:1`, RADAR Sonar `4:3`, E-ISP Billing `4:3`, CALO MoE Switchboard `4:3`.
- **5 App Icons (`192px` / `512px`):** AVATAR (`192`, `512`), RADAR, E-ISP, CALO.
- **2 Social OG Cards (`1200×630`):** Main Brand Card + Product Suite Card.

---

## 6. Voice & Tone Matrix (Bilingual `id` & `en`)

| Context | Tone Register | Example (ID) | Example (EN) |
|---|---|---|---|
| **Hero / Manifesto** | Playful, grounded, self-aware | *Agak nakal di gaya, bersih di niat & tangan.* | *Cheeky in style, clean hands in the work.* |
| **Product Spec** | Sharp, honest, zero hype | *Baca jejak terbuka DNS/DHCP. Chat & HTTPS haram dibongkar.* | *Reads open DNS/DHCP clues. Never cracks HTTPS or private chats.* |
| **Error / Rate Limit** | Calm, respectful, actionable | *Woles bro—batas 6 RPM kena. Tunggu 18 detik sebelum coba lagi.* | *Easy there—6 RPM cap hit. Wait 18s before firing again.* |
| **Admin / RBAC** | Crisp, operational, zero fluff | *Sesi terverifikasi · Owner RBAC aktif.* | *Verified session · Owner RBAC active.* |

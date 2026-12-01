# AVATAR — Final Design System Blueprint (`@avatar/ui` v2.0)

**Creative Direction:** Direction A — *Tactile Press & Telemetry Bench* (`06°S Editorial Hardware Instrument`)  
**Token Standard:** W3C Design Tokens Community Group (DTCG) `2025.10` (`packages/ui/tokens.json` → `packages/ui/tokens.css`)  
**Date:** 2026-12-01

---

## 1. Design System Principles

1. **Single Source of Truth:** All colors, type scales, spacing steps, borders, and motion curves originate in `packages/ui/tokens.json` and compile into `packages/ui/tokens.css` + TypeScript constants—eliminating the 362 hardcoded hex values found in `globals.css`.
2. **Rectilinear Instrument Discipline (`0px` Radius):** Zero pill badges, zero soft blurred SaaS cards, zero rainbow gradients. Hierarchy is created by typographic scale, hairline borders (`1px solid var(--line)`), and crisp surface contrast.
3. **APCA Dual-Polarity Legibility:** Light mode (`#FAF9F7` archival paper) optimizes sustained reading; dark mode (`#0F1012` charcoal obsidian) adds `+0.01em` optical tracking and lifts crimson/status accents (`#E51932` / `#FF5A6A`) to prevent halation.
4. **Never Hue-Only Status:** Every status indicator pairs a `22°`-cut signal bar with an explicit uppercase monospace label (`OK`, `WARN`, `ISOLIR`, `FAILOVER`, `LIVE`, `SIMULATOR`).

---

## 2. Canonical Token Specification

### 2.1 Color Tokens (Semantic Layer)
| Token | Light Value | Dark Value | Semantic Purpose |
|---|---|---|---|
| `--merah` | `#CE1126` | `#E51932` | Primary Sang Saka Merah brand signal & active state |
| `--merah-deep` | `#9E0B1C` | `#B80D22` | Pressed crimson control / deep divider |
| `--merah-on-dark` | `#FF4D5E` | `#FF5A6A` | APCA-lifted crimson label on dark obsidian panels |
| `--perak` | `#E6E2D8` | `#ECE8DF` | Perak Kapur chalk highlight & Split-A lower half |
| `--perak-deep` | `#D5D0C6` | `#DAD5CA` | Subtle recessed chalk tone |
| `--paper` | `#FAF9F7` | `#0F1012` | Primary page canvas |
| `--surface` | `#F2F0EC` | `#18191D` | Secondary panel / ledger header / specimen mount |
| `--surface-obsidian` | `#111214` | `#0C0D0F` | Permanent dark hardware chassis (schematics, palette, footer) |
| `--surface-obsidian-elevated` | `#17181C` | `#16171B` | Elevated dark instrument row / terminal cell |
| `--ink` | `#111214` | `#F7F6F4` | Primary typography & strong borders |
| `--ink-on-dark` | `#F7F6F4` | `#F7F6F4` | Primary ink inside permanent obsidian zones |
| `--muted` | `#4A4C52` | `#CBCCD2` | Body secondary prose |
| `--dust` | `#66686E` | `#A5A7AD` | Micro metadata, timestamps, inactive indices |
| `--line` | `rgba(17,18,20,0.16)` | `rgba(247,246,244,0.16)` | Structural `1px` grid & table hairlines |
| `--focus-ring` | `#CE1126` | `#FF5A6A` | Universal `:focus-visible` 2px outline (`offset: 2px`) |
| `--status-ok` | `#166534` | `#4ADE80` | Active / Paid / Verified state |
| `--status-warn` | `#9A5800` | `#F5B942` | Pending / Simulator / Throttled warning |
| `--status-alert` | `#CE1126` | `#FF5A6A` | Isolated / Error / Blocked state |

*(Deprecated aliases `--acid` and `--orange` scheduled for removal in P1.)*

### 2.2 Typography Scale Tokens
| Token | Font Family | Size (`clamp`) | Line Height | Weight | Usage |
|---|---|---|---|---|---|
| `--text-poster` | `--display` (`Barlow Condensed`) | `clamp(3.2rem, 8.2vw, 7.2rem)` | `0.88` | `900` | Home & Page Intro display headlines |
| `--text-h2` | `--display` (`Barlow Condensed`) | `clamp(2.1rem, 4.4vw, 3.8rem)` | `0.94` | `800` | Section titles & product headlines |
| `--text-h3` | `--display` (`Barlow Condensed`) | `clamp(1.35rem, 2.2vw, 1.9rem)` | `1.05` | `700` | Companion cards, workbench bay titles |
| `--text-lead` | `--sans` (`IBM Plex Sans`) | `clamp(1.05rem, 1.3vw, 1.2rem)` | `1.55` | `400` | Hero subcopy & editorial leads |
| `--text-body` | `--sans` (`IBM Plex Sans`) | `0.95rem` (`15.2px`) | `1.6` | `400` | Prose paragraphs, checklists, forms |
| `--text-ui` | `--sans` (`IBM Plex Sans`) | `0.875rem` (`14px`) | `1.4` | `500–600` | Buttons, nav items, table cells |
| `--text-mono` | `--mono` (`IBM Plex Mono`) | `0.78rem` (`12.5px`) | `1.45` | `500` | Telemetry tables, RouterOS code, traces |
| `--text-kicker` | `--mono` (`IBM Plex Mono`) | `0.72rem` (`11.5px`) | `1.2` | `600` | Section kickers (`letter-spacing: 0.09em`, uppercase) |

### 2.3 Spacing, Grid & Breakpoint Tokens
- **Base Unit:** `4px` (`0.25rem`).
- **Spacing Scale:** `--space-1` (`4px`), `--space-2` (`8px`), `--space-3` (`12px`), `--space-4` (`16px`), `--space-6` (`24px`), `--space-8` (`32px`), `--space-12` (`48px`), `--space-16` (`64px`), `--space-24` (`96px`).
- **Container Max Width:** `--container-max: 1380px`; editorial prose measure max `66ch`; horizontal page gutter `clamp(16px, 3.2vw, 44px)`.
- **12-Column Broadsheet Grid:** `grid-template-columns: repeat(12, minmax(0, 1fr))` on desktop (`>=1024px`), 8-column tablet (`768px–1023px`), 4-column/1-column mobile (`<768px`).
- **Responsive Breakpoints:**
  - `sm`: `480px` (compact phones; verified down to `390px`)
  - `md`: `768px` (tablets; workbench mobile tabs switch to multi-pane)
  - `lg`: `1024px` (laptops; full 12-col editorial grid)
  - `xl`: `1280px` (desktops; wide telemetry tables & 4-col palette)

### 2.4 Shape, Border & Motion Tokens
- **Corners:** `--radius-none: 0px` globally (enforced across buttons, inputs, modals, tables, tags).
- **Signature Angles:** `--split-angle: -22deg`, `--split-slash-angle: -68deg`.
- **Borders:** `--border-hairline: 1px solid var(--line)`, `--border-strong: 1.5px solid var(--ink)`, `--border-signal: 2px solid var(--merah)`.
- **Motion Tokens:**
  - `--motion-snap: 160ms` (hover shifts, tab switches, detent presses)
  - `--motion-shutter: 420ms` (drawer reveals, route slashes, headline masks)
  - `--ease-mechanical: cubic-bezier(0.16, 1, 0.3, 1)`
  - Mandatory `@media (prefers-reduced-motion: reduce)` override collapses all transitions/animations to instant or `0.01ms` opacity fades.

---

## 3. Iconography & Graphic Symbol Contract

- **Universal Chrome Icons (`lucide-react`):** Strictly `strokeWidth={1.6}`, sizes `14px` / `16px` / `20px`. Used for arrows (`ArrowUpRight`), navigation (`Menu`, `X`, `Search`), utility (`Copy`, `Check`, `Download`, `Sun`, `Moon`).
- **AVATAR Bespoke 22° Symbol Layer (`@avatar/ui`):**
  - `AvatarMark` (Two-Tone Split-A emblem)
  - `AvatarSplitSpinner` (3-bar `22°` shutter loader)
  - `AvatarStatusLabel` (`22°` sheared status bar + uppercase monospace label)
  - `SplitSlashDivider` (`-22deg` Sang Saka Merah slash inside marquees & headers)
  - Technical Vector Schematics (`RadarSchematic`, `EispSchematic`, `CaloSchematic`) consuming CSS vars.

---

## 4. Component Architecture & Usage Contracts (`@avatar/ui`)

All core components must be exported from `packages/ui/src/` and consumed across `apps/web` (reversing the current 0% adoption of `@avatar/ui` React primitives):

| Component | Purpose | Usage Contract / Constraints |
|---|---|---|
| `AvatarSectionKicker` | Numbered editorial header bar (`01 · HOW WE ROLL`) | Always `·` delimited (never `/`); sits flush above major sections with bottom `1px` hairline. |
| `AvatarButton` | Primary actions (`dark`, `merah`, `outline`, `light`) | `0px` radius, min-height `44px` touch target, uppercase/tight weight, inline `AvatarSplitSpinner` when `loading={true}`. |
| `AvatarStatusLabel` | Operational badges (`neutral`, `ok`, `warn`, `alert`, `accent`) | Mandatory visible text label; `22°` sheared left signal bar; never rendered as a rounded pill. |
| `AvatarMetricCell` | Tabular KPI readout cell | Uses `font-variant-numeric: tabular-nums`; mono label top, condensed bold value, optional delta/note bottom. |
| `AvatarInstrumentBay` | Standardized container for RADAR/E-ISP/CALO tool sections | Dark obsidian header bar (`FILE ID` + `MODE BADGE` + controls), `1px` framed content well, mobile tab switching. |
| `AvatarSpecimenPlate` | Framing wrapper for Risograph PNGs & SVG Schematics | Fixed aspect ratio (`16/9`, `4/3`, `1/1`), `1px` hairline border, obsidian `PLATE XXX · LABEL` index bar. |
| `AvatarEmptyState` | Honest zero-data placeholder | Kicker + headline + concise guidance + max 1 concrete recovery CTA. |
| `AvatarDataTable` | Keyboard-accessible ledger table (Workbenches & Admin) | `tabIndex={0}`, `aria-selected`, `Enter`/`Space` row activation, horizontal scroll wrapper on mobile, sticky mono headers. |

---

## 5. Interaction States & Accessibility Contract

- **Focus:** Every interactive element uses universal `2px solid var(--focus-ring)` with `outline-offset: 2px` (`:focus-visible`). Never `outline: none` without replacement.
- **Skip Link:** `.skip-link` in `SiteHeader` jumps directly to `<main id="main-content">` present on every route including `404` and `error.tsx`.
- **Touch Targets:** Minimum `44×44px` interactive hit area on mobile viewports.
- **Live Regions:** Form validations & rate-limit errors use `role="alert"`; confirmation receipts and copy-to-clipboard toasts use `role="status"` (`aria-live="polite"`).

---

## 6. CSS Modularization Strategy (Breaking the 6,993-Line `globals.css`)

Instead of maintaining a 6,993-line monolithic `apps/web/app/globals.css`, split styles cleanly via CSS `@import` layers inside `apps/web/app/styles/`:
1. `tokens.css` (imported from `@avatar/ui/tokens.css`)
2. `base.css` (resets, typography, focus rings, skip link, container grids)
3. `chrome.css` (header, mobile drawer, `/` Workshop Index Palette, footer, shutter motion)
4. `editorial.css` (Home hero, manifesto, services ledger, workshop plates, companion cards)
5. `workbenches.css` (shared `AvatarInstrumentBay` + RADAR, E-ISP, CALO tool panels)
6. `handbook.css` (About narrative, interactive onboarding checklists, 19-PNG brand asset pack)
7. `admin.css` (RBAC gate, split master-detail tables, drawer inspectors)

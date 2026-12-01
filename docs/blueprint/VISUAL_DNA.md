# AVATAR — Visual DNA Forensic Analysis

**Audit Date:** 2026-12-01  
**Scope:** Complete evaluation of AVATAR's 14 visual identity dimensions across `packages/ui`, `apps/web/app/globals.css`, `apps/web/components/brand/*`, `apps/web/public/brand/*`, and `scripts/build-brand-pack.mjs`.

---

## 1. 14-Dimension Visual Identity Audit

| # | Dimension | Current Implementation Evidence | Forensic Assessment |
|---|---|---|---|
| 1 | **Logo & Brand Mark** | `apps/web/components/brand/avatar-logo.tsx`, `public/brand/avatar-mark*.svg`, `public/brand/pack/avatar-mark-*.png` | **Signature Strength.** The Two-Tone Split-A (upper 50% Sang Saka Merah `#CE1126`, lower 50% Perak Kapur, locked by a `22°` horizon crossbar + crimson terminal block) is bold, ownable, and instantly iconic. **Minor defect:** `avatar-logo.tsx:14` uses `#D8D3C8` instead of canonical `--perak: #E6E2D8`. |
| 2 | **App Icons** | `public/brand/pack/app-icon-{avatar,radar,eisp,calo}-512.png`, `public/apple-icon.png`, `app/manifest.ts` | **Strong.** Complete 5-icon family exists. **Gap:** Product app icons lack a documented shared geometric grid rule tying RADAR/E-ISP/CALO marks back to the `22°` Split-A construction angle. |
| 3 | **Typography** | `apps/web/app/layout.tsx:10-29` (`Barlow Condensed`, `IBM Plex Sans`, `IBM Plex Mono`) | **Distinctive & disciplined on web.** Condensed uppercase display headlines + humanist technical sans + precision monospace metadata work cohesively. **Defect:** `scripts/build-brand-pack.mjs:15-19` renders PNG lockups and OG cards using system `LiberationSansNarrow` and `JetBrainsMono`, breaking font parity between web and exported brand kits. |
| 4 | **Color Palette** | `packages/ui/tokens.css`, `packages/ui/tokens.json`, `globals.css` | **Strong cultural & optical core** (Sang Saka Merah `#CE1126`, Perak Kapur `#E6E2D8`, Paper `#FAF9F7`, Obsidian `#111214`, APCA-lifted dark `#E51932`/`#FF5A6A`). **Defect:** 362 raw hex literals in `globals.css`, hardcoded SVG hexes in `split-a-graphics.tsx`, and legacy aliases (`--acid`, `--orange`, `.orange-dot`, `.button-acid`). |
| 5 | **Iconography** | `lucide-react` imported across `site-shell.tsx`, workbenches, and admin panels | **Generic weak spot.** Standard thin-stroke `lucide-react` icons contrast with AVATAR's heavy, sharp-angled `22°` Swiss-industrial hardware DNA. |
| 6 | **Illustration** | 6 Industrial Risograph PNG plates in `public/brand/pack/art-*.png` + 3 inline SVG schematics in `split-a-graphics.tsx` | **High potential, uneven framing.** Risograph art plates look museum-worthy on `/about` and Homepage companion cards, while `/products` and `/services` rely purely on dark SVG schematics or typography. |
| 7 | **Image Treatment** | `Next.js <Image>` with sharp `0px` frames and plate index overlays (`PLATE 002 · E-ISP × RADAR`) | **Sharp & cohesive** where applied, but lacks standardized aspect-ratio frame tokens (`16:9`, `4:3`, `1:1`) and unified caption bar component across pages. |
| 8 | **Layout Composition** | Broadsheet editorial sections on Home; dark schematic intro + light workbench bays on product pages; 2-column split on Admin | **Strong macro rhythm**, but dense workbenches (`radar-workbench.tsx`, `eisp-workbench.tsx`) pile too many controls vertically without sticky instrument sub-navigation or clear visual grouping. |
| 9 | **Grid & Spacing** | Custom CSS Grid definitions scattered across 6,993 lines of `globals.css` | **Inconsistent micro-spacing.** No tokenized spacing scale (`--space-1`..`--space-16`) or formal 12-column grid tokens in `packages/ui/tokens.css`; margins and paddings are ad-hoc `px`/`rem`/`clamp()` values. |
| 10 | **Borders & Shapes** | Strict `0px` rectilinear corners (`borderRadius: 0px`), `1px` hairline structural rules (`--line`) | **Defining anti-template asset.** Zero pills, zero bubbly SaaS rounding—feels architectural and industrial. |
| 11 | **Shadows & Lighting** | Flat print-surface hierarchy; tonal contrast (`--paper` vs `--surface` vs `--surface-obsidian`) instead of soft drop shadows | **Clean & intentional.** Avoids muddy SaaS elevation blur; occasional hover states could use crisp hard-offset print shadows (`4px 4px 0 var(--ink)`) selectively on primary specimen plates. |
| 12 | **Motion & Transitions** | `avatar-motion.tsx` (`AvatarStageMotion`, `AvatarSplitSpinner`, `LivingHeroHeadline`, `KineticPrincipleRibbon`) | **Original and purposeful.** 22° Split-A shutter preloader (~940ms, skippable), 22° route slash, and mechanical bezier `[0.16, 1, 0.3, 1]`. **Gap:** Intro curtain mounts client-side inside `useEffect`, causing a brief flash on cold first-load before shutter triggers; route slash lacks shared-element continuity. |
| 13 | **Interaction Patterns** | `/` Workshop Index Palette, SplitAMonolith click-to-stamp, live workbench simulators, keyboard-focusable Admin tables | **Strong foundation.** **Weakness:** Native browser `<select>`, `<input>`, and workbench tables still feel slightly default/unstyled compared to the bespoke editorial header and monolith. |
| 14 | **Responsive Behavior** | Verified 0 horizontal overflow at `1440×900` and `390×844` | **Solid baseline.** **Opportunity:** Mobile workbench experience (`radar`, `eisp`, `calo`) stacks very tall (10+ screen heights); needs compact tabbed instrument mode on `<768px`. |

---

## 2. Six-Category Visual DNA Forensic Breakdown

### 1. Existing DNA (What Defines AVATAR Today)
- **Coordinates & Provenance:** `06°S · WIB`, `A-L-L-A-H.COM X AVATAR.NET.ID`, Indonesian independent systems workshop (*Warung Oprek*).
- **Chromatic Core:** Sang Saka Merah (`#CE1126`), Perak Kapur (`#E6E2D8`), Archival Paper (`#FAF9F7`), Obsidian Ink (`#111214`).
- **Geometric Signature:** Two-Tone `22°` Split-A mark, `-22deg` diagonal slash motif, `0px` border radius everywhere.
- **Type Trio:** `Barlow Condensed` (display) + `IBM Plex Sans` (body) + `IBM Plex Mono` (indices, telemetry, specs).
- **Editorial Artifacts:** Numbered section kickers (`01 · HOW WE ROLL`), schematic plates (`RADAR · FILE 001`), Industrial Risograph art plates.

### 2. Strong DNA (Non-Negotiables — MUST Preserve)
1. **Two-Tone Split-A Emblem & `22°` Diagonal Geometry** — Immediately recognizable even at 16px favicon scale.
2. **Sang Saka Merah + Perak Kapur + Obsidian 3-Ink Palette** — Culturally rooted in Indonesia without ever feeling kitschy or governmental.
3. **Zero-Pill Rectilinear Discipline (`0px` radius + `1px` hairlines)** — Instant separation from generic Tailwind/shadcn templates.
4. **Dual-Layer Voice (*"Agak Nakal, Kerja Kelar"*)** — Playful, human, street-smart framing backed by disciplined ethical red lines and real engineering specs.
5. **Tactile Mechanical Motion Cadence** — Short, sharp shutter/slash mechanics (`160ms` / `420ms`) instead of floaty SaaS bounce.
6. **Interactive Proof Over Marketing Copy** — Real live workbenches (RADAR, E-ISP, CALO) directly on product pages.

### 3. Generic DNA (Elements Making Parts Feel Ordinary or Template-Like)
1. **Default `lucide-react` icons for product/status semantics** — Standard rounded-cap 2px stroke arrows, search, and copy icons dilute the razor-sharp industrial Swiss hardware identity.
2. **Long vertical form/table stacks inside workbenches & Admin** — `radar-workbench.tsx`, `eisp-workbench.tsx`, and `admin` tables look closer to standard developer CRUD forms than signature AVATAR instruments.
3. **Plain text-only service subpages (`/services/*`) and `/workshop`** — Lack the rich visual artifacts (risograph plates, technical schematics, interactive micro-specimens) that make Home, Products, and About memorable.
4. **Generic native form inputs/selects** inside Contact and Workbenches without tactile instrument detents, unit suffixes, or focus-bar indicators.

### 4. Broken DNA (Active Inconsistencies Found in Code)
1. **Perak Kapur Hex Drift:** `avatar-logo.tsx:14` uses `#D8D3C8`, `tokens.css:13` uses `#E6E2D8`, `split-a-graphics.tsx:140` uses `#ECE8DF`.
2. **Legacy Orange/Acid Ghost Names:** `--acid`, `--orange` (`tokens.css:22-23`), `.orange-dot` (`page.tsx:71`), `.button-acid` (`page.tsx:263`) contradict the Sang Saka Merah identity.
3. **362 Hardcoded Hexes in `globals.css`** bypass `tokens.css` dark/light semantic switching.
4. **Font Drift in Exported PNG Brand Kit:** `scripts/build-brand-pack.mjs` uses `LiberationSansNarrow` + `JetBrainsMono` instead of `Barlow Condensed` + `IBM Plex Mono`.
5. **Editorial Delimiter Drift:** Home uses `·` (`01 · HOW WE ROLL`), while `apps/web/app/[locale]/[...slug]/page.tsx:62-63,171` still uses `/` (`01 / LABEL`, `AVATAR / LOKAKARYA`).
6. **Unused `@avatar/ui` Primitives:** Defined in `packages/ui/src/primitives.tsx` (`AvatarSectionKicker`, `AvatarStatusLabel`, `AvatarMetricCell`, `AvatarEmptyState`) but never wired into `apps/web`, creating duplicate local markup patterns.

### 5. Missing DNA (Never Formally Defined Until Now)
1. **Tokenized Spacing, Grid & Type Scale System:** Formal 4px/8px spatial scale, 12-column broadsheet grid specs, and semantic type roles (`display-xl` through `micro-code`).
2. **Hardware Instrument Workbench Grammar:** Unified visual specification for live tool bays (chassis header, live/simulator mode switch, tabular KPI rail, inspector drawer, command terminal block).
3. **Bespoke 22° Status & Telemetry Indicator Language:** Replacing ad-hoc dots/badges with sharp `22°`-sheared signal bars paired with mandatory text labels (zero color-only status).
4. **Print-to-Screen Illustration & Photography Spec:** Explicit rules for Risograph plate borders, halftone texture intensity, crop marks, plate serial numbering (`PLATE 001`–`009`), and dark-mode plate contrast.
5. **Empty / Loading / Error / Offline State Visual Grammar:** Consistent Split-A shutter skeletons, hairline error banners, and honest `SIMULATOR` vs `LIVE DAEMON` boundary bars across every interactive surface.

### 6. New Creative Opportunities
1. **Tactile Instrument Control Strips:** Upgrade RADAR, E-ISP, and CALO controls with anodized-style segmented switches, tabular telemetry counters, and crisp `1px` LED-bar indicators (zero neon glow, pure high-contrast ink/merah).
2. **Print-Proof Specimen Frames Everywhere:** Extend the Risograph + datum-line plate language to `/services` and `/workshop` so every single route shares the same world.
3. **Unified Token-Driven SVG Schematics:** Refactor `RadarSchematic`, `EispSchematic`, and `CaloSchematic` to consume CSS custom properties (`var(--merah)`, `var(--perak)`, `var(--surface-obsidian)`) so they adapt seamlessly and remain synchronized with `tokens.json`.
4. **Shared-Element 22° Route Continuity:** Use View Transitions API / Motion layout continuity when entering a product workbench from `/products` or Home companion cards.

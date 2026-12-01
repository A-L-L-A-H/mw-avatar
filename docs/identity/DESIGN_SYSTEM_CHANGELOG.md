# AVATAR — DESIGN SYSTEM CHANGELOG

---

## [3.0.0] — Prompt 03: The Identity Forge
**Theme**: Direction A — Tactile Press & Telemetry Bench (`06°S` Editorial Hardware Instrument)

### Added
- **5-Layer W3C DTCG `2025.10` Token Schema** (`packages/ui/tokens.json`): `brand`, `primitive`, `semantic` (`light`/`dark`), `component`, and `experience` layers.
- **Automated Token Compiler & Drift Guard** (`scripts/build-tokens.mjs`): compiles `tokens.json` → `packages/ui/tokens.css` & `packages/ui/src/tokens.ts`; added `npm run tokens:build` and `npm run tokens:check`.
- **Automated Token & WCAG Contrast Unit Tests** (`packages/ui/src/__tests__/tokens.test.ts` via `npm run test:ui`).
- **Bespoke `22°` Brand & Technical Glyph Set** (`packages/ui/src/icons.tsx`): `AvatarMarkGlyph` (5 variants + collision-safe `idPrefix`), `SplitSlashGlyph`, `RadarPulseGlyph`, `EispLedgerGlyph`, `CaloSwitchGlyph`, `DatumCrosshairGlyph`, `ShutterMarkGlyph`.
- **Expanded `@avatar/ui` Primitives** (`packages/ui/src/primitives.tsx`): added `AvatarSpecimenPlate`, `AvatarInstrumentBay`, `AvatarNotice`, `AvatarDivider`, `AvatarButton`, and `info` status tone.
- **Interactive Identity Specimen Sheet** (`apps/web/components/brand/identity-specimen.tsx`) mounted at `/[locale]/brand-studies` with live Logo Matrix, Dual Light/Dark Optical Size Ladders, interactive Light/Dark Color Swatch Ledger, Type Scale, `22°` Glyphs, Interactive Component State Bench, and Motion Cadence Tester.
- **Complete Identity Documentation Suite** (`docs/identity/*` — 15 specifications).

### Changed
- **Canonical Perak Kapur Unification**: Fixed `#D8D3C8` drift to canonical `#E6E2D8` in `apps/web/components/brand/avatar-logo.tsx` (now delegating to `AvatarMarkGlyph`) and `scripts/build-brand-pack.mjs`.
- **Tokenized Product Schematics**: Replaced hardcoded hexes in `apps/web/components/brand/split-a-graphics.tsx` with semantic CSS variables (`var(--merah)`, `var(--perak)`, `var(--surface-obsidian)`, `var(--ink-on-dark)`, `var(--muted-on-dark)`, `var(--merah-on-dark)`).
- **Editorial Adoption & Delimiter Standardization**: Adopted `AvatarSectionKicker` in `apps/web/app/[locale]/page.tsx` and `[...slug]/page.tsx`, standardized `/` kickers to canonical `·`, migrated active `.orange-dot` / `.button-acid` classes to `.merah-dot` / `.button-merah`, and enabled `text-wrap: balance` on display headings.
- **Test Script Coverage**: Added `apps/web/lib/about-handbook.test.ts` into root `npm run test:web`.

### Deprecated
- `--acid`, `--orange`, `.orange-dot`, `.button-acid`: retained strictly as backwards-compatible CSS aliases pointing to `--merah` / `--merah-on-dark` until full legacy CSS cleanup in Prompt 04.

---

## [2.0.0] — Pre-Transformation Baseline
- Initial `packages/ui/tokens.json` (flat 45-line token file) and manually synced `tokens.css`.
- 4 unused primitives in `packages/ui/src/primitives.tsx`.
- Static 3-card Brand Studies page (`split`, `gate`, `stamp`).

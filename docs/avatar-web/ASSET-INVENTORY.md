# AVATAR Web — Asset Inventory

**Audited commit:** `09496ba4d6232e404281719dbe1c9a01c8c71062`  
**Scope:** tracked files under `apps/web/public/brand`, `apps/web/public`, `packages/ui`, `brand/`, and asset-related components. Untracked `product/e-isp/` was not modified.

## Verdict

A substantial original asset set already exists. Do **not** generate replacements or duplicate artwork. The immediate work is to verify usage, document canonical filenames/variants, and decide which of the existing artifacts are approved for public launch.

## Tracked SVG and PNG assets

### Root public icons

- `apps/web/public/icon.svg`
- `apps/web/public/icon-dark-32x32.png`
- `apps/web/public/icon-light-32x32.png`
- `apps/web/public/apple-icon.png`

### Brand SVGs

- `apps/web/public/brand/avatar-mark.svg`
- `apps/web/public/brand/avatar-mark-reversed.svg`
- `apps/web/public/brand/avatar-wordmark.svg`
- `apps/web/public/brand/avatar-lockup.svg`
- `apps/web/public/brand/avatar-lockup-reversed.svg`
- `apps/web/public/brand/avatar-stacked.svg`
- `apps/web/public/brand/avatar-icon.svg`
- `apps/web/public/brand/favicon.svg`

### PNG brand pack

- `apps/web/public/brand/pack/avatar-lockup-horizontal-dark.png`
- `apps/web/public/brand/pack/avatar-lockup-horizontal-light.png`
- `apps/web/public/brand/pack/avatar-lockup-stacked-800.png`
- `apps/web/public/brand/pack/avatar-mark-dark-512.png`
- `apps/web/public/brand/pack/avatar-mark-merah-perak-512.png`
- `apps/web/public/brand/pack/avatar-mark-mono-ink-512.png`
- `apps/web/public/brand/pack/app-icon-avatar-192.png`
- `apps/web/public/brand/pack/app-icon-avatar-512.png`
- `apps/web/public/brand/pack/app-icon-radar-512.png`
- `apps/web/public/brand/pack/app-icon-eisp-512.png`
- `apps/web/public/brand/pack/app-icon-calo-512.png`
- `apps/web/public/brand/pack/art-avatar-collector-emblem-1x1.png`
- `apps/web/public/brand/pack/art-avatar-journey-16x9.png`
- `apps/web/public/brand/pack/art-avatar-workshop-16x9.png`
- `apps/web/public/brand/pack/art-radar-sonar-4x3.png`
- `apps/web/public/brand/pack/art-eisp-billing-4x3.png`
- `apps/web/public/brand/pack/art-calo-moe-switchboard-4x3.png`
- `apps/web/public/brand/pack/og-avatar-main-1200x630.png`
- `apps/web/public/brand/pack/og-products-suite-1200x630.png`

## Components and generated assets

- `apps/web/components/brand/avatar-logo.tsx` wraps `@avatar/ui` `AvatarMarkGlyph`.
- `apps/web/components/brand/avatar-motion.tsx` provides Split-A spinner/shutter/headline motion.
- `apps/web/components/brand/split-a-graphics.tsx` provides original inline SVG schematics for RADAR, E-ISP, CALO, and workshop plates.
- `apps/web/components/brand/identity-specimen.tsx` renders the identity study/specimen page.
- `apps/web/components/about/brand-asset-pack.tsx` exposes the PNG pack as an About-page download surface.
- `apps/web/app/opengraph-image.tsx` generates OG/Twitter artwork at runtime; no separate generated PNG is needed for these routes.
- `packages/ui/src/tokens.ts`, `packages/ui/tokens.css`, `packages/ui/tokens.json` are generated/managed token sources.

## Requirements comparison

`brand/IDENTITY.md:23-32` requires these files:

| Required | Present | Finding |
|---|---|---|
| `avatar-mark.svg` | Yes | `apps/web/public/brand/avatar-mark.svg` |
| `avatar-wordmark.svg` | Yes | `apps/web/public/brand/avatar-wordmark.svg` |
| `avatar-lockup.svg` | Yes | `apps/web/public/brand/avatar-lockup.svg` |
| `avatar-lockup-reversed.svg` | Yes | `apps/web/public/brand/avatar-lockup-reversed.svg` |
| `avatar-icon.svg` | Yes | `apps/web/public/brand/avatar-icon.svg` |
| `favicon.svg` | Yes | `apps/web/public/brand/favicon.svg` |

Additional useful variants exist (`avatar-mark-reversed.svg`, `avatar-stacked.svg`, root icons, PNG pack). No required logo file is missing.

## Usage evidence

- `apps/web/app/layout.tsx:55` uses `/brand/favicon.svg` and `/brand/avatar-icon.svg`.
- `apps/web/app/manifest.ts:13-34` uses SVG favicon, 192/512 PNG app icons, and Apple icon.
- Homepage uses E-ISP and CALO PNG artwork (`apps/web/app/[locale]/page.tsx:132-137`, `:168-173`).
- About/brand-asset-pack exposes the PNG pack (`apps/web/components/about/brand-asset-pack.tsx`).
- `apps/web/components/brand/avatar-logo.tsx:1-60` uses the shared `AvatarMarkGlyph`, not a raster logo.

## Gaps and risks

1. **No visual QA evidence in this audit.** Files exist, but one-color, 16/32/64px, print, and reversed legibility were not independently rendered.
2. **Two palettes.** The assets are Merah/Perak branded while `brand/IDENTITY.md` documents Asphalt/Paper/Acid. Asset approval depends on the brand decision.
3. **Product artwork publication readiness.** `art-eisp-billing-4x3.png` and `art-calo-moe-switchboard-4x3.png` are used to promote products that are not ready for launch claims.
4. **Download surface scope.** The 19-asset PNG pack is embedded in the public About page and homepage; owner decision needed on whether a brand kit belongs on the public site.
5. **`avatar-stacked.svg` naming.** The identity doc requires horizontal, stacked, symbol-only, and wordmark-only lockups. `avatar-stacked.svg` exists but is not named in the required list; document it rather than creating a duplicate.
6. **No fake live screenshots found.** Product page visuals are labelled schematics/risograph artwork; workbenches are actual interactive demos, not screenshots. Public labeling must still be accurate.

## Recommendation

- Do not create or replace assets until the brand-direction decision is recorded.
- Run a read-only asset QA issue: check file readability, SVG validity, one-color legibility, small-size legibility, theme contrast, and metadata usage.
- Decide which existing PNGs are public, internal, or product-app-only.
- Remove public promotion of product artwork where the underlying product is not approved for launch.

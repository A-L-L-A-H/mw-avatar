# AVATAR — Visual Identity & Logo Specification

## Identity

- Brand: AVATAR
- Descriptor: Independent Systems Workshop
- Primary line: WE BUILD THE STUFF THAT MAKES THE STUFF WORK.
- Signature: A LITTLE ROGUE. A LOT OF ENGINEERING.
- Direction: Analog chaos meets digital engineering — Sang Saka Merah signal on Perak Kapur paper.

## Logo concept: THE SPLIT A / THE OPEN GATE

Create an original symbol based on a modified letter A. Use asymmetric geometry, an intentional interruption and negative space that suggests an opening or route between separate structures. The idea is connecting systems and building missing links.

### Three design studies

1. **The Split A** — open, interrupted geometric A. Preferred direction.
2. **The Offset Gate** — asymmetric modular frame suggesting an opening.
3. **The Workshop Stamp** — compact industrial seal for labels and small applications.

Select one main direction and refine it. Do not ship all three as competing identities.

### Required files

- avatar-mark.svg
- avatar-wordmark.svg
- avatar-lockup.svg
- avatar-lockup-reversed.svg
- avatar-icon.svg
- favicon.svg

Provide horizontal, stacked, symbol-only and wordmark-only lockups. Color treatments: Merah on Perak, Ink on Perak, and reversed Perak on obsidian. The mark must work in one color and remain recognizable at 16, 32, 64 px and large format.

Do not type AVATAR in a default font and place a stock icon beside it. Do not use robots, brains, globes, shields, wifi symbols, generic network nodes or generic lightning bolts. Do not use AI-generated raster artwork as the logo. Deliver actual SVG geometry. Build AvatarLogo and AvatarMark reusable components.

## Design tokens

Canonical source: `packages/ui/tokens.json` (W3C DTCG, v3.0.0), generated into `packages/ui/dist/styles.css` and inlined by the RADAR UI. Do not hand-edit generated CSS.

| Token | Light | Dark | Role |
|---|---|---|---|
| Merah | `#CE1126` | `#E51932` | Primary signal — accents, status shear, focus ring |
| Merah Deep | `#9E0B1C` | `#B80D22` | Pressed/hover state |
| Merah on Dark | — | `#FF5A6A` | Lift for text/icon on obsidian (AA) |
| Perak | `#E6E2D8` | `#ECE8DF` | Archival chalk highlight, reversed ink |
| Perak Deep | `#D5D0C6` | `#DAD5CA` | Dividers, plates, pressed paper |
| Ink | `#111214` | `#F7F6F4` | Primary text |
| Paper | `#FAF9F7` | `#0F1012` | Page ground |
| Surface | `#F2F0EC` | `#18191D` | Raised panels |
| Dust | `#66686E` | `#A5A7AD` | Secondary text |
| Muted | `#4A4C52` | `#CBCCD2` | Tertiary text |

**Signature geometry:** the 22° Split-A shear (`splitAngle: -22deg`) carries the crossbar of the A into dividers, status bars and clipped panel edges. Accent budget: roughly 10% of any surface is high-intent Merah; everything else is ink, paper and perak.

**Voice:** A LITTLE ROGUE. A LOT OF ENGINEERING. Direct, precise, never corporate; evidence before flourish.

Typography: condensed editorial display, readable sans-serif body, monospaced technical labels. Suggested families: Barlow Condensed, IBM Plex Sans, IBM Plex Mono (verify licensing and loading). Avoid default Inter-only identity.

Graphic vocabulary: subtle Xerox/halftone, industrial labels, serials, rulers, registration marks, assembly diagrams, clipped geometry, offset grids, negative space and custom vector linework based on the Split-A geometry.

## Anti-template rules

No repeated rounded feature cards, purple/blue gradients, glassmorphism, glowing spheres, generic tech stock photos, meaningless charts, fabricated testimonials or logo walls. Not every page should use the same layout. Use poster, catalog, technical manual, field-note and workbench compositions intentionally. Roughness must be controlled; readability and hierarchy remain excellent.

## Deliverables / acceptance

- Original vector logo and all lockups.
- Logo legible in one color and at favicon size.
- Recurring geometry extends beyond logo into dividers, labels and graphics.
- Palette and type are documented in CSS tokens.
- Brand can work in website, desktop app, docs, reports and printed labels.
- No dependency on gradients, shadows or effects to recognize the mark.
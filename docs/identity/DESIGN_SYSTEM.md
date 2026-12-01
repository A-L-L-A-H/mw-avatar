# AVATAR — DESIGN SYSTEM OVERVIEW (`@avatar/ui`)

**Package**: `@avatar/ui` (`packages/ui`)  
**Consumed By**: `apps/web` (via Next.js `transpilePackages: ['@avatar/ui', '@avatar/db']`)  
**Live Interactive Reference**: `/id/brand-studies` & `/en/brand-studies` (accessible via `/` palette code `99`)

---

## 1. Architecture & Package Exports
`@avatar/ui` adalah satu-satunya pusat kebenaran untuk token visual, emblem Split-A, simbol teknis `22°`, dan primitif UI operasional AVATAR.

```ts
import {
  // Compiled W3C DTCG 2025.10 Tokens
  AVATAR_TOKENS,
  AVATAR_BRAND_HEX,
  // Canonical Brand Emblem & 22° Technical Glyphs
  AvatarMarkGlyph,
  SplitSlashGlyph,
  RadarPulseGlyph,
  EispLedgerGlyph,
  CaloSwitchGlyph,
  DatumCrosshairGlyph,
  ShutterMarkGlyph,
  // Core Operational & Editorial Primitives
  AvatarSectionKicker,
  AvatarStatusLabel,
  AvatarMetricCell,
  AvatarEmptyState,
  AvatarSpecimenPlate,
  AvatarInstrumentBay,
  AvatarNotice,
  AvatarDivider,
  AvatarButton,
} from '@avatar/ui'
```

---

## 2. Two-Surface System Harmony
Desain sistem AVATAR menyatukan dua zona pengalaman tanpa bentrok gaya:
1. **Editorial Print Surface (`AvatarSpecimenPlate`, `AvatarSectionKicker`, `AvatarDivider`)**: Digunakan di Home, Services, Workshop, About Handbook, dan Brand Studies. Mengutamakan ruang bernapas kertas hangat, headline seimbang (`text-wrap: balance`), dan garis tipis `1px`.
2. **Instrument Hardware Surface (`AvatarInstrumentBay`, `AvatarMetricCell`, `AvatarStatusLabel`, `AvatarNotice`)**: Digunakan di RADAR Workbench, E-ISP Kasir, CALO MoE Playground, Admin Console, dan Specimen Bench. Mengutamakan sasis obsidian `#111214`, angka tabular, dan penanda status berpasangan.

---

## 3. Adoption Baseline (Prompt 03 Status)
- **Before Prompt 03**: `packages/ui/src/primitives.tsx` hanya memiliki 4 komponen dengan **0 impor** di `apps/web`.
- **After Prompt 03**:
  - `@avatar/ui` diperluas menjadi **9 primitif UI + 7 emblem/glyph SVG + objek token terkompilasi**.
  - `apps/web/components/brand/avatar-logo.tsx` mendelegasikan emblem langsung ke `AvatarMarkGlyph`.
  - `apps/web/app/[locale]/page.tsx` dan `apps/web/app/[locale]/[...slug]/page.tsx` memakai `AvatarSectionKicker` di seluruh section utama dengan pemisah standar `·`.
  - `apps/web/components/brand/identity-specimen.tsx` menampilkan seluruh 9 primitif, 7 glyph, dan matriks token secara interaktif dan dapat diuji di browser nyata.

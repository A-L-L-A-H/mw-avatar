# AVATAR — 5-LAYER DESIGN TOKEN ARCHITECTURE

**Standard**: W3C Design Tokens Community Group (`https://www.designtokens.org/tr/2025.10/format/`)  
**Source of Truth**: `packages/ui/tokens.json`  
**Compiler**: `scripts/build-tokens.mjs`  
**Generated Artifacts**:
- `packages/ui/tokens.css` (Framework-agnostic CSS Custom Properties)
- `packages/ui/src/tokens.ts` (Typed TypeScript exports `AVATAR_TOKENS` & `AVATAR_BRAND_HEX`)

---

## 1. The 5 Architecture Layers

| Layer | JSON Path | Responsibility | Example |
| :--- | :--- | :--- | :--- |
| **Layer 1 — Brand Foundations** | `brand.*` | DNA immutable (Sang Saka Merah, Perak Kapur `#E6E2D8`, `22°`, `0px`) | `brand.color.perak = #E6E2D8` |
| **Layer 2 — Primitives** | `primitive.*` | Skala mentah: neutral/crimson/signal, spacing 4px (`0`–`24`), sizing, radius, borders, hard shadows, typography, opacity, z-index, motion | `primitive.space.4 = 16px` |
| **Layer 3 — Semantic Themes** | `semantic.light.*`, `semantic.dark.*` | Pemetaan makna kontekstual dengan paritas kunci 100% dan kalibrasi WCAG/APCA | `--merah`, `--paper`, `--status-ok`, `--focus-ring` |
| **Layer 4 — Component Tokens** | `component.*` | Kontrak dimensi komponen (`button`, `input`, `plate`, `nav`, `table`) | `--btn-min-height: 44px`, `--nav-horizon: 4px` |
| **Layer 5 — Experience Patterns** | `experience.*` | Metadata pola khas AVATAR (`tactilePress`, `splitShutter`, `instrumentBay`, `editorialSpecimen`) | `experience.tactilePress.radius = 0px` |

---

## 2. Build, Drift Guard & Testing Workflow

```bash
# 1. Compile tokens.json -> tokens.css + src/tokens.ts
npm run tokens:build

# 2. CI / Pre-release drift guard (exits non-zero if generated files are stale)
npm run tokens:check

# 3. Run automated DTCG schema, theme parity, and WCAG contrast unit tests
npm run test:ui
```

---

## 3. Governance Rules
1. **No Manual Edits to Generated Files**: `packages/ui/tokens.css` dan `packages/ui/src/tokens.ts` tidak boleh diedit langsung. Seluruh perubahan wajib dimulai di `packages/ui/tokens.json` lalu dikompilasi dengan `npm run tokens:build`.
2. **Zero Unresolved References**: Compiler `scripts/build-tokens.mjs` memvalidasi seluruh referensi `{layer.group.token}` dan mendeteksi referensi melingkar (max depth 12).
3. **Zero Hardcoded Hex in Product Schematics**: `apps/web/components/brand/split-a-graphics.tsx` kini menggunakan `var(--merah)`, `var(--perak)`, `var(--surface-obsidian)`, `var(--ink-on-dark)`, `var(--muted-on-dark)`, dan `var(--merah-on-dark)`.
4. **Deprecated Legacy Aliases**: `--acid` dan `--orange` hanya dipertahankan sebagai alias `@deprecated` di `tokens.css` demi kompatibilitas aturan eksternal; seluruh markup aktif di `apps/web` telah bermigrasi ke `.merah-dot`, `.button-merah`, dan `var(--merah)`.

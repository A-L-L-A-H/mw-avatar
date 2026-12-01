# AVATAR — LOGO & EMBLEM GUIDELINES

**Single Source of Truth**: `packages/ui/src/icons.tsx` (`AvatarMarkGlyph`) & `apps/web/components/brand/avatar-logo.tsx` (`AvatarMark`, `AvatarLogo`)  
**Interactive Specimen**: `/id/brand-studies#logo-matrix` & `/en/brand-studies#logo-matrix`

---

## 1. Anatomy of the Two-Tone `22°` Split-A
Emblem AVATAR dibangun di atas kanvas koordinat `48 × 48` dengan pembelahan horizontal presisi di `y = 24`:
- **Upper 50% (Sang Saka Merah)**: `#CE1126` (Standard / Archival Light) atau `#E51932` (Reversed / Obsidian Dark).
- **Lower 50% (Perak Kapur)**: `#E6E2D8` (Standard) atau `#ECE8DF` (Reversed). *(Catatan Audit Prompt 03: nilai lama `#D8D3C8` yang sempat tercecer di `avatar-logo.tsx` dan `build-brand-pack.mjs` telah dihapus total dan disatukan ke `#E6E2D8`.)*
- **Structural Hairline Contour**: Stroke `1.45px` `#111214` (Standard) atau `0.9px` `#0D0E10` (Reversed) memastikan paruh Perak Kapur tetap terbaca tegas di atas kertas terang maupun gelap.
- **22° Horizon Crossbar**: Palang penghubung `M16.1 26.8h20.4v6.8H12.9l3.2-6.8Z` dengan aksen ujung kanan Merah (`width="4.4"`) mengunci kedua paruh.

---

## 2. Approved Variants (`AvatarMarkVariant`)

| Variant | Prop | Surface Context | Palette Spec |
| :--- | :--- | :--- | :--- |
| **Standard** | `variant="standard"` | Archival Paper (`#FAF9F7`), Surface (`#F2F0EC`), White | Top `#CE1126`, Bot `#E6E2D8`, Bar `#111214`, Contour `1.45px` |
| **Reversed** | `variant="reversed"` | Obsidian (`#111214`), Dark Paper (`#0F1012`), Dark Panels | Top `#E51932`, Bot `#ECE8DF`, Bar `#FFFFFF`, Contour `0.9px` |
| **Mono-Ink** | `variant="mono-ink"` | Risograph 1-color print, rubber stamps, thermal receipts | Fill `#111214`, Bar knockout `#FAF9F7`, No contour |
| **Mono-White** | `variant="mono-white"` | Crimson seal (`#CE1126`), dark embossed headers | Fill `#FFFFFF`, Bar knockout `#111214`, No contour |
| **Compact** | `variant="compact"` (auto when `size <= 20`) | `16px–20px` favicons, browser tabs, micro badges | Thickened crossbar (`8px` height), contour removed for optical crispness |

---

## 3. Lockup, Clearspace & Minimum Sizes
- **Primary Lockup (`AvatarLogo`)**: `AvatarMarkGlyph` (`size={32}`) + gap `11px` + wordmark `AVATAR.` dalam `Barlow Condensed 900` (`30px`, tracking `-0.03em`) dengan titik akhir `.` berwarna `var(--merah)`.
- **Minimum Clearspace**: Minimal setara `1×` tinggi palang Split-A (`~25%` lebar emblem) di keempat sisi tanpa elemen teks atau garis lain masuk.
- **Minimum Sizes**:
  - Digital Lockup (dengan wordmark): minimal tinggi emblem `24px`.
  - Standalone Mark (Standard/Reversed): minimal `24px × 24px`.
  - Favicon / Micro Icon (`compact`): minimal `16px × 16px` (otomatis mengaktifkan geometri `compact`).
- **Unique SVG ClipPath Rule**: Setiap render multipel `AvatarMarkGlyph` di satu halaman wajib meneruskan `idPrefix` unik agar `<clipPath>` tidak saling menimpa di DOM.

---

## 4. Strict Misuse Rules (Don'ts)
1. Jangan pernah memutar, meregangkan rasio aspek, atau memiringkan emblem selain geometri bawaan `22°`.
2. Jangan pernah menempatkan emblem di dalam kapsul bulat (`border-radius: 50%`) atau drop-shadow kabur.
3. Jangan mengganti paruh bawah Perak Kapur (`#E6E2D8`) dengan abu-abu dingin atau putih polos tanpa kontur di atas background putih.
4. Jangan memakai varian `standard` (palang `#111214`) di atas permukaan obsidian gelap — selalu gunakan `reversed` atau `mono-white`.

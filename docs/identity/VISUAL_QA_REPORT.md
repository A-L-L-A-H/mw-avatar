# AVATAR — VISUAL QA REPORT (REAL BROWSER AUDIT)

**Verification Tool**: Headless Chromium via `playwright-cli` against live Next.js server (`http://localhost:3000`)  
**Routes Inspected**: `/id/brand-studies?autostart=1` (Identity Specimen Sheet) & `/id?autostart=1` (Home)  
**Viewports**: Desktop `1440 × 900` (Light & Dark) + Mobile `390 × 844`

---

## 1. Round 1 — Initial Inspection & Defects Found

### Automated DOM & Token Telemetry (Round 1)
- Computed `--merah`: `#ce1126` (Light) | `--perak`: `#e6e2d8` (Canonical verified) | `--radius-strict`: `0px`
- Dark Mode Computed: `--paper`: `#0f1012` | `--merah-on-dark`: `#ff5a6a` | `--tracking-body`: `.01em`
- Horizontal Overflow: `0px` (Desktop `1440px`, Home `1440px`, Mobile `390px`)
- Broken Images: `0` | Console Errors: `0` | Warnings: `0` | Touch Target Failures (`< 43px`): `0`
- Screenshots Captured:
  - `.playwright-cli/p3-r1-specimen-desktop-light.png`
  - `.playwright-cli/p3-r1-specimen-desktop-dark.png`
  - `.playwright-cli/p3-r1-home-desktop-light.png`
  - `.playwright-cli/p3-r1-specimen-mobile-light.png`

### Real Visual Defects Identified from Round 1 Screenshots
1. **[HIGH] Dark Mode Contrast Drop in Optical Scale Ladder**: Pada `p3-r1-specimen-desktop-dark.png`, emblem `64px–16px` di dalam `.specimen-scale-strip` menggunakan `variant="standard"` (palang `#111214`) di atas permukaan gelap `--surface` (`#18191D`), sehingga palang silang emblem tenggelam ke latar belakang gelap.
2. **[MEDIUM] Orphan Hyphenation on Section 01 Heading**: Judul `SISTEM EMBLEM SPLIT-A & UJI UKURAN MINIMUM` terpotong tepat di tanda hubung (`SPLIT-` di baris 1, `A & UJI...` di baris 2).
3. **[MINOR] Mobile Scale Row Alignment**: Pada lebar `390px`, jarak `gap: 32px` di `.specimen-scale-row` mendorong `16px · compact` sendirian ke baris bawah dengan jarak tidak proporsional.

---

## 2. Fixes Applied Between Round 1 and Round 2
1. **Dual Light/Dark Optical Size Ladder**: Mengubah tangga ukuran optik di `identity-specimen.tsx` menjadi dua pelat terpisah (`.specimen-scale-dual`): satu pelat `strip-light` (`#FAF9F7` + `standard`/`compact`) dan satu pelat `strip-dark` (`#111214` + `reversed`) sehingga keterbacaan `64px → 16px` terjamin kontrasnya di tema Light maupun Dark.
2. **Non-Breaking Hyphen**: Mengganti tanda hubung biasa pada `SPLIT-A` menjadi non-breaking hyphen (`\u2011`) agar `SPLIT‑A` selalu tampil utuh di satu baris.
3. **Tightened Scale Row Flex Spacing**: Mengubah `gap: 16px` + `justify-content: space-between` pada `.specimen-scale-row` dan menumpuk `.specimen-scale-dual` ke 1 kolom pada `<= 1080px`.

---

## 3. Round 2 — Post-Fix Verification (Final Pass)

### Automated DOM & Interactive State Verification (Round 2)
- Screenshots Captured:
  - `.playwright-cli/p3-r2-specimen-desktop-light.png`
  - `.playwright-cli/p3-r2-specimen-desktop-dark.png`
  - `.playwright-cli/p3-r2-specimen-mobile-light.png`
- Interactive Checks Verified Live:
  - Klik tab `DARK · OBSIDIAN` (`aria-selected="true"`) memperbarui 9 swatch warna dan rasio kontras secara langsung.
  - Klik tombol state `ALERT` mengubah `AvatarNotice` ke `data-tone="alert"` (`ALERT · BOUNDARY GUARD`) dan `AvatarInstrumentBay` ke `FAULT SIMULATION`.
  - Klik tombol state `EMPTY` (terverifikasi pada Round 1 Dark capture) merender `AvatarEmptyState` dengan tombol pemulihan `Muat Contoh Data`.
- Visual Verification Results:
  - `SISTEM EMBLEM SPLIT‑A` tampil utuh di baris 1, `& UJI UKURAN MINIMUM` di baris 2 (Light, Dark, Mobile).
  - Dual Light & Dark Optical Ladders terbaca sangat tajam di kedua tema (`dualLadders: 2`).
  - Horizontal Overflow: **0px** (Desktop `1440px` & Mobile `390px`).
  - Broken Images: **0** | Console Errors: **0** | Warnings: **0**.

---

## 4. Residual Risks / Follow-Up Notes for Prompt 04
- Sebagian gaya legacy di `apps/web/app/globals.css` (seperti aturan lama halaman sub-route yang masih mereferensikan alias `@deprecated var(--orange)` / `var(--acid)`) aman secara visual karena sudah diarahkan ke `var(--merah)` / `var(--merah-on-dark)`, namun disarankan untuk dibersihkan tuntas saat refactor halaman produk di Prompt 04.
- Pembuatan ulang 19 file PNG fisik di `apps/web/public/brand/pack/` via `node scripts/build-brand-pack.mjs` dapat dijalankan kembali kapan saja bila ingin menyinkronkan file PNG statis ke `#E6E2D8` (skrip generator sudah diperbarui).

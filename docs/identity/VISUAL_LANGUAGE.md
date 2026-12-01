# AVATAR — VISUAL LANGUAGE SPECIFICATION

**Direction**: Direction A — **Tactile Press & Telemetry Bench** (`06°S` Editorial Hardware Instrument)  
**Token Version**: `3.0.0` (`packages/ui/tokens.json`)

---

## 1. Visual World & Material Metaphor
Dunia visual AVATAR dibangun dari pertemuan dua material nyata di bengkel sistem:
1. **Archival Risograph Press Sheet (Light Canvas `#FAF9F7` / Surface `#F2F0EC`)**: Kertas cetak hangat dengan tinta hitam pekat (`#111214`), tinta merah bendera (`#CE1126`), dan sorotan Perak Kapur (`#E6E2D8`). Digunakan untuk narasi editorial, handbook, katalog layanan, dan lembaran spesimen.
2. **Obsidian Telemetry Hardware Chassis (`#111214` / `#0F1012` / `#18191D`)**: Panel instrumen gelap bebas glare `#000000` dengan grid hairline `rgba(247, 246, 244, 0.16)`, angka tabular monospace, dan indikator status berpasangan. Digunakan untuk workbench RADAR, E-ISP, CALO, dan `AvatarInstrumentBay`.

---

## 2. Structural Grammar (The 5 Rules)
1. **Strict `0px` Geometry**: Semua komponen interaktif, container, tabel, dan pelat spesimen menggunakan `border-radius: 0px`. Sudut tajam menyampaikan ketelitian perangkat keras, bukan keramahan generik.
2. **Hairline Architecture (`1px` / `2px` / `4px`)**:
   - `1px` (`--border-hairline`): pemisah sel, tabel, dan bingkai sekunder.
   - `2px` (`--border-structural`): garis kepala pelat (`AvatarSpecimenPlate`, `AvatarNotice` top bar).
   - `4px` (`--border-horizon`): garis horizon Sang Saka Merah di bagian paling atas `.site-header`.
   - **Dilarang**: thick left accent bars (`border-left: 4px solid ...`) karena terlalu klise di template AI. Status callout selalu memakai garis atas `2px` + `AvatarStatusLabel` berpotongan `22°`.
3. **Tactile Press Depth (Hard Ink Offset)**: Kedalaman tidak pernah memakai soft blur shadow. Hover dan active detent menggunakan bayangan cetak solid (`4px 4px 0 var(--ink)` pada light mode; `4px 4px 0 var(--putih)` pada dark mode) dengan translasi `-2px, -2px`.
4. **The `22°` Signature Shear**: Sudut `-22deg` (`--split-angle`) muncul konsisten pada palang Split-A, highlight teks editorial, bar indikator `AvatarStatusLabel`, dan transisi rana halaman (`SplitShutter`). Sudut komplementernya `-68deg` (`--split-slash-angle`) digunakan untuk slash struktural.
5. **Print Registration & Datum Markers**: Setiap halaman dan pelat utama dibuka dengan `AvatarSectionKicker` (`01 · LABEL` di kiri, koordinat/metadata teknis di kanan) serta penanda cetak `06°S · WIB` agar ritme membaca selalu terjangkar.

---

## 3. Anti-Slop Prohibitions
- **Zero Pills**: Dilarang memakai badge/tag kapsul `border-radius: 9999px` untuk metadata statis. Gunakan `AvatarStatusLabel` (bar miring `22°` + teks mono).
- **Zero Pulsing Decorative Dots**: Dilarang menggunakan titik animasi `animate-pulse` palsu di samping teks "ONLINE" atau "LIVE".
- **Zero Code-Comment Prefixes**: Dilarang menulis `//` di depan judul atau label UI. Gunakan `·` (`01 · MATRIKS LOGO`).
- **Zero Uncalibrated Neon**: Aksen merah di dark mode wajib memakai `--merah-on-dark` (`#FF5A6A`) untuk teks/border kecil agar lulus kontras WCAG AA tanpa halasi mata.

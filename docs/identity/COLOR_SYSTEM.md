# AVATAR — COLOR SYSTEM & CONTRAST SPECIFICATION

**Single Source of Truth**: `packages/ui/tokens.json` (compiled to `packages/ui/tokens.css` & `packages/ui/src/tokens.ts`)  
**Automated Contrast Guard**: `packages/ui/src/__tests__/tokens.test.ts` (verified via `npm run test:ui`)

---

## 1. Brand Foundation Palette (Layer 1)

| Name | Token | Hex | Cultural & Functional Meaning |
| :--- | :--- | :--- | :--- |
| **Sang Saka Merah** | `--merah` (light) | `#CE1126` | Nyali teknis, sinyal aksi utama, garis horizon atas |
| **Sang Saka Merah (Dark)** | `--merah` (dark) | `#E51932` | Merah bendera terkompensasi luminansi untuk mode gelap |
| **Merah Deep** | `--merah-deep` | `#9E0B1C` / `#B80D22` | State hover/pressed tombol Merah |
| **Merah On Dark** | `--merah-on-dark` | `#FF5A6A` | Teks & garis aksen merah ber-kontras AA di atas obsidian |
| **Perak Kapur** | `--perak` | `#E6E2D8` / `#ECE8DF` | Paruh bawah emblem Split-A & highlight risograph hangat |
| **Archival Paper** | `--paper` (light) | `#FAF9F7` | Kanvas utama hangat bebas silau putih dingin `#FFFFFF` |
| **Bench Surface** | `--surface` (light) | `#F2F0EC` | Kartu, area sekunder, dan header spesimen |
| **Obsidian Ink** | `--ink` (light) / `--surface-obsidian` | `#111214` | Tinta tipografi utama & sasis perangkat keras gelap |
| **Obsidian Paper** | `--paper` (dark) | `#0F1012` | Kanvas mode gelap (menghindari kontras berlebih pure `#000000`) |
| **Obsidian Elevated** | `--surface` (dark) | `#18191D` | Panel & kartu sekunder mode gelap |

---

## 2. Verified WCAG 2.1 Contrast Ledger
Seluruh rasio di bawah ini divalidasi secara otomatis setiap kali `npm run test:ui` dijalankan:

### Light Mode (vs Archival Paper `#FAF9F7`)
| Token | Hex | Target Surface | Measured Ratio | Grade |
| :--- | :--- | :--- | :--- | :--- |
| `--ink` | `#111214` | `#FAF9F7` | **17.8:1** | AAA |
| `--muted` | `#4A4C52` | `#FAF9F7` | **8.2:1** | AAA |
| `--dust` | `#66686E` | `#FAF9F7` | **5.3:1** | AA+ |
| `--merah` | `#CE1126` | `#FAF9F7` | **5.5:1** | AA+ |
| `--putih` on `--merah` | `#FFFFFF` | `#CE1126` | **5.8:1** | AA+ |
| `--status-ok` | `#166534` | `#FAF9F7` | **7.0:1** | AAA |
| `--status-warn` | `#9A5800` | `#FAF9F7` | **5.4:1** | AA+ |
| `--status-alert` | `#CE1126` | `#FAF9F7` | **5.5:1** | AA+ |
| `--status-info` | `#1E3A5F` | `#FAF9F7` | **10.9:1** | AAA |

### Dark Mode (vs Obsidian Paper `#0F1012`)
| Token | Hex | Target Surface | Measured Ratio | Grade |
| :--- | :--- | :--- | :--- | :--- |
| `--ink` | `#F7F6F4` | `#0F1012` | **17.6:1** | AAA |
| `--muted` | `#CBCCD2` | `#0F1012` | **11.9:1** | AAA |
| `--dust` | `#A5A7AD` | `#0F1012` | **7.9:1** | AAA |
| `--merah-on-dark` | `#FF5A6A` | `#0F1012` | **6.1:1** | AA+ |
| `--merah-on-dark` on `--surface` | `#FF5A6A` | `#18191D` | **5.5:1** | AA+ |
| `--putih` on `--merah` | `#FFFFFF` | `#E51932` | **4.6:1** | AA |
| `--status-ok` | `#4ADE80` | `#0F1012` | **11.2:1** | AAA |
| `--status-warn` | `#F5B942` | `#0F1012` | **10.8:1** | AAA |
| `--status-alert` | `#FF5A6A` | `#0F1012` | **6.1:1** | AA+ |
| `--status-info` | `#7DD3FC` | `#0F1012` | **11.7:1** | AAA |

---

## 3. Operational Color Rules
1. **Never Hue-Only Status**: Setiap warna status (`--status-ok`, `--status-warn`, `--status-alert`, `--status-info`) wajib dipasangkan dengan teks eksplisit dan bar `22°` (`AvatarStatusLabel`) agar pengguna buta warna tetap memahami status 100%.
2. **Obsidian Instrument Isolation**: Panel `AvatarInstrumentBay` dan skema SVG (`RadarSchematic`, `EispSchematic`, `CaloSchematic`) selalu memakai token `--surface-obsidian`, `--ink-on-dark`, `--muted-on-dark`, dan `--merah-on-dark` sehingga kontrasnya tetap akurat saat situs berpindah antara tema Light dan Dark.
3. **Deprecation Policy**: Variabel lama `--acid` dan `--orange` telah ditandai `@deprecated` di `tokens.css` (diarahkan ke `var(--merah)` / `var(--merah-on-dark)`). Seluruh kelas baru wajib menggunakan `.merah-dot`, `.button-merah`, dan `var(--merah)`.

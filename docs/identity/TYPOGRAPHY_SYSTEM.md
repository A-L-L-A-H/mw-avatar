# AVATAR — TYPOGRAPHY SYSTEM SPECIFICATION

**Font Loading**: `next/font/google` di `apps/web/app/layout.tsx` dengan CSS variables `--font-barlow`, `--font-ibm-sans`, `--font-ibm-mono`  
**Token Layer**: `packages/ui/tokens.json` → `primitive.typography`

---

## 1. Three-Voice Type Architecture

| Role | Font Family | Weights Loaded | Purpose |
| :--- | :--- | :--- | :--- |
| **Display (`--display`)** | `Barlow Condensed` | `700`, `800`, `900` | Hero headlines, section titles, display metrics, `AVATAR.` wordmark |
| **Editorial Body (`--sans`)** | `IBM Plex Sans` | `400`, `500`, `600`, `700` | Narasi panjang, panduan onboarding, deskripsi layanan, formulir |
| **Telemetry Mono (`--mono`)** | `IBM Plex Mono` | `400`, `500`, `600`, `700` | Kicker (`01 · LABEL`), koordinat `06°S`, log MikroTik, kuota CALO, tombol, kode status |

---

## 2. Type Scale & Line-Height Tokens

| Token | CSS Variable | Value | Line Height | Tracking | Usage |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Hero | `--type-hero` | `clamp(54px, 7.6vw, 112px)` | `0.92` (`--leading-display`) | `-0.025em` | Hero H1 homepage |
| H1 | `--type-h1` | `64px` | `0.96` | `-0.025em` | Subpage `PageIntro` H1 |
| H2 | `--type-h2` | `42px` (`clamp(30px, 3.6vw, 48px)`) | `0.96–1.02` | `-0.02em` | Section headers |
| H3 | `--type-h3` | `26px` | `1.05` | `-0.015em` | Card titles, empty states |
| Lead | `--type-lead` | `19px` | `1.45` | `0em` | Intro paragraphs |
| Body | `--type-body` | `16px` | `1.62` (`--leading-body`) | `0em` / `0.01em` (dark) | Standard prose (max `64ch`) |
| Body Small | `--type-body-sm` | `14px` | `1.55` | `0em` / `0.01em` (dark) | Card descriptions, notices |
| Label | `--type-label` | `12px` | `1.45` | `+0.04em` | Buttons, text links, nav items |
| Caption | `--type-caption` | `11px` | `1.45` | `+0.06em` | Kicker labels, status badges |
| Micro | `--type-micro` | `10px` | `1.4` | `+0.08em` | Specimen headers, metric labels |

---

## 3. Optical & Multilingual Craft Rules
1. **Balanced Display Wrapping**: Seluruh `h1`, `h2`, dan `.specimen-type-display` memakai `text-wrap: balance` sehingga baris headline tidak menyisakan kata yatim. Istilah berhubung tanda hubung seperti `SPLIT‑A` memakai non-breaking hyphen (`\u2011`).
2. **Tabular Numerals Everywhere Data Lives**: `font-variant-numeric: tabular-nums` wajib diterapkan pada `.avatar-metric-value`, `.specimen-type-mono`, tabel admin, angka kuota RPM, latensi `ms`, dan nominal `IDR` agar kolom angka sejajar vertikal.
3. **Dark-Mode APCA Tracking Compensation**: Saat `:root[data-theme='dark']` aktif, `--tracking-body` otomatis bergeser dari `0em` ke `0.01em` untuk mencegah halasi cahaya teks terang di atas permukaan obsidian `#0F1012`.
4. **Measure Discipline**: Paragraf narasi dibatasi maksimal `64ch` (`--size-measure-max`) agar nyaman dibaca di layar `1440px` maupun `1920px`.
5. **Bilingual Parity (`id` / `en`)**: Karena teks Bahasa Indonesia rata-rata 15–20% lebih panjang dari Bahasa Inggris, `Barlow Condensed` memungkinkan headline Bahasa Indonesia tetap padat tanpa pecah layout.

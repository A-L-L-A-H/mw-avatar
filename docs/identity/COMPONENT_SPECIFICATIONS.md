# AVATAR — COMPONENT SPECIFICATIONS (`@avatar/ui`)

Seluruh komponen di `packages/ui/src/primitives.tsx` mengikuti aturan mutlak: `border-radius: 0px`, `min-height: 44px` untuk target sentuh interaktif, `focus-visible` ring kontras tinggi, dan bebas pill dekoratif.

---

## 1. `AvatarSectionKicker`
- **Purpose**: Penanda pembuka setiap seksi editorial/operasional.
- **Props**: `{ left: string; right?: string; className?: string }`.
- **Formatting Rule**: Wajib menggunakan titik tengah `·` (`01 · CARA MAIN KAMI`), dilarang memakai `/` atau `//`.

## 2. `AvatarButton`
- **Purpose**: Tombol aksi taktil `0px` dengan hard ink press offset.
- **Props**: `ButtonHTMLAttributes<HTMLButtonElement>` + `{ tone?: 'primary' | 'dark' | 'merah' | 'ghost'; loading?: boolean; loadingLabel?: string }`.
- **States Verified**:
  - **Default**: Border `1px`, tinggi minimal `44px`, font `IBM Plex Mono 600`.
  - **Hover**: Pergeseran taktil + solid shadow `4px 4px 0 var(--ink)` (light) / `#FFFFFF` (dark).
  - **Focus-Visible**: Outline tegas `2px solid var(--focus-ring)`.
  - **Loading**: `aria-busy="true"`, disabled otomatis, menampilkan `.avatar-btn-spinner` kotak berputar + `loadingLabel`.
  - **Disabled**: `opacity: 0.45`, `cursor: not-allowed`, hover shadow dimatikan.

## 3. `AvatarStatusLabel`
- **Purpose**: Pengganti pill badge untuk status operasional nyata.
- **Props**: `{ label: string; tone?: 'neutral' | 'ok' | 'warn' | 'alert' | 'accent' | 'info'; className?: string }`.
- **Anatomy**: Bar miring `-22deg` (`8px × 2px`) + teks mono uppercase. Tidak pernah mengandalkan warna saja.

## 4. `AvatarMetricCell`
- **Purpose**: Sel angka telemetri & KPI dengan perataan vertikal presisi.
- **Props**: `{ label: string; value: string | number; note?: string; tone?: StatusTone }`.
- **Typography**: Nilai memakai `Barlow Condensed 800`, `34px`, `font-variant-numeric: tabular-nums`.

## 5. `AvatarSpecimenPlate`
- **Purpose**: Wadah pelat cetak archival dengan header serial dan footer datum.
- **Props**: `{ serial: string; meta?: string; footerLeft?: string; footerRight?: string; children: ReactNode }`.
- **Anatomy**: Border `1px`, garis kepala struktural `2px solid var(--ink)`, strip header `--surface`, body fleksibel, strip footer opsional.

## 6. `AvatarInstrumentBay`
- **Purpose**: Sasis obsidian ber-kontras tinggi untuk kontrol dan pembacaan telemetri.
- **Props**: `{ kicker: string; status?: string; tone?: StatusTone; children: ReactNode }`.
- **Anatomy**: Background `var(--surface-obsidian)`, garis atas `3px solid var(--merah)`, header `--surface-obsidian-elevated` dengan `AvatarStatusLabel` terkalibrasi dark surface.

## 7. `AvatarNotice`
- **Purpose**: Notifikasi/peringatan inline yang aksesibel.
- **Props**: `{ tone?: StatusTone; title: string; children: ReactNode }`.
- **Accessibility**: Otomatis menetapkan `role="alert"` untuk `warn`/`alert` dan `role="status"` untuk `neutral`/`ok`/`info`. Menggunakan top bar `2px` berwarna semantik (zero thick left borders).

## 8. `AvatarEmptyState`
- **Purpose**: Keadaan kosong jujur saat data/perangkat belum terhubung.
- **Props**: `{ kicker: string; title: string; description: string; action?: ReactNode }`.
- **Anatomy**: Border `1px dashed`, `text-wrap: balance` pada judul, maksimal `48ch` pada deskripsi, tombol pemulihan jelas.

## 9. `AvatarDivider`
- **Purpose**: Pemisah struktural `1px` dengan cap teks mono opsional (`role="separator"`).

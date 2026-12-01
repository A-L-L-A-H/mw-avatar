# AVATAR — ACCESSIBILITY GUIDELINES (WCAG 2.1 AA / AAA & APCA)

---

## 1. Verified Contrast & Color Independence
1. **Automated CI Contrast Guard**: `packages/ui/src/__tests__/tokens.test.ts` menguji seluruh pasangan inti Light & Dark:
   - Primary text (`--ink` vs `--paper`): **17.8:1** (Light) / **17.6:1** (Dark) — WCAG AAA.
   - Body muted text (`--muted` vs `--paper`): **8.2:1** (Light) / **11.9:1** (Dark) — WCAG AAA.
   - Accent text & focus (`--merah` / `--merah-on-dark`): **5.5:1** (Light) / **6.1:1** (Dark) — WCAG AA+.
   - Operational status colors (`ok`, `warn`, `alert`, `info`): semuanya **>= 5.4:1** (Light) dan **>= 6.1:1** (Dark).
2. **Never Color-Only Indicators**: `AvatarStatusLabel` dan `AvatarNotice` selalu memasangkan bar miring `22°` dengan teks status eksplisit (`OK`, `WARN`, `ALERT`, `INFO`).
3. **Dedicated Dual Surface Swatches**: Pada Identity Specimen Sheet, tangga ukuran logo ditampilkan di atas latar Archival Light (`#FAF9F7`) dan Obsidian Dark (`#111214`) terpisah agar emblem tidak pernah kehilangan kontras saat pengguna mengganti tema situs.

---

## 2. Keyboard, Focus & ARIA Landmarks
1. **Skip Link**: Setiap halaman menyediakan tautan lompat langsung (`Langsung ke isi utama` → `#main-content`).
2. **Visible Focus Ring**: Seluruh elemen fokus menampilkan outline `2px solid var(--focus-ring)` (`#CE1126` Light / `#FF5A6A` Dark) tanpa pernah menghapus outline tanpa pengganti.
3. **Semantic Live Roles**:
   - `AvatarNotice` memakai `role="alert"` untuk `warn`/`alert` dan `role="status"` untuk `ok`/`info`/`neutral`.
   - `AvatarButton` saat `loading={true}` menetapkan `aria-busy="true"` dan menonaktifkan klik ganda.
   - Mode token pada Specimen Sheet memakai pola `role="tablist"` / `role="tab"` + `aria-selected`.
   - `AvatarDivider` memakai `role="separator"`.
4. **Motion Safety (`prefers-reduced-motion: reduce`)**: Seluruh animasi CSS dan `motion/react` otomatis direduksi/dimatikan jika pengguna mengaktifkan preferensi kurangi gerak di OS.
5. **Image Hygiene**: Semua `<Image>` Next.js menyertakan `alt` deskriptif dwibahasa dan `referrerPolicy="no-referrer"`.

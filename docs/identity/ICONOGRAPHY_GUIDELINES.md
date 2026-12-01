# AVATAR — ICONOGRAPHY GUIDELINES

**Dual-Tier Architecture**:
- **Tier 1 — Universal UI Chrome (`lucide-react`)**: Navigasi, aksi standar, dan kontrol antarmuka umum (`ArrowUpRight`, `Search`, `Menu`, `X`, `Copy`, `Check`, `Download`, `Sun`, `Moon`, `Play`) agar pengguna langsung paham tanpa beban kognitif baru.
- **Tier 2 — Bespoke AVATAR `22°` Technical & Brand Glyphs (`packages/ui/src/icons.tsx`)**: Emblem utama Split-A dan 6 simbol produk/datum orisinal yang digambar pada grid `24 × 24` dengan sudut tajam `0px` dan potongan sudut `22°`.

---

## 1. Custom `22°` Glyph Inventory (`@avatar/ui`)

| Component | Grid & Stroke | Signature Detail | Semantic Role |
| :--- | :--- | :--- | :--- |
| `AvatarMarkGlyph` | `48 × 48` viewBox, `1.45px` contour | Two-tone Merah/Perak + `22°` crossbar | Brand emblem (`standard`, `reversed`, `mono-ink`, `mono-white`, `compact`) |
| `SplitSlashGlyph` | `24 × 24`, `1.5px` | `68°/22°` crimson slash + datum rule | Structural editorial divider |
| `RadarPulseGlyph` | `24 × 24`, `1.5px` | Reticle box + `22°` red probe beam | `FILE 001` — RADAR passive telemetry |
| `EispLedgerGlyph` | `24 × 24`, `1.5px` | Top crimson header bar + QRIS corner block | `FILE 002` — E-ISP portable billing |
| `CaloSwitchGlyph` | `24 × 24`, `1.5px` | 1-to-3 MoE multi-lane switchboard | `FILE 003` — CALO public MoE router |
| `DatumCrosshairGlyph` | `24 × 24`, `1.2–1.4px` | Print registration crosshair + red center | `06°S` coordinate & print plate mark |
| `ShutterMarkGlyph` | `24 × 24`, solid + `0.22` tint | Two-tone horizontal shutter split by `22°` bar | Kinetic transition & workshop press seal |

---

## 2. Construction & Accessibility Rules
1. **Strict Rectilinear Corners**: Tidak ada `strokeLinecap="round"` atau `rx`/`ry` membulat pada simbol teknis AVATAR. Semua sambungan sudut memakai miter tajam.
2. **CurrentColor + Token Accent**: Seluruh simbol teknis menerima `currentColor` untuk rangka dan default `accent = 'var(--merah)'` agar otomatis beradaptasi pada Light dan Dark mode.
3. **Accessibility Semantics**:
   - `AvatarMarkGlyph` (standalone emblem) membawa `role="img"` dan `aria-label="AVATAR Split A mark"` (dapat dioverride lewat prop `label`).
   - Simbol dekoratif atau pendamping teks (`RadarPulseGlyph`, dll.) membawa `aria-hidden="true"` agar pembaca layar tidak membacakan label ganda.
4. **Live Specimen Preview**: Seluruh 6 glyph dapat diinspeksi langsung pada ukuran `36px` dan `20px` di `/id/brand-studies#iconography`.

# AVATAR — RESPONSIVE & LAYOUT GUIDELINES

**Verified Viewports**: Desktop `1440 × 900`, Tablet `<= 1080px`, Mobile `390 × 844`  
**Zero Horizontal Overflow Contract**: `document.documentElement.scrollWidth - window.innerWidth === 0` di seluruh breakpoint.

---

## 1. Grid & Breakpoint Matrix

| Breakpoint | Trigger | Layout Transformation |
| :--- | :--- | :--- |
| **Wide Desktop** | `> 1080px` | 4-kolom Logo Matrix, 3-kolom Color Swatch & Glyph Grid, 2-kolom Dual Optical Scale Ladder, 2-kolom Component Bench (`1.15fr / 0.85fr`), 3-zona Top Navigation Bar |
| **Tablet / Narrow Desktop** | `<= 1080px` | 2-kolom Logo Matrix, 2-kolom Swatch & Glyph Grid, 1-kolom Dual Optical Ladder & Component Bench |
| **Mobile** | `<= 720px` (verified `390px`) | 1-kolom penuh untuk kartu, metrik, dan motion track; header beralih ke drawer mobile + kontrol ringkas (`EN/ID`, tema, menu); seluruh tombol & tab mempertahankan tinggi minimal `44px` |

---

## 2. Mobile Craft Rules
1. **44px Touch Target Floor**: Setiap tombol `.button`, `.specimen-tab`, kontrol tema, dan tautan navigasi mobile memiliki `min-height: 44px` (`--size-touch-min`).
2. **Fluid Typography Without Overflow**: Display headline memakai `clamp(54px, 7.6vw, 112px)` dan `clamp(30px, 3.6vw, 48px)` dengan `text-wrap: balance` sehingga tetap gagah di `390px` tanpa meluber ke kanan.
3. **Single-Line Controls**: Label tab, status bar, dan tombol memakai `white-space: nowrap` dengan container `flex-wrap: wrap` sehingga tidak pernah patah canggung di tengah kata.
4. **No Horizontal Scroll Leakage**: Tabel data operasional dibungkus kontainer scroll terisolasi, sedangkan grid halaman utama tidak pernah menyebabkan scroll horizontal pada dokumen.

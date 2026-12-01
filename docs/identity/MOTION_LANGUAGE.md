# AVATAR — MOTION LANGUAGE SPECIFICATION

**Animation Engine**: `motion/react` (`MotionConfig reducedMotion="user"`) + CSS Token Transitions  
**Interactive Bench**: `/id/brand-studies#component-bench` (Obsidian Motion Cadence Tester)

---

## 1. Kinetic Philosophy — "Mechanical Detent & Print Shutter"
Gerak di AVATAR meniru dua referensi fisik nyata: **detent sakelar perangkat keras** (cepat, presisi, tanpa pantulan karet yang lebay) dan **rana mesin cetak risograph `22°`** (sapuan tegas, berhenti bersih).

- **Dilarang**: efek bounce kartun berlebih, animasi latar belakang mengambang tanpa henti, paralaks berat yang membuat pusing, atau splash screen blokir berdurasi panjang.

---

## 2. Duration & Easing Tokens (`packages/ui/tokens.json`)

| Token | CSS Variable | Value | Role |
| :--- | :--- | :--- | :--- |
| Instant | `--motion-instant` | `90ms` | Active press detent (`whileTap`), micro toggle |
| Snap | `--motion-snap` | `160ms` | Button hover offset, tab switch, link opacity, swatch lift |
| Press | `--motion-press` | `240ms` | Panel expand, dropdown, notice entrance |
| Shutter | `--motion-shutter` | `420ms` | `SplitShutter` route transition & 22° bar sweep |
| Editorial | `--motion-editorial` | `560ms` | Hero headline reveal (`LivingHeroHeadline`) |

| Easing | CSS Variable | Cubic-Bezier | Behavior |
| :--- | :--- | :--- | :--- |
| Mechanical | `--ease-mechanical` | `cubic-bezier(0.16, 1, 0.3, 1)` | Fast attack, razor-crisp deceleration with zero overshoot |
| Detent | `--ease-detent` | `cubic-bezier(0.2, 0, 0, 1)` | Tactile button press and state change |
| Exit | `--ease-exit` | `cubic-bezier(0.4, 0, 1, 1)` | Rapid, decisive dismissal of modals/banners |

---

## 3. Signature Choreographies
1. **Living Hero Headline (`apps/web/components/brand/avatar-motion.tsx`)**: Baris-baris `Barlow Condensed` masuk bertahap dengan `y: 20 -> 0` dan `opacity: 0 -> 1` memakai kurva `[0.16, 1, 0.3, 1]`.
2. **Split-A Monolith Stamp (`SplitAMonolith`)**: Klik pelat Split-A memicu micro-kick spring (`stiffness: 460, damping: 24`) dan menggeser motto bengkel; hover menggeser palang `22°` sebesar `+6px`.
3. **Tactile Press Offset**: Hover tombol dan kartu swatch mengangkat elemen `translate(-2px, -2px)` dengan bayangan tinta keras `4px 4px 0 var(--ink)`.
4. **Reduced Motion Compliance (`prefers-reduced-motion: reduce`)**:
   - `apps/web/app/globals.css` memaksa `animation-duration: 0.01ms !important`, `transition-duration: 0.01ms !important`, dan menghentikan `.principle-track` marquee.
   - `MotionConfig` di `apps/web/components/site-shell.tsx` menghormati preferensi sistem pengguna secara global.

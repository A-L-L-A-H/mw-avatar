# AVATAR — Responsive & Cross-Viewport Validation

**Last Verified**: 2026-12-01  
**Tooling**: Real Chromium via `playwright-cli` against `http://localhost:3000`  
**Viewports Tested**: Desktop (`1440×900`) and Mobile (`390×844`)

---

## 1. Viewport Measurement Matrix

| Route | Viewport | `scrollWidth` | `innerWidth` | Horizontal Overflow | Console Errors / Warnings | Interactive State Verified |
| --- | --- | --- | --- | --- | --- | --- |
| `/id/products/calo` | `1440×900` | `1440` | `1440` | **No (`false`)** | `0 / 0` | Live SSE stream completed, TPM meter rendered, 5 aliases aligned |
| `/id/products/radar` | `1440×900` | `1440` | `1440` | **No (`false`)** | `0 / 0` | Report tab CSV + Privacy Anonymize (`HOST-01`, `MAC-REDACTED`) verified |
| `/id/products/e-isp` | `1440×900` | `1440` | `1440` | **No (`false`)** | `0 / 0` | Net/MDR KPI, Cash payment + Tech Cash settlement, 2-Phase Dry-Run + Rollback panel verified |
| `/id/contact` | `1440×900` | `1440` | `1440` | **No (`false`)** | `0 / 0` | ContactForm + Zero-PII `Cek Status Inquiry` card + inline validation verified |
| `/id/admin` | `1440×900` | `1440` | `1440` | **No (`false`)** | `0 / 0` | Auth Gate rendered cleanly |
| `/id` | `390×844` | `390` | `390` | **No (`false`)** | `0 / 0` | Mobile hero, nav toggle, and marquee clipped cleanly |
| `/id/products/calo` | `390×844` | `390` | `390` | **No (`false`)** | `0 / 0` | Verified **with live streamed trace table row populated** after CSS fix |
| `/id/products/radar` | `390×844` | `390` | `390` | **No (`false`)** | `0 / 0` | Workbench reflows vertically with zero clipping |
| `/id/products/e-isp` | `390×844` | `390` | `390` | **No (`false`)** | `0 / 0` | KPI strip stacks 1-column; preset buttons wrap cleanly |
| `/id/contact` | `390×844` | `390` | `390` | **No (`false`)** | `0 / 0` | Form fields and Zero-PII Status Tracker stack 1-column cleanly |
| `/id/admin` | `390×844` | `390` | `390` | **No (`false`)** | `0 / 0` | Auth Gate card fits cleanly inside `390px` viewport |

---

## 2. Responsive Defect Caught & Fixed During Verification

- **Defect (Round 1)**: On `/id/products/calo` at `390×844`, once a completion populated the routing trace table (`.calo-trace-table`), its wrapper `.eisp-table-wrap` lacked horizontal scroll containment, pushing `document.documentElement.scrollWidth` to `801px`.
- **Fix Applied**: Added `.eisp-table-wrap { width: 100%; max-width: 100%; overflow-x: auto; -webkit-overflow-scrolling: touch; }` and `min-width: 0; max-width: 100%;` on `.calo-bottom-panel`, `.calo-traces-wrap`, and `.calo-integrate-wrap` in `/apps/web/app/globals.css`.
- **Re-Verification (Round 2)**: Rebuilt, restarted dev server, triggered a live CALO SSE stream at `390×844` so `traceRows === 1`, and confirmed `scrollWidth: 390, innerWidth: 390, overflow: false` with zero console errors.

# AVATAR Web — Brand and Design Audit

**Audited commit:** `09496ba4d6232e404281719dbe1c9a01c8c71062`  
**Resolution note (2026-12-03):** the P1 palette and signature findings below were resolved by approving the implemented direction — see D-024 in `docs/DECISIONS.md`, and the updated `brand/IDENTITY.md` / `docs/BLUEPRINT.md`. This file remains a historical audit of the pre-decision state; do not re-open those findings.  
**Sources compared:** `docs/BLUEPRINT.md`, `brand/IDENTITY.md`, `brand/VOICE-AND-WEBSITE.md`, `brand/V0-BUILD-PROMPT.md`, `docs/WEBSITE-SPEC.md`, `docs/DECISIONS.md`, `packages/ui/src/tokens.ts`, `packages/ui/tokens.css`, `apps/web/app/globals.css`, `apps/web/components/brand/*`.

## Verdict

The implementation has a coherent, original visual language, but it is a **different brand system** from the approved blueprint. It is not merely a copy mismatch: palette, signature line, product narrative, and homepage hierarchy all diverge. The owner must either restore the approved direction or formally approve the implemented direction and update source-of-truth documents before implementation work continues.

## Major divergences

| Dimension | Approved source of truth | Current implementation | Severity |
|---|---|---|---|
| Primary line | “WE BUILD THE STUFF THAT MAKES THE STUFF WORK.” (`docs/BLUEPRINT.md:6`, `brand/VOICE-AND-WEBSITE.md:13`) | Homepage title “A LITTLE ROGUE, BUILT TO DELIVER” / “AGAK NAKAL, KERJA KELAR” (`apps/web/app/[locale]/page.tsx:15-18`); homepage headline arrays in `apps/web/lib/i18n.ts`. | P1 |
| Signature | “A LITTLE CHAOS. A LOT OF ENGINEERING.” (`docs/BLUEPRINT.md:7`, `brand/IDENTITY.md:8`) | “ROGUE IN STYLE · CALM AT HEART” / “NAKAL DI GAYA · ADEM DI HATI” appears in homepage/manifesto/OG/footer (`apps/web/app/[locale]/page.tsx:80`, `app/opengraph-image.tsx:66`, `site-shell.tsx:340`). | P1 |
| Parent identity | AVATAR — Independent Systems Workshop (`docs/BLUEPRINT.md:4-5`) | “Warung oprek independen dari 06°S” is dominant in metadata/OG (`app/layout.tsx:36-54`, `opengraph-image.tsx:37`). It can be a voice flavor but has replaced the formal descriptor. | P1 |
| Palette | Asphalt `#171816`, Paper `#EAE7DD`, Acid `#D7F04B`, Signal Orange `#F15A38`, Dust `#88867E` (`brand/IDENTITY.md:36-46`; `docs/BLUEPRINT.md:101-112`) | Merah `#CE1126`, Perak `#E6E2D8`, Obsidian `#111214`, Paper `#FAF9F7`; `--acid` is a deprecated alias to `--merah` (`packages/ui/src/tokens.ts:17-33`, `packages/ui/tokens.css:42-44`). | P1 |
| Product hierarchy | RADAR is the first product; AVATAR stays broad (`docs/BLUEPRINT.md:43-49`, `docs/DECISIONS.md:7-11`) | Homepage and products page promote E-ISP and CALO as FILE 002/003 with live workbench/playground CTAs (`apps/web/app/[locale]/page.tsx:129-201`, `[...slug]/page.tsx:80-155`). | P1 |
| Motion restraint | “Meaningful, restrained interactions only”; avoid motion overload (`docs/WEBSITE-SPEC.md:129-131`) | First-entry full-screen shutter, three-beat intro, route slash on every navigation, headline reveal, kinetic ribbon (`apps/web/components/brand/avatar-motion.tsx:8-235`). Reduced-motion support exists (`globals.css:8022`) but restraint remains debatable. | P2 |
| Route art direction | Distinct compositions per route (`docs/WEBSITE-SPEC.md:114-127`) | Strong bespoke styling exists, but products/E-ISP/CALO pages reuse the same `radar-page`/capability-grid/workbench shell (`[...slug]/page.tsx:158-321`). | P2 |
| Anti-template rules | No repeated rounded cards, gradients, glass, generic charts, fake testimonials (`brand/IDENTITY.md:50-52`) | Mostly respected: zero-radius mechanical system, original SVG motifs, no obvious testimonial wall. Some repeated capability grids and workbench instrumentation. | P3 |

## What is strong

- Original Split-A geometry is implemented in SVG and CSS rather than a stock icon (`apps/web/components/brand/avatar-logo.tsx`, `packages/ui/src/icons.tsx`).
- Typography follows the approved suggestion: Barlow Condensed display, IBM Plex Sans body, IBM Plex Mono labels (`apps/web/app/layout.tsx:10-29`).
- Design tokens are generated from a single source (`packages/ui/src/tokens.ts:1-3`).
- Component primitives are reusable and semantically named (`packages/ui/src/primitives.tsx`).
- Motion uses brand geometry and respects `prefers-reduced-motion`.
- The site avoids generic rounded SaaS cards and purple/blue AI gradients.
- Artwork pack includes original AVATAR/product Risograph-style PNGs (`apps/web/public/brand/pack/`).

## What must be fixed or decided

1. **Copy gate:** restore approved copy or approve new copy. This affects `apps/web/lib/i18n.ts`, metadata, OG image, footer.
2. **Token gate:** reconcile `tokens.json`/generated tokens with `brand/IDENTITY.md` or update identity documents. Do not hand-edit generated files.
3. **Product narrative gate:** decide whether E-ISP/CALO are public products, previews, or internal prototypes. Public IA depends on that answer.
4. **Motion gate:** keep the first-entry shutter only if usability/performance review supports it; otherwise reduce to a brand micro-interaction.
5. **Accessibility gate:** duplicate focus-visible rules use different colors (`apps/web/app/globals.css:33-37` and `:2703-2711`); consolidate in the design system.
6. **Art direction gate:** differentiate service/product/workshop layouts rather than reusing one instrumentation grid across every product page.

## Design system recommendation

Use the existing `@avatar/ui` token pipeline as the canonical implementation, but rebase the tokens on a single owner-approved brand direction.

- If approved blueprint wins: regenerate `tokens.json` with Asphalt/Paper/Acid/Signal/Dust values; keep the component primitives; update generated `tokens.ts`/`tokens.css` via `bun run tokens:build`.
- If implemented Merah/Perak direction wins: update `docs/BLUEPRINT.md`, `brand/IDENTITY.md`, `brand/VOICE-AND-WEBSITE.md`, and `docs/WEBSITE-SPEC.md` first, then record a decision in `docs/DECISIONS.md`. Do not silently rewrite history or leave conflicting sources.
- Retain zero-radius tactile press, 44px touch targets, strict hairlines, Split-A geometry, and semantic status labels.
- Add contrast documentation per theme and component, because dark/light semantic tokens are extensive but not visibly audited here.
- Keep marketing and product apps sharing tokens/assets only, per locked decision D-020 (`docs/DECISIONS.md:26`).

## Acceptance criteria for the brand decision issue

- One approved primary line and signature across blueprint, voice doc, website spec, code, metadata, and OG.
- One approved palette with token source in `packages/ui/tokens.json` and generated outputs passing `bun run tokens:check`.
- AVATAR parent/product hierarchy explicitly states the public status of RADAR, E-ISP, and CALO.
- No public claim or visual artifact relies on the rejected brand direction.
- Design system diff reviewed for contrast, reduced motion, and responsive behavior.

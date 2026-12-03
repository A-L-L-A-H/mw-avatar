# AVATAR Web — Route and Content Inventory

**Audited commit:** `09496ba4d6232e404281719dbe1c9a01c8c71062`  
**Method:** read-only inspection of `apps/web/app`, `apps/web/components`, `apps/web/lib/i18n.ts`, and source-of-truth docs.

## Classification key

- **IMPLEMENTED** — route/content/behavior exists and matches its stated purpose.
- **PARTIAL** — exists but has material gaps or divergence.
- **SCAFFOLDED** — structure exists without finished content or behavior.
- **DOCUMENTED_ONLY** — specified but no route implementation found.
- **MISSING** — neither specified nor implemented.
- **BROKEN** — behavior or claims are materially wrong.

## Public content routes

| Route | Status | Purpose in implementation | Evidence / finding |
|---|---|---|---|
| `/` | PARTIAL | Hard redirect to `/en`. | `apps/web/app/page.tsx:1-5`. Does not use `proxy.ts` locale negotiation. |
| `/en`, `/id` | PARTIAL | Homepage with hero, manifesto, services, products, workshop, handbook strip, CTA. | `apps/web/app/[locale]/page.tsx:27-265`; approved narrative differs (`docs/WEBSITE-SPEC.md:55-65`). |
| `/{locale}/products` | PARTIAL | Catalog for RADAR, E-ISP, CALO. | `apps/web/app/[locale]/[...slug]/page.tsx:80-155`. Approved catalog should introduce RADAR as first product without fabricated cards (`docs/WEBSITE-SPEC.md:60`). |
| `/{locale}/products/radar` | PARTIAL | RADAR product story plus embedded live workbench. | `[...slug]/page.tsx:158-215`; workbench at `:186`. Workbench violates marketing/app boundary (`docs/WEBSITE-SPEC.md:16`). |
| `/{locale}/products/e-isp` | PARTIAL / BROKEN | E-ISP product story plus embedded billing workbench. | `[...slug]/page.tsx:217-268`; workbench at `:257`. Product readiness is not public-launch ready and workbench belongs outside marketing site. |
| `/{locale}/products/calo` | PARTIAL | CALO product story plus embedded playground. | `[...slug]/page.tsx:270-321`; playground at `:310`. Public AI service claims need owner/legal/abuse-policy review. |
| `/{locale}/services` | IMPLEMENTED | Four-service directory. | `[...slug]/page.tsx:323-341`. |
| `/{locale}/services/connect` | IMPLEMENTED | CONNECT detail and topic inquiry CTA. | `[...slug]/page.tsx:343-372`; content in `apps/web/lib/i18n.ts`. |
| `/{locale}/services/host` | IMPLEMENTED | HOST detail and topic inquiry CTA. | Same. |
| `/{locale}/services/build` | IMPLEMENTED | BUILD detail and topic inquiry CTA. | Same. |
| `/{locale}/services/run` | IMPLEMENTED | RUN detail and topic inquiry CTA. | Same. |
| `/{locale}/workshop` | IMPLEMENTED | Field notes / experiments ledger with intentional empty slot. | `[...slug]/page.tsx:374-415`; content in `i18n.ts`. |
| `/{locale}/about` | IMPLEMENTED / HEAVY | Manifesto, onboarding handbook, brand asset pack. | `[...slug]/page.tsx:417-419`; `components/about/about-handbook-view.tsx`. Scope is broader than approved About page (`docs/WEBSITE-SPEC.md:45`). |
| `/{locale}/contact` | IMPLEMENTED | Inquiry form, direct email fallback, status tracker. | `[...slug]/page.tsx:421-442`; `components/site-shell.tsx:390+`. |
| `/{locale}/brand-studies` | IMPLEMENTED / INTERNAL | Unlinked logo/identity studies preview. | `[...slug]/page.tsx:444-468`. Publicly reachable and in quick palette; omitted from sitemap. |

## Operational and API routes

| Route | Status | Purpose | Evidence / finding |
|---|---|---|---|
| `/{locale}/admin` | PARTIAL | Operations console. | `apps/web/app/[locale]/admin/page.tsx:6-31`; no server-side guard observed; client auth in `components/admin/admin-shell.tsx`. |
| `/api/health` | IMPLEMENTED | Reports configured daemon URLs and health metadata. | `apps/web/app/api/health/route.ts`. |
| `/api/inquiries` | IMPLEMENTED | Validates intake, rate-limits, generates lookup token/hash. | `apps/web/app/api/inquiries/route.ts:45-145`. Does not deliver to owner. |
| `/api/inquiries/notify` | IMPLEMENTED | Best-effort webhook dispatch to owner. | `apps/web/app/api/inquiries/notify/route.ts:11-73`; uses `lib/inquiry-webhook.ts`. |
| `/api/radar` | IMPLEMENTED | Bridge to Go daemon or local TypeScript mirror. | `apps/web/app/api/radar/route.ts`; source labels `go-daemon` / `local-mirror`. |
| `/api/eisp` | IMPLEMENTED | Bridge to Go daemon or local simulator. | `apps/web/app/api/eisp/route.ts`; simulator fallback by per-session state. |
| `/api/calo` | IMPLEMENTED | Catalog, quota, guest key minting, chat. | `apps/web/app/api/calo/route.ts:33-163`. |
| `/api/calo/v1/chat/completions` | IMPLEMENTED | OpenAI-style JSON/SSE endpoint. | `apps/web/app/api/calo/v1/chat/completions/route.ts:32-129`. |
| `/api/calo/v1/models` | IMPLEMENTED | Model alias list. | `apps/web/app/api/calo/v1/models/route.ts:7-36`. |
| `/sitemap.xml` | PARTIAL | en/id URLs for 14 paths. | `apps/web/app/sitemap.ts:5-35`; includes E-ISP/CALO, omits `brand-studies` and admin. |
| `/robots.txt` | IMPLEMENTED | Allows `/`, disallows API and admin. | `apps/web/app/robots.ts:3-12`. |
| `/manifest.webmanifest` | PARTIAL | PWA manifest. | `apps/web/app/manifest.ts:3-36`; `start_url: '/id'` conflicts with `/` → `/en`. |
| `/opengraph-image`, `/twitter-image` | IMPLEMENTED | Generated OG/Twitter image. | `apps/web/app/opengraph-image.tsx`; `twitter-image.tsx` reexports it. |

## Unknown slugs

- `apps/web/app/[locale]/[...slug]/page.tsx:47` calls `notFound()` for slugs not in the explicit route list.
- `ServicePage` also validates the service key and calls `notFound()` at `:343-345`.
- Status: **IMPLEMENTED** for invalid content slugs under `/en` and `/id`.

## CTA destinations

| Surface | CTAs | Finding |
|---|---|---|
| Home hero | Products, Contact | Locale-aware via `localizedPath` (`app/[locale]/page.tsx:48-53`). |
| Home services | Four service routes, Services | Locale-aware (`:94-106`). |
| Home products | RADAR, E-ISP `#workbench`, CALO `#playground`, Products | E-ISP/CALO CTAs should be removed or relabelled pending owner decision. |
| Home workshop | Workshop, About `#asset-pack` | Asset pack CTA expands approved About scope. |
| Home closing | Contact | Locale-aware (`:258`). |
| Products page | RADAR, E-ISP workbench, CALO playground, contact topic | Product CTAs conflict with publication readiness. |
| RADAR page | E-ISP pairing CTA, product inquiry | Cross-sell plus workbench; needs boundary review. |
| E-ISP / CALO pages | Product inquiry and playground/workbench links | Need readiness decision. |
| Services pages | Contact with service topic alias | Implemented (`[...slug]/page.tsx:366`). |
| Header | Products, Services, Workshop, About, Contact, locale, theme | Implemented (`site-shell.tsx:163-207`). |
| Footer | Products, Services, Workshop, About, PNG Pack, palette hint | PNG Pack and palette are extra product/ops affordances. |
| Quick palette | Home, three products, services, workshop, about, onboarding, asset pack, contact, admin, hidden brand studies | Public palette exposes admin and hidden studies (`site-shell.tsx:69-85`). |

## Content governance gaps

1. Approved homepage copy in `docs/BLUEPRINT.md:160-180` and `brand/VOICE-AND-WEBSITE.md:39-92` does not match `apps/web/lib/i18n.ts` and `app/[locale]/page.tsx`.
2. Product copy for E-ISP and CALO is not present in the approved blueprint/website spec source-of-truth; it appears only in implementation and new operational docs.
3. The About page mixes manifesto, onboarding, and asset-pack download, creating a second documentation surface inside the marketing site.
4. Workshop field notes are content-model entries; evidence that each note is real and published must be verified before launch.
5. Footer and metadata show unverified contact email `hello@avatar.net.id` via fallback; owner confirmation remains open (`docs/OPEN-DECISIONS.md:9`).
6. Structured data asserts OS compatibility, price, and product availability without evidence (`app/layout.tsx:66-105`).

## Route-level recommendations for the plan

- Keep all approved content routes; do not invent additional routes merely to fill a sitemap.
- Split marketing product pages from product workbench routes/apps. Marketing pages should use labelled illustrative visuals and inquiry CTAs.
- Remove or gate `/products/e-isp` and `/products/calo` from public navigation/sitemap until owner publication decisions exist.
- Decide whether `/brand-studies` remains internal/unlinked and remove it from public quick palette if so.
- Keep `/{locale}/admin` noindexed and disallowed, and move authorization to a server-side gate before any public launch.
- Reconcile root `/`, proxy, and manifest locale defaults to one documented behavior.

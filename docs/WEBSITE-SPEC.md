# AVATAR — Public Website Specification

**Domain:** avatar.net.id  
**Parent brand:** AVATAR — Independent Systems Workshop  
**Primary line:** WE BUILD THE STUFF THAT MAKES THE STUFF WORK.  
**Signature:** A LITTLE CHAOS. A LOT OF ENGINEERING.

## 1. Job of the website

The website must do four things:
1. Make AVATAR's identity memorable and understandable in the first few seconds.
2. Explain that AVATAR has Products, Services and Workshop — not just one monitoring app.
3. Present RADAR as the first real product, with its own page and product voice.
4. Give a potential client a clear way to start a practical conversation.

It is a public brand and lead-generation surface, not the RADAR application. Do not add login, monitoring data, billing, product onboarding or a fake live dashboard to the marketing site.

## 2. Audience journeys

### Someone who heard about AVATAR
Home → manifesto → products/services → about → contact.

### Someone with a specific technical problem
Home → Services → relevant CONNECT/HOST/BUILD/RUN detail → inquiry.

### Someone interested in RADAR
Home/Products → RADAR product page → capabilities, deployment, limitations → product inquiry or waitlist (only if an actual destination exists).

### Someone checking credibility
About / Workshop → real notes, actual assets and honest capabilities. No fabricated testimonials or company history.

## 3. Routes and page specifications

| Route | Page purpose | Primary CTA |
|---|---|---|
| / | Establish parent brand and introduce all areas | See what we make |
| /products | Catalog available products | Explore RADAR |
| /products/radar | Explain first product | Ask about RADAR |
| /services | Show service families | Tell us the problem |
| /services/connect | Network/connectivity implementation | Discuss a network |
| /services/host | Hosting and infrastructure work | Discuss infrastructure |
| /services/build | Software and automation | Scope a build |
| /services/run | Operations and maintenance | Discuss operations |
| /workshop | Experiments and field notes | Explore notes |
| /about | Manifesto and working philosophy | Start a conversation |
| /contact | Inquiry form/contact destinations | Send inquiry |
| /brand-studies | Temporary internal design preview, unlinked | None |

## 4. Global navigation

Desktop: AVATAR custom logo; PRODUCTS; SERVICES; WORKSHOP; ABOUT; CTA “GOT A PROJECT?”

Products and Services may have accessible dropdowns, but keep navigation short. On mobile use a clear, keyboard-operable menu. Current route must be apparent. Footer repeats parent identity, key links, contact and social destinations only when real.

## 5. Homepage content flow

1. **Hero poster** — Eyebrow “INDEPENDENT SYSTEMS WORKSHOP / OPEN FOR ODD JOBS”; headline “WE BUILD THE STUFF THAT MAKES THE STUFF WORK.” Supporting copy “Networks, servers, software, automation — and the weird bits nobody else wants to untangle.” CTAs “SEE WHAT WE MAKE” / “GOT A WEIRD ONE?”
2. **Manifesto** — “THE DIGITAL WORLD IS A BEAUTIFUL MESS.” Use the short manifesto: routers have secrets, servers have trust issues, applications refuse to talk, workflows use duct tape. Then explain AVATAR's practical response.
3. **Four disciplines** — “FOUR WAYS TO GET YOUR SH*T TOGETHER.” CONNECT, HOST, BUILD and RUN. Each gets a distinct typographic/graphic treatment, concise scope and route.
4. **Products** — “WE DON'T JUST TALK ABOUT TOOLS. WE BUILD THEM.” Introduce RADAR only as first product. If no other products exist, do not fabricate cards.
5. **RADAR feature** — “YOUR INTERNET IS NOT THAT INNOCENT.” Product preview must have “concept preview”/“illustrative interface” label until real app exists. Link to product page.
6. **Workshop** — “THE WORKBENCH IS NEVER REALLY CLEAN.” Show only real experiments, published notes or repos. Otherwise show a designed “more experiments when they're ready” state.
7. **Working method** — “SMALL START. REAL SYSTEMS. ROOM TO GROW.” Find problem → smallest useful solution → connect to real systems → verify → improve.
8. **Final CTA** — “SO... WHAT ARE WE FIXING TODAY?” Button “SHOW US THE MESS.”
9. **Footer** — “AVATAR / INDEPENDENT SYSTEMS WORKSHOP / A LITTLE CHAOS. A LOT OF ENGINEERING.”

## 6. Service page content model

Every service page includes:
- Problem-led headline.
- Short statement in plain English.
- What the service covers.
- Typical symptoms/use cases.
- Possible deliverables (phrased as examples, not guaranteed packages).
- Dependencies and boundaries.
- Inquiry CTA.

### CONNECT
“MAKE THINGS TALK.” Network architecture; MikroTik; routing/switching; LAN/WAN; Wi-Fi; VPN; multi-location connectivity; troubleshooting.

### HOST
“YOUR SERVERS. YOUR RULES.” VPS; Linux; domain/DNS; reverse proxy/TLS; self-hosting; deployment; backup planning; server maintenance.

### BUILD
“STOP DOING THAT SH*T MANUALLY.” Custom software; internal tools; web apps; Go/TypeScript services; APIs; integration; automation; CLI utilities.

### RUN
“KEEP THE WHOLE CONTRAPTION ALIVE.” Deployment; monitoring; logs/metrics; updates; maintenance; operational support; backup and recovery.

Do not claim 24/7 coverage, a response-time SLA or certification unless an explicit operational commitment exists.

## 7. RADAR page content model

Breadcrumb: AVATAR / PRODUCTS / RADAR.

Hero: “YOUR INTERNET IS NOT THAT INNOCENT.”  
Subhead: “Your router knows things. RADAR helps you connect the clues.”  
Category: Network Activity & Usage Analytics.

Sections:
- Why interface graphs are not the whole picture.
- THE RADAR: router/source health and activity.
- THE PEOPLE: available network identities and device/session mapping, with attribution caveats.
- THE PULSE: bandwidth and time patterns.
- THE TRACE: observable domain/service metadata with evidence and limitations.
- THE REPORT: time-bounded operational summaries.
- “ONE ENGINE. TWO WAYS TO RUN IT.” Desktop local mode and customer-owned VPS mode.
- MikroTik integration and prerequisites.
- FAQ / visibility limitations.
- CTA.

Do not imply full HTTPS page visibility, private-message access, guaranteed VPN identification or proof that a person consumed a category. Sensitive category reports should be aggregate-only by default.

## 8. Art direction

**Analog chaos meets digital engineering.** Use warm paper and asphalt surfaces in alternation, acid accents, occasional signal orange, condensed editorial display type, readable body type and monospaced technical labels.

Page-specific composition:
- Home: poster-like, confident, asymmetric.
- Products: technical catalog and product index.
- RADAR: darker and data-oriented but still in AVATAR's visual system.
- Services: industrial index/manual, each discipline with own graphic label.
- Workshop: zine/field-note layout.
- About: typography-led manifesto.
- Contact: simple, direct, human.

Avoid repeating the same card grid across routes. Each section should have a distinct layout reason. Mobile should be composed intentionally, not only stacked desktop components.

## 9. Motion and interaction

Meaningful, restrained interactions only: Split-A mark animation, subtle ticker, hover responses on service labels, technical line animations, intentional section transitions. Avoid motion overload. Respect prefers-reduced-motion. No fake terminal typing as the main visual gimmick.

## 10. Contact behavior

Fields: name, email/phone (only if needed), inquiry topic, short description and optional preferred contact method. Validate inputs and explain how data will be used. Use configurable destination. If no form backend exists, render a mailto fallback with a prefilled subject/body; don't show success unless submission has actually succeeded. Do not collect unnecessary personal details.

## 11. SEO/content quality

Unique title/description per route. Open Graph images should use original AVATAR graphics. Use semantic headings, meaningful link text, accessible SVG titles, image alt text and structured metadata only when accurate. No invented locations, client logos or review markup.

## 12. Website acceptance

- Parent brand and product relationship are obvious.
- Visitors can choose product vs service paths quickly.
- All routes, navigation and CTAs work.
- Logo and design tokens are consistent.
- Every page has a distinct, deliberately art-directed composition.
- Desktop and mobile are both considered.
- Accessibility, SEO and performance pass review.
- Every public claim is true and current.
- Contact path is real; no fake success states.
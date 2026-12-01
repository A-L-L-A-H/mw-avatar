# AVATAR — Planning Completion & Coding Handoff

## Status

**Planning/documentation baseline: READY FOR IMPLEMENTATION SLICING.**

This does not mean the website, logo or RADAR application has been coded or released. It means the current brand, scope, requirements, architecture, telemetry limitations, security boundaries, deployment model and acceptance approach are documented well enough to begin implementation without inventing the product while coding.

## What is now defined

### Brand and business
- Parent identity: AVATAR — Independent Systems Workshop.
- Primary line and brand signature.
- Products / Services / Workshop separation.
- Service families CONNECT / HOST / BUILD / RUN.
- Brand voice, manifesto and website copy.
- Visual system, logo direction and custom vector deliverables.
- Anti-template / anti-AI-generated design rules.

### Public website
- Sitemap and route list.
- Audience journeys and navigation.
- Homepage section order and copy.
- Products, RADAR, Services, Workshop, About and Contact page content models.
- Responsive, accessibility, SEO, interaction and contact acceptance rules.
- Separation from RADAR runtime.

### RADAR product
- Product positioning and boundaries.
- Local first-run Super Admin journey.
- Application user vs network identity vs device vs session model.
- Initial roles and RBAC: Super Admin, Admin, Analyst, Viewer and scoped Member.
- Administrator-created Member accounts with a gated My Usage view after explicit, evidence-backed network identity mapping; sensitive category detail remains aggregate-only.
- P0/P1/P2 functional scope.
- Data model and telemetry matrix.
- Provenance, freshness, inference and attribution rules.
- Security, privacy, backup, recovery and operations.
- Desktop, local browser and VPS modes.
- End-to-end acceptance and QA plan.

## Implementation start order

Start with two parallel but independent workstreams only when ownership is clear:

**Workstream A — AVATAR brand website**
1. Logo studies and final SVG identity.
2. Design tokens and shared visual components.
3. Homepage and shared navigation/footer.
4. Products and RADAR page.
5. Services pages.
6. Workshop/About/Contact.
7. responsive, accessibility, SEO and deployment QA.

**Workstream B — RADAR core**
1. Validate target laptop OS and select Wails/toolchain.
2. Go app scaffold and embedded UI.
3. SQLite schema/migrations.
4. one-time Super Admin bootstrap.
5. authentication, sessions and server-enforced RBAC, including scoped Member accounts and gated My Usage.
6. router profile and diagnostics interface.
7. only then implement RouterOS adapter against the actual lab router.

Do not build advanced category analytics before data sources and provenance are proven.

## First technical discovery required

Before claiming a real MikroTik compatibility target, capture from the pilot router:
- Model/board/architecture.
- Exact RouterOS release and packages.
- Whether API/API-SSL or supported REST service is enabled.
- Certificate situation.
- DHCP, HotSpot, PPPoE and RADIUS usage.
- Bridge/VLAN/NAT/hardware-offload topology.
- Which counters are exposed and at what scope.
- Whether a dedicated read-only user can access the required records.

Without this evidence, UI can be developed against fixtures, but compatibility remains unverified.

## First owner inputs needed

Not blockers for starting brand and Go foundation, but required before their respective release gates:
1. First desktop OS and architecture.
2. First pilot MikroTik model and RouterOS version.
3. Verified contact email and whether website is bilingual.
4. VPS/domain/DNS details when self-hosted deployment begins.
5. Confirmation of sensitive telemetry policy and retention with the network owner.

## What “ready to code” means

The team may start implementation from the ordered issues in roadmap/ISSUES.md. The team must not treat mockups, generated boilerplate or passing compilation as a completed MVP.

A coding task is complete only with working behavior, tests, docs, security review and acceptance evidence as described in roadmap/QA-TEST-PLAN.md.

## MVP release definition

**AVATAR website:** original vector identity, parent brand and first product clearly positioned, all required public routes work, contact flow is real, desktop/mobile and accessibility review pass.

**RADAR local pilot:** install/run locally, bootstrap first Super Admin exactly once, sign in, add authorized read-only MikroTik profile, test connection, discover verified inventory and configured sessions, collect supported counters without fabricating per-user traffic, show honest dashboard states, export, backup/restore and survive restart.

**VPS deployment:** same engine hosted on customer-owned Linux VPS behind HTTPS, with repeatable verified installer and secure private-router connectivity. This is a separate release gate after local pilot.

## Current limitation

No implementation work is claimed by this handoff. The repository currently contains the planning and documentation baseline. Code, logo artwork, website pages and RADAR runtime must still be built and tested.
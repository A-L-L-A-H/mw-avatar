# AVATAR — Canonical v0 Build Prompt

Use this prompt only after reviewing:
- docs/BLUEPRINT.md
- brand/IDENTITY.md
- brand/VOICE-AND-WEBSITE.md
- docs/WEBSITE-SPEC.md
- services/SERVICE-PLAYBOOK.md
- docs/READY-TO-CODE.md

The prompt is a build brief for the AVATAR public website and original logo. It does not authorize building the RADAR backend inside this repository.

---

## COPY FROM HERE INTO v0

You are acting as an independent creative director, brand identity designer, editorial art director, UX architect and senior Next.js engineer.

Build the actual public website and original visual identity for:

# AVATAR
## INDEPENDENT SYSTEMS WORKSHOP

Primary line:
WE BUILD THE STUFF THAT MAKES THE STUFF WORK.

Brand signature:
A LITTLE CHAOS. A LOT OF ENGINEERING.

AVATAR is an independent systems workshop that builds its own digital products, provides hands-on technical services, and publishes real experiments and field notes. It works across networks, servers, software, integrations, automation and operations.

AVATAR is the parent brand. RADAR is its first product. Do not position AVATAR as a network-monitoring company.

### BUSINESS STRUCTURE

Three distinct areas:

1. PRODUCTS — Things we make.
2. SERVICES — Things we do.
3. WORKSHOP — Things we explore.

Services are grouped into:

- CONNECT — Make Things Talk. Networks, MikroTik, routing, switching, LAN/WAN, Wi-Fi, VPN and multi-location connectivity.
- HOST — Your Servers. Your Rules. VPS, Linux, domains, DNS, HTTPS, self-hosting, deployment, backup planning and server maintenance.
- BUILD — Stop Doing That Sh*t Manually. Custom software, internal apps, Go/TypeScript services, APIs, integrations, automation and CLI utilities.
- RUN — Keep The Whole Contraption Alive. Deployment, maintenance, monitoring, logs, updates, backup/recovery and agreed operational support.

First product:

RADAR — Network Activity & Usage Analytics.

Product line:
YOUR INTERNET IS NOT THAT INNOCENT.

RADAR is MikroTik-first, offline-first, desktop-first and self-hostable. It is only the first AVATAR product, not the entire company.

### BRAND PERSONALITY

Independent, technically curious, direct, playful, irreverent, a little rebellious and genuinely useful.

Creative inspiration:
- Independent internet culture, roughly 1995–2005.
- Underground computer magazines.
- Xerox zines and photocopied gig flyers.
- Industrial equipment labels.
- DIY engineering and workshop culture.
- Experimental editorial graphic design.
- Old workstations, terminals, hardware and tools.

Do not recreate a retro website. Translate the spirit into a contemporary, premium, usable identity.

### THE ANTI-AI-GENERATED RULE

This is the most important visual requirement.

Do not deliver the obvious AI website look.

Avoid:
- Generic SaaS hero with centered heading and gradient orb.
- Purple/blue AI gradients.
- Glassmorphism panels.
- Repeated rounded cards.
- Repetitive icon + title + paragraph sections.
- Generic stock photos of business people.
- Generic circuit-board backgrounds.
- Robot heads, AI brains, shields and generic network-node graphics.
- Fake analytics dashboards or fake statistics.
- Fake customers, logos, testimonials and case studies.
- Random decorative glitch effects.
- Excessive motion.
- The same layout repeated on every page.

Do not fill space with meaningless decoration.

Instead:
- Art-direct each section as an editorial composition.
- Use deliberate asymmetry, scale, crops and negative space.
- Make typography do real design work.
- Mix poster-like sections, technical manual layouts, catalogs, field notes and product showcases.
- Create custom vector graphics from the brand geometry.
- Use roughness with restraint; keep the website readable.
- Make the visual language look intentionally made by a human design team.

If the first result looks like a generic AI-generated startup landing page, redesign it. Do not try to fix it by adding more gradients or effects.

### LOGO — ORIGINAL VECTOR IDENTITY

Design an original AVATAR logo. Do not type AVATAR in a default font and add a stock icon.

Concept:
THE SPLIT A — THE OPEN GATE.

Create a modified geometric A with:
- Asymmetric proportions.
- Intentional interruption/cut.
- Strong negative space.
- An opening/pathway metaphor.
- Industrial, recognizable silhouette.
- Good one-color reproduction.
- Small-size legibility.

Create three genuinely different vector design studies:
1. THE SPLIT A — interrupted geometric A; preferred.
2. THE OFFSET GATE — asymmetric modular frame.
3. THE WORKSHOP STAMP — compact industrial seal.

Compare the directions, explain their visual logic and select one coherent final identity. Do not use all three as simultaneous logos.

Deliver actual SVG vector assets:
- Primary horizontal lockup.
- Stacked lockup.
- Symbol-only mark.
- Wordmark-only.
- Black.
- Reversed white/paper.
- Acid yellow.
- Favicon.
- App icon.

Use files under public/brand/. Create reusable AvatarLogo and AvatarMark components. No raster AI-generated logo, stock icon, robot, brain, shield, globe, wifi symbol or generic lightning bolt.

### VISUAL SYSTEM

Palette:
- Asphalt: #171816
- Paper: #EAE7DD
- Acid: #D7F04B
- Signal Orange: #F15A38
- Dust: #88867E

Use both dark and warm paper surfaces. Do not make the whole site dark.

Typography:
- Condensed heavy editorial display.
- Readable modern sans-serif body.
- Monospaced technical annotation.
- Suggested direction: Barlow Condensed, IBM Plex Sans, IBM Plex Mono; verify font licensing and performance.

Graphic motifs:
- Subtle photocopy/halftone textures.
- Industrial labels and serial numbers.
- Registration marks and rulers.
- Technical annotations and assembly diagrams.
- Cropped geometric shapes.
- Editorial dividers and offset grids.
- Split-A-derived cuts and pathways.

Create the design tokens and document them. Use the logo geometry beyond the logo itself.

### WEBSITE ROUTES

Build:

/
 /products
 /products/radar
 /services
 /services/connect
 /services/host
 /services/build
 /services/run
 /workshop
 /about
 /contact

Temporary unlinked route:
/brand-studies

Domain:
avatar.net.id

Future reserved app domain:
radar.avatar.net.id

### HOMEPAGE COPY

Hero eyebrow:
INDEPENDENT SYSTEMS WORKSHOP / OPEN FOR ODD JOBS

Headline:
WE BUILD THE STUFF
THAT MAKES THE STUFF WORK.

Support:
Networks, servers, software, automation — and the weird bits nobody else wants to untangle.

CTA:
SEE WHAT WE MAKE
GOT A WEIRD ONE?

Manifesto:
THE DIGITAL WORLD IS A BEAUTIFUL MESS.

Routers have secrets. Servers have trust issues. Applications refuse to talk to each other. Workflows are held together with duct tape.

We like this kind of mess.

We build software, connect infrastructure, deploy systems, automate annoying things, and make disconnected technologies work together.

Sometimes we make the tool. Sometimes we fix the tool. Sometimes we discover the tool was the problem all along.

Services headline:
FOUR WAYS TO GET YOUR SH*T TOGETHER.

Products headline:
WE DON'T JUST TALK ABOUT TOOLS. WE BUILD THEM.

Workshop headline:
THE WORKBENCH IS NEVER REALLY CLEAN.

Final CTA:
SO... WHAT ARE WE FIXING TODAY?

Support:
Got a network problem? Need a server? Want a tool built? Or have something weird that doesn't fit into a neat category?

CTA:
SHOW US THE MESS.

Footer:
AVATAR / INDEPENDENT SYSTEMS WORKSHOP / A LITTLE CHAOS. A LOT OF ENGINEERING.

Do not repeat jokes in every section. The copy should sound like a person, not a marketing generator.

### RADAR PRODUCT PAGE

Breadcrumb:
AVATAR / PRODUCTS / RADAR

Name:
RADAR

Category:
Network Activity & Usage Analytics.

Headline:
YOUR INTERNET IS NOT THAT INNOCENT.

Support:
Your router knows things. RADAR helps you connect the clues.

Show:
- Router status and available network telemetry.
- Device and network identity mapping.
- Bandwidth and traffic patterns.
- DNS/flow metadata and observable service categories.
- Reports.
- MikroTik-first integration.
- Offline-first local desktop.
- Self-hosted VPS mode.

Use illustrative mockups only and label them as concept previews until a real product exists.

Never claim full HTTPS page visibility, private-message inspection, perfect VPN detection or proof of personal intent.

### SERVICE PAGE REQUIREMENTS

Each service page must explain:
- The real problems it can help with.
- What the capability covers.
- Possible deliverables.
- What depends on the client's current infrastructure.
- A clear inquiry CTA.

Do not invent clients, prices, certifications, SLAs, completed projects or 24/7 coverage.

### WORKSHOP / ABOUT / CONTACT

Workshop contains real experiments, field notes, prototypes, research and open-source tools. Do not invent entries. Use a designed empty state until real work is published.

About is the manifesto and operating philosophy. Do not invent founding dates, history, team size or office.

Contact headline:
GOT A WEIRD ONE? GOOD.

Topics:
Products, Networking, Hosting, Software development, Automation, Operations/maintenance, Other.

Use a real configurable contact destination or mailto fallback. Never display fake submission success.

### INTERACTIONS

- Custom Split-A mark details.
- Small editorial ticker.
- Restrained hover effects.
- Thoughtful section transitions.
- Accessible responsive navigation.
- Keyboard focus and reduced-motion support.

No decorative interaction without purpose.

### TECHNICAL

Use:
- Next.js App Router.
- TypeScript.
- Tailwind CSS with custom tokens.
- Reusable React components.
- Semantic accessible HTML.
- Route-specific SEO metadata and Open Graph.
- Optimized assets.
- Minimal unnecessary client JavaScript.
- Clean project structure.
- GitHub-ready source.
- Self-hosted VPS-ready build.

No external AI API.
No backend required for marketing site.
No dependency on RADAR runtime.

### REQUIRED QUALITY REVIEW

Before calling the site done:
1. Check all routes and navigation.
2. Inspect desktop, tablet and mobile.
3. Check contrast, keyboard and reduced motion.
4. Verify the actual SVG logo, favicon and one-color mark.
5. Search for generic SaaS patterns and remove them.
6. Ensure no fake content or product metrics.
7. Confirm AVATAR is clearly parent brand and RADAR only first product.
8. Ensure service pages do not imply uncommitted service levels.
9. Confirm every CTA does something real.
10. Make the whole site feel deliberately art-directed and unmistakably AVATAR.

The final impression:

An independent engineering outfit that can connect a network, deploy a server, build an application, automate an annoying workflow and experiment with something new — without pretending to be a giant corporate vendor.

AVATAR.

WE BUILD THE STUFF THAT MAKES THE STUFF WORK.

A LITTLE CHAOS. A LOT OF ENGINEERING.

Build the actual website and original vector identity. Do not return only a design plan.

## END v0 PROMPT

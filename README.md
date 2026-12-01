# AVATAR — Independent Systems Workshop

> **WE BUILD THE STUFF THAT MAKES THE STUFF WORK.**  
> A little chaos. A lot of engineering.

AVATAR is an independent systems workshop: a parent brand for products, technical services, and experiments. It is not a network-monitoring company, an AI wrapper, or a generic IT agency.

## The three things under one roof

- **Products** — software and tools AVATAR builds and owns. First product: **RADAR**, Network Activity & Usage Analytics.
- **Services** — hands-on work across **CONNECT**, **HOST**, **BUILD**, and **RUN**.
- **Workshop** — experiments, field notes, prototypes, research, and open-source utilities.

## First product

**RADAR — Your Internet Is Not That Innocent.**

A MikroTik-first, offline-first network activity and usage analytics application. The first MVP is a local all-in-one Go application that can run on a customer's laptop, create its first Super Admin, connect to a MikroTik, discover available network identities/devices, collect traffic telemetry, and show honest analytics. The same Go application is designed to deploy on a customer-owned VPS later.

## Implementation status

This repository now contains a working implementation:

- **Web app** (`apps/web`): Next.js 16 bilingual website (EN/ID) with the RADAR Live Workbench
- **RADAR Go engine** (`apps/radar`): Go 1.23+ MikroTik-first, offline-first network analytics engine & CLI
- **Docker deployment**: `docker compose up --build` serves the web app on port 3000 (Coolify-ready)
- **CI**: Bun for JS/TS workspace, Go for daemon tests

## Workspace Layout

```text
.
├── apps/
│   ├── web/            # Next.js 16 bilingual website (EN/ID) + RADAR Live Workbench
│   └── radar/          # Go 1.23+ MikroTik-first, offline-first network analytics engine & CLI
├── package.json        # Monorepo root scripts & Bun workspaces
├── bun.lock            # Deterministic Bun install lockfile
└── .env.example        # Configurable environment variables (no secrets)
```

## Quickstart

### 1. Web App (`apps/web`)
```bash
bun run dev      # Starts Next.js on http://localhost:3000
bun run build    # Production build for apps/web
bun run lint     # TypeScript check for apps/web
bun run test:web # Runs unit tests for shared RADAR analytics logic
```

### 2. RADAR Go Engine (`apps/radar`)
Requires Go 1.23+ (zero external dependencies; uses Go standard library only):
```bash
bun run radar:test   # Run Go unit tests across classifier, parser, analytics, and HTTP API
bun run radar:build  # Compile binary to apps/radar/bin/radar
bun run radar:serve  # Start local RADAR API daemon on http://127.0.0.1:8787
```

When `RADAR_API_URL=http://127.0.0.1:8787` is set for `apps/web`, the server-side `/api/radar` route connects live to the Go daemon. Without a running daemon, `/api/radar` falls back cleanly to an identical in-memory analytics engine so the interactive workbench remains functional offline.

## Web Deployment (Coolify + Bun)

The web workbench is containerized with Bun and a Next.js standalone server.

- `docker compose up --build` builds and serves the web app on port `3000`.
- Coolify can use this repository's `docker-compose.yml` as its deployment source.
- Set `RADAR_API_TOKEN` in the deployment environment if the connected RADAR daemon requires bearer authentication. Leave optional integration variables empty to use honest preview/sandbox modes.
- CI uses Bun for the JavaScript/TypeScript workspace and Go for daemon tests (`.github/workflows/ci.yml`).

## Principles

1. Build useful things, not technology theatre.
2. Show what is real; label mockups, assumptions, and telemetry limitations.
3. Local-first and self-hosting are first-class deployment modes, not afterthoughts.
4. Modular monolith before premature microservices.
5. Security, privacy, and maintainability are product features.
6. AVATAR's attitude lives in the brand; technical interfaces remain clear and usable.

## Documentation map

### Brand and public site
- [Master brand/business blueprint](docs/BLUEPRINT.md)
- [Visual identity and logo specification](brand/IDENTITY.md)
- [Brand voice and approved website copy](brand/VOICE-AND-WEBSITE.md)
- [Website information architecture and page specification](docs/WEBSITE-SPEC.md)
- [Service delivery playbook](services/SERVICE-PLAYBOOK.md)

### RADAR product
- [Product requirements](product/radar/PRD.md)
- [Technical architecture](product/radar/ARCHITECTURE.md)
- [Telemetry source/capability matrix](product/radar/TELEMETRY-MATRIX.md)
- [Conceptual data model](product/radar/DATA-MODEL.md)
- [Application roles and access scopes](product/radar/ACCESS-MATRIX.md)
- [Security and privacy threat model](product/radar/SECURITY-PRIVACY.md)
- [Installation and operations](product/radar/INSTALL-OPERATIONS.md)

### Project governance
- [Decision register](docs/DECISIONS.md)
- [Open owner/pilot decisions](docs/OPEN-DECISIONS.md)
- [Definition of Ready / Done](docs/DEFINITION-OF-READY.md)
- [Planning completion and coding handoff](docs/READY-TO-CODE.md)
- [QA and acceptance test plan](roadmap/QA-TEST-PLAN.md)
- [Technical references](docs/REFERENCE-SOURCES.md)
- [Glossary](docs/GLOSSARY.md)
- [Product boundaries and truthful claims](PRODUCT-BOUNDARIES.md)
- [Ordered backlog](roadmap/ISSUES.md)
- [MVP delivery plan](roadmap/MVP.md)

## Current phase

The repository has moved from planning to **implementation**. The web app, RADAR daemon, Docker deployment, and CI are all functional. Documentation in `docs/` reflects the planning baseline; some links may reference files that will be populated as development continues.

Start implementation from [docs/READY-TO-CODE.md](docs/READY-TO-CODE.md), and resolve the owner/pilot-specific inputs in [docs/OPEN-DECISIONS.md](docs/OPEN-DECISIONS.md) at the relevant gate.

Additional operational references:
- [RADAR telemetry matrix](product/radar/TELEMETRY-MATRIX.md)
- [RADAR data model](product/radar/DATA-MODEL.md)
- [RADAR application access matrix](product/radar/ACCESS-MATRIX.md)
- [RADAR security/privacy](product/radar/SECURITY-PRIVACY.md)
- [RADAR install and operations](product/radar/INSTALL-OPERATIONS.md)
- [AVATAR service playbook](services/SERVICE-PLAYBOOK.md)
- [Canonical v0 website/logo build prompt](brand/V0-BUILD-PROMPT.md)

## Documentation status

The documentation set is the current planning baseline. The actual Split-A logo artwork, public website and RADAR runtime are implementation deliverables — the web app and RADAR daemon are now built and tested. The technical compatibility matrix must be updated with real pilot-router evidence before public RouterOS support claims.
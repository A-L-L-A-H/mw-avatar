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

## Start here

- [Brand and business blueprint](docs/BLUEPRINT.md)
- [Brand voice and website copy](brand/VOICE-AND-WEBSITE.md)
- [Logo and visual identity brief](brand/IDENTITY.md)
- [RADAR product requirements](product/radar/PRD.md)
- [RADAR technical architecture](product/radar/ARCHITECTURE.md)
- [MVP delivery plan](roadmap/MVP.md)
- [Issue backlog](roadmap/ISSUES.md)
- [Product boundaries and truthfulness](PRODUCT-BOUNDARIES.md)

## Repository status

This repository is the source of truth for AVATAR's brand, website and product blueprint. The public marketing website and the RADAR application are separate deployable projects, even though they share the AVATAR identity.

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

The repository is in the **planning and documentation phase**. Brand, requirements, architecture, telemetry limits, security, deployment and acceptance documents are being matured before implementation. No working website, logo artwork or RADAR runtime is claimed until it is built and tested.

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

The documentation set is the current planning baseline. The actual Split-A logo artwork, public website and RADAR runtime are implementation deliverables and are not claimed as complete. The technical compatibility matrix must be updated with real pilot-router evidence before public RouterOS support claims.

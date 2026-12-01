# AVATAR — Service Playbook

This document turns CONNECT, HOST, BUILD and RUN from broad labels into understandable client engagements. It is an internal scoping guide and a content source for the public website, not a promise that every capability is currently staffed or available.

## 1. Service philosophy

**Got a weird one? Good.** Start with the actual problem, understand the existing system, agree a practical scope, deliver something testable and leave the client with clear ownership and documentation.

AVATAR is not selling vague transformation packages. Each engagement should identify:
- The problem and desired outcome.
- Existing infrastructure and constraints.
- What is included and explicitly excluded.
- Access, dependencies and client responsibilities.
- Deliverables and acceptance checks.
- Data/security implications.
- Handover, maintenance and support expectations.
- Price and schedule after discovery, not fabricated on the website.

## 2. Engagement shapes

### Diagnose
A bounded discovery/assessment to understand a network, application, server or workflow. Possible deliverables: topology/system map, findings, risk list, options and recommended next steps. No change is performed unless separately approved.

### Build / Implement
A scoped configuration, integration, application, automation or deployment with agreed test and handover. Deliverables can include source/configuration, deployment notes, runbook and acceptance evidence depending on scope.

### Operate / Maintain
A separately agreed recurring service to monitor, update, back up or maintain an agreed system. Define hours, response expectations, escalation, exclusions and responsibility before offering it. No implied 24/7 operation or SLA.

### Product onboarding
Install and configure an AVATAR product such as RADAR, connect supported sources, validate data visibility, train the operator and document the environment. Product license/support policy remains separate from implementation labor.

## 3. CONNECT — Make Things Talk

Typical work:
- Network discovery and topology documentation.
- MikroTik setup or read-only monitoring integration.
- Routing, switching, LAN/WAN and VLAN design.
- Wi-Fi planning and configuration.
- VPN and multi-site connectivity.
- Troubleshooting and network hygiene.

Possible deliverables:
- As-built network diagram.
- Addressing/VLAN/routing plan.
- Router configuration backup and change record.
- Connectivity/security test results.
- Operator handover.

Boundaries:
- No router changes without written approval and rollback plan.
- No public exposure of management ports as a shortcut.
- Clarify ISP/provider dependencies and client-owned hardware.
- Monitoring is not a guarantee that every endpoint or encrypted activity is visible.

## 4. HOST — Your Servers. Your Rules.

Typical work:
- VPS provisioning and hardening.
- Linux service deployment.
- Domain/DNS and reverse proxy.
- HTTPS certificate lifecycle.
- Self-hosted application deployment.
- Backup strategy and restore testing.
- Server maintenance.

Possible deliverables:
- Provisioning and deployment notes.
- Service/systemd configuration.
- DNS/TLS verification.
- Backup/restore runbook.
- Access and patching handover.

Boundaries:
- Server provider, DNS registrar and domain ownership remain with client unless otherwise agreed.
- Define who patches OS/application and who responds to incidents.
- A backup is not accepted until restore has been tested.
- VPS reachability to private networks requires a designed secure tunnel or edge agent.

## 5. BUILD — Stop Doing That Sh*t Manually.

Typical work:
- Internal tools and custom web applications.
- Go services and TypeScript applications.
- APIs and system integrations.
- Workflow automation and CLI tools.
- Data import/export and reporting.
- AI-assisted features when they are useful, bounded and testable.

Possible deliverables:
- Requirements and scope.
- Architecture and interface contract.
- Source code and deployment artifact.
- Test evidence and operator docs.
- Handover and maintenance proposal.

Boundaries:
- Define source-code ownership, third-party license and secrets.
- Separate prototypes from production systems.
- No AI feature without an explainable failure mode and data policy.
- Scope changes are reviewed before implementation.

## 6. RUN — Keep The Whole Contraption Alive.

Typical work:
- Deployment and release management.
- Infrastructure/application monitoring.
- Logs, metrics and alert routing.
- Maintenance and updates.
- Backup verification and restore drills.
- Operational documentation and incident support.

Possible deliverables:
- Operational runbook.
- Alert rules and escalation path.
- Update/backup schedule.
- Maintenance report.
- Incident summary and improvements.

Boundaries:
- Specify supported systems, hours, response targets and exclusions.
- No implied 24/7 or guaranteed uptime without an explicit contract.
- Access is least-privilege and auditable.
- Maintenance windows and rollback plans are agreed.

## 7. Intake workflow

1. Receive inquiry and classify Products / CONNECT / HOST / BUILD / RUN / Other.
2. Ask for a short description, desired outcome, current setup and urgency.
3. Hold a bounded discovery conversation.
4. Produce scope, dependencies, exclusions and acceptance criteria.
5. Agree commercial terms and access.
6. Implement in small verifiable milestones.
7. Test and hand over.
8. Offer recurring operations only when explicitly agreed.

## 8. Website language

Public copy should sell clarity and practical work, not overpromise:
- CONNECT: Make things talk.
- HOST: Your servers. Your rules.
- BUILD: Stop doing that sh*t manually.
- RUN: Keep the whole contraption alive.

Do not display service packages, prices, certifications, clients or case studies until they are real and approved.
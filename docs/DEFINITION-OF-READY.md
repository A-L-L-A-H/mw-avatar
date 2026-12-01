# AVATAR / RADAR — Definition of Ready & Definition of Done

This is the gate between planning and implementation. Coding begins only when the relevant checklist below is agreed and the required inputs are available.

## A. AVATAR brand and website — Ready to build

- [ ] Parent identity, descriptor, primary line and signature are frozen.
- [ ] Products / Services / Workshop hierarchy is clear.
- [ ] CONNECT / HOST / BUILD / RUN service families and capability wording are agreed.
- [ ] RADAR is clearly first product, not the parent identity.
- [ ] Manifesto, homepage narrative, RADAR copy and service copy are approved.
- [ ] Split-A logo brief and required SVG variants are agreed.
- [ ] Visual tokens, typography strategy, layout principles and anti-template rules are documented.
- [ ] Sitemap, route inventory, page sections, navigation and CTA destinations are defined.
- [ ] Real contact destination and company/contact information are available before launch.
- [ ] No fake social proof, invented metrics, unsupported claims or placeholder copy on public pages.
- [ ] Asset sourcing/licensing and font licensing are addressed.
- [ ] Mobile, accessibility, performance, SEO and reduced-motion acceptance criteria are defined.

**Design deliverables:** logo study sheet, selected vector identity, tokens, typography and graphic rules, page compositions, responsive behavior, final copy.

## B. RADAR local MVP — Ready to build

- [ ] Product boundary and local-first behavior are approved.
- [ ] First pilot operating system is selected (Windows, Linux or macOS); other OSes are not advertised until tested.
- [ ] One target MikroTik lab/customer router model and exact RouterOS version are available.
- [ ] Router is authorized for testing; test credentials can be provisioned.
- [ ] Current network topology is documented: NAT, bridge, VLANs, hardware offload, Hotspot/PPPoE/RADIUS, DHCP/DNS layout.
- [ ] Required read-only RouterOS command permissions are mapped to required endpoints.
- [ ] API transport and TLS certificate strategy are selected; insecure transport is not accepted for production credentials.
- [ ] MVP source for per-user counters is confirmed for the pilot topology. Do not assume interface counters provide per-device attribution.
- [ ] Identity model and attribution rules are approved.
- [ ] Bootstrap recovery, credential-key management and data-directory ownership are documented.
- [ ] Authentication, RBAC, audit, backup/restore and retention policies are defined.
- [ ] Telemetry freshness, missing data, timezones, counter resets and units are specified.
- [ ] Acceptance test fixture and pilot walkthrough are available.

**Important:** if the pilot router only provides interface-level counters and no dependable per-user/flow source, the initial pilot must clearly limit the feature to interface totals until additional telemetry is configured and verified.

## C. VPS deployment — Ready to build

- [ ] Supported Linux distribution/version and architecture selected.
- [ ] Domain/subdomain and DNS ownership verified by operator.
- [ ] VPS sizing and storage assumptions documented from expected router count/sample volume.
- [ ] HTTPS termination and certificate renewal approach chosen.
- [ ] Firewall policy, admin access and backup destination chosen.
- [ ] Private network path (WireGuard/site-to-site or future Edge Collector) agreed.
- [ ] Secret encryption key lifecycle and restore plan documented.
- [ ] Upgrade, rollback, backup and uninstall behavior specified.

## Definition of Done for every issue

An issue is done only when:
1. Working implementation or design artifact exists in the repository.
2. Acceptance criteria are met and evidence is attached or documented.
3. Relevant automated tests pass; manual checks are recorded when automation is not practical.
4. Failure and recovery behavior are tested.
5. User-facing and operator documentation is updated.
6. Security, privacy and observability implications are reviewed.
7. No fake success state, unverified compatibility or unsupported claim remains.
8. Changes are committed and merged to the agreed branch.

## Release readiness

### Brand website release
All public routes work; logo assets are vector and licensed; mobile and accessibility checks pass; contact flow is real; copy is approved; DNS/TLS/rollback are verified.

### Local RADAR pilot
Clean install; one-time bootstrap; sign-in; authorized router connection; verified discovery; truthful source/freshness indicators; correct counters; CSV; backup/restore; restart persistence; failure handling; documented limitations.

### VPS release
Verified installer; least-privilege systemd service; HTTPS; private router connectivity; backups; safe upgrade/rollback; access control; no public router API exposure; operational monitoring.

## Explicit not-ready conditions

Do not start a feature that depends on an unknown data source, untested router behavior, unresolved identity attribution, unspecified data retention, or a UX that implies more certainty than the telemetry provides.
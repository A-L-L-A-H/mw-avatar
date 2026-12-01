# AVATAR & RADAR — Product Boundaries, Privacy and Truthfulness

## Parent brand versus product

- **AVATAR** is the parent brand: Independent Systems Workshop.
- **Products** are reusable tools built/owned by AVATAR.
- **Services** are client-specific implementation, integration and operational work.
- **Workshop** contains experiments and research.
- **RADAR** is the first product, not the whole AVATAR identity.

## RADAR scope

RADAR is network activity and usage analytics, initially MikroTik-first. It is not a packet-content interception tool, employee spying system, or guarantee of full domain/URL visibility.

## Visibility limits

- HTTPS generally hides page paths and content from network telemetry.
- DNS categorization only works when relevant DNS metadata is visible and attributable.
- Encrypted DNS, VPNs, tunnels, proxies, shared IPs, CDN infrastructure and hardware offload can limit or distort classification.
- NetFlow/IPFIX provides flow metadata and counters, not message contents.
- DHCP/MAC identifies a network endpoint, not necessarily a human.
- Hotspot, PPPoE or RADIUS usernames can provide stronger account attribution, but account attribution still does not prove who physically used a device.
- Traffic categories are indicators based on observed evidence, not proof of intent or proof that a person viewed content.
- “Google” traffic may be difficult to break into individual services without additional evidence.

The UI should display telemetry source, last-seen time, freshness and confidence/evidence where possible. Missing or stale telemetry must never be displayed as zero or as live.

## Privacy and authorized operation

Monitoring must be configured by an authorized network owner/operator for a legitimate operational purpose. Provide clear notice to affected users where required. Collect only necessary metadata, apply retention limits, restrict access by role, audit administrative access and exports, secure backups and provide deletion procedures. Do not collect private message contents or credentials.

## Router security

- Use a dedicated read-only MikroTik account for the initial monitoring integration.
- Do not expose RouterOS API ports directly to the public internet by default.
- Prefer WireGuard/site-to-site VPN or a future outbound Edge Collector for remote sites.
- Encrypt router credentials at rest and protect the encryption key separately from database backups.
- Redact secrets and sensitive identifiers from logs.

## Truthfulness in marketing

Never invent customers, testimonials, metrics, certifications, service levels, compatibility or features. Clearly label concept screens and mockups. Distinguish planned, prototype, beta and released capabilities. Do not claim RouterOS version compatibility until verified against a lab router and documented tests.

## Product design rule

AVATAR can have a cheeky public brand. Administrative and analytics interfaces must remain clear, calm, precise and professional. Attitude belongs in the brand voice; safety-critical status, permissions and telemetry quality must never be ambiguous.
# AVATAR / RADAR — Remaining Decisions & Assumptions

Core brand, product boundaries, architecture direction and MVP sequence are documented. The following inputs are intentionally left open because they depend on the real owner, customer, hardware and commercial context. They must be resolved at the relevant delivery gate, not guessed in public copy.

## 1. Required before public website launch

| Decision/input | Current recommendation | Needed from owner |
|---|---|---|
| Official contact email | Use a dedicated domain mailbox | Confirm exact address |
| Public business identity | Show only verified owner/company details | Legal/business name, if intended to publish |
| Contact channel | Email form/mailto first; WhatsApp only if intentionally published | Confirm destination |
| Social profiles | Show only real active profiles | URLs, or omit |
| Language | English as primary brand voice; Indonesian may be added as a deliberate localized version | Confirm whether launch needs bilingual pages |
| Product availability | Mark RADAR as prototype/coming soon until pilot works | Confirm status before publishing |
| Service availability | Describe capabilities; discuss scope per inquiry | Confirm which services can actually be delivered now |
| Brand/name clearance | Check relevant company/trademark/domain conflicts before commercial launch | Owner/legal review |

Do not put placeholder email addresses, invented office addresses or imaginary social accounts on the site.

## 2. Required before MikroTik integration is declared supported

| Input | Recommendation | Why it matters |
|---|---|---|
| First pilot router | Use the actual client router | Determines real API fields/capabilities |
| Model/board and architecture | Record exact output from router | Hardware/architecture can affect features |
| RouterOS version | Record exact installed version and packages | API, REST and menu/field support differ |
| Network topology | Diagram WAN/LAN/bridge/VLAN/NAT and offload path | Determines what telemetry sees |
| Access mode | Dedicated read-only RouterOS user | Least privilege |
| Transport | API-SSL with trusted certificate, or REST over HTTPS for supported v7 setup | Protect credentials |
| User access method | Identify DHCP, HotSpot, PPPoE, RADIUS or combinations | Determines attribution evidence |
| Traffic counters | Verify which counter source truly gives interface/session/device totals | Do not infer per-user stats from aggregate interface data |
| DNS visibility | Start disabled; assess existing approved resolver/log source | Avoid silent router/client changes |

Integration may be scaffolded before this information is available. Public compatibility claims and per-user analytics acceptance must wait for lab validation.

## 3. Required before desktop packaging

Recommendation: select the operating system actually used by the first pilot laptop and support it first. Do not promise cross-platform packaging at the start.

Confirm:
- Windows/macOS/Linux and exact OS release.
- CPU architecture.
- Installer preference and update rights.
- User-scoped or machine-wide installation.
- Where local data and encryption key are stored.
- Whether multiple OS accounts need to access the same dataset.

Wails is the preferred desktop shell, but exact major version and build toolchain should be selected only after a tiny packaging spike on the target OS.

## 4. Required before VPS pilot

Confirm:
- VPS provider, OS release and architecture.
- Domain/subdomain: proposed radar.avatar.net.id.
- DNS control and TLS certificate path.
- CPU, RAM, disk and expected router count/device volume.
- Whether the customer can establish WireGuard/site-to-site routing.
- Backup destination and retention.
- Who performs OS patching and operational support.

A VPS is not automatically able to reach a private router behind NAT. Do not plan around public RouterOS management ports.

## 5. Product/commercial decisions for later

- RADAR licensing/pricing and whether it is per installation, per router, per site or service-supported.
- Update/support policy and end-of-support rules.
- Whether a hosted offering is ever desired. This is not the current MVP.
- Whether multi-tenant access is required. Current MVP is one installation/workspace for one operator/customer environment.
- Data retention policy approved by customer and applicable legal obligations.
- Whether RADIUS integration is required by the first pilot.

Do not build billing, tenant isolation or SaaS account management before a validated requirement.

## 6. Safe default assumptions until confirmed

- Parent brand is AVATAR.
- Brand descriptor is Independent Systems Workshop.
- RADAR is first product.
- Local-first single-installation workflow is first.
- Go modular monolith, embedded UI, SQLite.
- Wails as preferred desktop wrapper, pending target OS spike.
- RouterOS integration read-only.
- Local listener loopback-only.
- DNS and flow telemetry opt-in and phased.
- Sensitive category outputs network-aggregate by default.
- No invented claims or compatibility promises.

Update this file when an owner decision is made; then update the relevant source-of-truth document and issue acceptance criteria.
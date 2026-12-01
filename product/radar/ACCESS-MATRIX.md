# RADAR — Application Roles, Permissions & User Scopes

## 1. Two identities, two purposes

RADAR has two separate identity systems:

- **Application account:** a person who signs in to the RADAR application.
- **Network identity:** an account observed from a MikroTik or associated network system (HotSpot, PPP/PPPoE, RADIUS, etc.).

They must never be conflated. An application account may be linked to one or more network identities only through an explicit, auditable mapping. The mapping must be time-bounded and evidence-backed.

A DHCP device is not automatically a person. Do not automatically create an application account for every DHCP lease.

## 2. Initial roles

| Role | Purpose | Typical scope |
|---|---|---|
| Super Admin | Owns the installation, security settings and full administration | Entire installation |
| Admin | Operates routers, device registry, users and reports | Assigned installation/sites |
| Analyst | Reviews telemetry and reports | Assigned installation/sites and approved data classes |
| Viewer | Read-only operational visibility | Explicitly assigned site/router |
| Member (P0, gated) | Self-service usage view | Only explicitly linked network identity and approved devices |

The local pilot must support administrator-created Member accounts and a safe My Usage view when identity mapping is verified. Analyst and Viewer are operational roles. If a network source cannot support reliable mapping, the Member account remains unlinked and must not display invented personal usage.

## 3. Permission matrix

Legend: **Full** = create/read/update/delete as documented; **Read** = view only; **Scoped** = only assigned scope; **Aggregate** = summaries only; **No** = inaccessible.

| Capability | Super Admin | Admin | Analyst | Viewer | Member (P0, gated) |
|---|---|---|---|---|---|
| Manage app accounts/roles | Full | Limited by Super Admin policy | No | No | No |
| Manage router profiles | Full | Full | No | No | No |
| View router health | Full | Full | Read | Scoped read | No |
| View device inventory | Full | Full | Read | Scoped read | Assigned only |
| View network sessions | Full | Full | Read | Scoped read | Own linked session only |
| View interface traffic | Full | Full | Read | Scoped read | No |
| View device/session usage | Full | Full | Read if permitted | Scoped read | Own linked usage only |
| View sensitive category aggregates | Full with audit | Aggregate and audited | Aggregate if granted | No by default | No |
| View sensitive category by person | No default feature | No default feature | No | No | No |
| Configure collectors | Full | Full | No | No | No |
| Export reports | Full/audited | Permission-based/audited | Permission-based/audited | No by default | Own approved usage summary only after identity mapping |
| Read audit logs | Full | Limited | No | No | No |
| Backup/restore | Full | Permission-based | No | No | No |
| Change security settings | Full | Limited | No | No | No |

Sensitive categories are network-level aggregates by default. Do not create named-person histories for sensitive content classes in the default product.

## 4. Scopes

Use authorization scopes independent of role:

- Installation scope: all data in the local installation.
- Site scope: routers and data belonging to an assigned site.
- Router scope: one or more assigned routers.
- Identity scope: one explicitly linked network identity and its evidence-backed sessions/devices (Member P0, gated by verified mapping).

Every API query must apply both role permission and scope. Never rely on the frontend to hide rows.

## 5. Account-to-network mapping

Admin workflow:
1. Create or invite an application account.
2. Select a supported network identity from discovered records.
3. Review mapping evidence (source, username/account, router/NAS, session time and device/address).
4. Confirm the mapping manually.
5. Set a validity period or allow an auditable revocation.
6. Record actor and reason in audit log.

Do not auto-link based only on display name, IP or MAC. If the source cannot reliably resolve a network identity, show that the self-service view is unavailable.

## 6. Member self-service guardrails

Member self-service is part of the P0 account model, but personal usage visibility is gated on verified mapping:
- They see only their own explicitly linked account/device/session and approved usage summary.
- They cannot browse other users, router configuration, global traffic or source credentials.
- They cannot see sensitive-category details.
- Shared device usage must be marked shared/ambiguous, not assigned to one person.
- Unlinked or low-confidence records remain hidden.
- Account mapping changes are auditable and revocable.

## 7. Acceptance tests

- Every route/API endpoint checks role and scope server-side.
- A Viewer cannot change a router or manage users.
- Analyst cannot read credentials or change configuration.
- A Viewer assigned to Site A cannot query Site B by changing URL or API parameters.
- A Member cannot query another identity by changing an identifier.
- Revoking a mapping immediately revokes scoped data access.
- Sensitive categories remain aggregate-only.
- Export endpoints enforce the same scope and audit policy.
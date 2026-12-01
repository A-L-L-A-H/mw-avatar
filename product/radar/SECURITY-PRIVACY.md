# RADAR — Security, Privacy & Threat Model

## 1. Security posture

RADAR observes networks administered by an authorized owner/operator. It is not a covert monitoring product. The implementation must minimize collection, protect credentials, enforce access server-side and clearly show where telemetry is missing or uncertain.

## 2. Assets to protect

- RADAR application accounts and sessions.
- MikroTik credentials and router management addresses.
- Network identity and device inventory.
- Session timestamps and usage metadata.
- DNS/flow/category observations if enabled.
- Reports and exports.
- Database, backups and encryption keys.
- Audit logs and deployment secrets.

## 3. Threat actors and failure modes

- Unauthorized local user using an unattended laptop.
- Remote attacker reaching an accidentally exposed local service.
- Unauthorized VPS login or credential stuffing.
- Compromised VPS or stolen database/backup.
- Malicious or misconfigured router endpoint.
- Insider with excessive report/export permissions.
- Accidental credential leakage in logs, crash reports or screenshots.
- Data misattribution due to IP reuse, NAT, shared devices or MAC randomization.
- Collector bugs causing duplicate, missing or stale telemetry.

## 4. Trust boundaries

1. Desktop user ↔ local RADAR UI/API.
2. RADAR process ↔ SQLite and secret key.
3. RADAR collector ↔ router management API.
4. Browser/user ↔ VPS reverse proxy ↔ RADAR.
5. Edge collector ↔ self-hosted server (future).
6. Operator ↔ export/backup files.

Do not assume local means trusted. A local database can contain sensitive network data.

## 5. Authentication and authorization

- First-run setup is permitted only when no app user exists.
- Bootstrap operation is atomic and concurrency-safe.
- No default password or shared default account.
- Argon2id password hashing with reviewed parameters.
- Session identifiers are random, protected and rotated after authentication.
- Cookies: Secure on HTTPS, HttpOnly, SameSite appropriate to deployment.
- CSRF protection for cookie-authenticated state changes.
- Login rate limits, generic failure messages and session expiry.
- RBAC enforced in backend handlers/use-cases.
- Initial roles: Super Admin, Admin, Analyst and Viewer.
- Disable accounts without deleting audit history.
- Self-registration off by default; invite/admin-created accounts only.

Suggested permission families: user management, router management, settings, analytics read, sensitive aggregate read, export, audit read, backup/restore.

## 6. Router credential handling

- Use a dedicated least-privilege account on each router.
- Read-only behavior in MVP. No firewall, NAT, queue, DNS, address-list, logout or configuration mutations.
- Prefer API-SSL with validated TLS certificate or REST over HTTPS with trusted certificate.
- Never downgrade to plain HTTP for production credentials.
- Never disable certificate validation silently.
- Encrypt credentials using an authenticated encryption scheme.
- Keep encryption key outside the SQLite file; protect it with OS keystore where possible or a restricted local key file with explicit backup procedure.
- Redact secrets from logs, UI errors, diagnostics and support bundles.
- Rotate credentials and record the change in audit events.
- Restrict router API to the RADAR host/tunnel IP and trusted management network.

## 7. Local deployment

- Bind to 127.0.0.1 by default.
- Do not advertise a LAN-access URL unless user explicitly enables LAN mode.
- LAN mode requires strong authentication, firewall guidance and HTTPS/reverse proxy where appropriate.
- Database directory readable only by the owning OS account.
- Never store database, key or logs in a public web directory.
- Use OS credential storage where feasible.
- Auto-lock or require reauthentication for sensitive admin operations.

## 8. VPS deployment

- Dedicated unprivileged service account.
- Strict file permissions for configuration, DB, keys and logs.
- Reverse proxy terminates TLS; HSTS only after TLS is verified.
- Firewall exposes only required web ports and admin access path.
- Router management ports are not publicly exposed.
- Use WireGuard/site-to-site tunnel or future outbound edge collector for private routers.
- Secure cookies and CSRF protection.
- No secrets in command-line arguments, shell history or world-readable environment files.
- Backup encryption and restore drill.
- OS security updates and service log rotation.
- Document admin recovery and emergency access.

## 9. Privacy and collection boundaries

- Monitoring must be authorized and disclosed to network users as required by local rules and policy.
- Collect network metadata only; do not capture payloads or private messages.
- Do not decrypt HTTPS or install interception certificates.
- DNS metadata is opt-in and source-limited.
- Sensitive content categories are aggregate-by-network by default; do not show a named person's sensitive category history in the default UI.
- Device/account attribution is not a verified statement about the human using the device.
- Provide retention, export and deletion controls.
- Record who accessed or exported sensitive operational data.
- Limit raw telemetry retention; prefer aggregate reporting for long history.
- The product should not produce automated moral, employment, disciplinary or personal-behavior judgments.

## 10. Audit events

At minimum: login success/failure (without passwords), logout, bootstrap completion, role changes, account changes, router add/edit/disable, credential rotation, configuration changes, data export, backup/restore and retention/purge actions.

Audit entries should be append-oriented, timestamped and redacted. Protect against log injection and unbounded log growth.

## 11. Security acceptance tests

- Concurrent first-run calls cannot create two Super Admin accounts.
- Session cookies have expected flags in local and VPS modes.
- CSRF test covers all cookie-authenticated mutations.
- Every role is tested against every privileged endpoint.
- Secrets are not present in DB plaintext, logs, error output or support bundle.
- Certificate validation rejects untrusted certs unless explicitly configured with a trust anchor.
- Local listener is loopback-only by default.
- Service process is not root.
- Router connection timeout does not hang UI or leak credentials.
- Backup can be restored with documented key handling.
- Export permission is enforced server-side.
- Stale telemetry never appears as live.

## 12. Incident and recovery

Document how to disable a compromised router profile, rotate router credentials, revoke app sessions, recover the Super Admin, restore a backup, rotate encryption keys, inspect audit events and purge retained observations. A security incident must not require editing SQLite by hand.
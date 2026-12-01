# RADAR — Installation & Operations Specification

## 1. Deployment modes

The same Go application and domain/use-case layer must support multiple modes.

| Mode | Runtime | Data | Access |
|---|---|---|---|
| Local browser pilot | RADAR process serves embedded UI on loopback | Local SQLite | Same laptop browser |
| Desktop all-in-one | Native desktop shell (preferred Wails) hosts the same Go engine/UI | Local SQLite in OS app-data directory | Native window |
| Self-hosted VPS | Headless RADAR server process under systemd | Persistent SQLite initially; evaluate PostgreSQL only with evidence | HTTPS via reverse proxy |
| Future edge | Lightweight collector and outbound sync | Local queue/buffer | Secure outbound to owned server |

A deployment mode is not a separate product or codebase.

## 2. First-launch experience

1. Welcome screen explains local storage and monitoring limitations.
2. Check whether a Super Admin exists.
3. If not, show create-admin flow; no default credentials.
4. Validate username/password and create account in one atomic operation.
5. Mark bootstrap complete and require sign-in.
6. Show a short setup checklist: add router, test access, discover sources, choose collection features, start monitoring.
7. Explain any required router-side prerequisites before enabling an optional collector.
8. Display setup health and last successful observation.

Never auto-change MikroTik configuration. Any future optional setup helper must show a diff, ask explicit consent, provide rollback and record the action.

## 3. Suggested CLI contract

Keep the CLI small and stable:
- radar — open desktop app if installed; otherwise show concise help.
- radar desktop — open native desktop shell.
- radar serve — run embedded web UI/API (loopback by default for local use; explicit public bind requires secure configuration).
- radar doctor — check local runtime, permissions, database and connectivity prerequisites without printing secrets.
- radar backup create / radar backup verify — controlled backup workflows.
- radar version — version/build info.

Do not expose arbitrary router commands or script execution through the CLI.

## 4. Files and directories

Use OS-specific app-data paths in desktop mode and an explicit configurable data directory in server mode. Example logical layout:

    data/
      radar.db
      secrets/
      backups/
      logs/
      config/

Database, keys and logs must not be served by the frontend. Restrict file permissions. Keep keys separate from DB backup and explain how to preserve them safely.

## 5. Local network behavior

- Default listener: loopback only.
- Router management connection is outbound from RADAR host to router.
- If laptop changes networks or sleeps, mark collector stale and resume with bounded backoff when route returns.
- Offline UI/history remains available.
- No new telemetry can be collected while the laptop has no route to the router.
- Do not create public relay or cloud dependency for local mode.

## 6. Desktop packaging

Wails is the preferred shell, pending validation of the selected runtime and pilot OS. The UI and Go services must not depend on Wails bindings so the same frontend and domain services can run in browser/local and VPS modes.

Packaging requirements:
- Installer/uninstaller for the selected OS.
- App icon derived from final AVATAR/RADAR identity.
- User-scoped data directory.
- Upgrade path preserves DB and keys.
- Logs and support bundle location visible.
- Desktop app must not require Docker or external database services.

Pick the first supported OS based on the actual pilot laptop. Do not claim Windows/macOS/Linux support until packages and upgrade flows are tested on each.

## 7. VPS installation

Installer (for example install.sh) must:
1. Verify supported OS and CPU architecture.
2. Verify release signature/checksum before use.
3. Create a dedicated unprivileged system user and directories.
4. Install versioned binary and service unit.
5. Configure persistent DB and secrets location.
6. Configure reverse proxy/HTTPS using a documented approach.
7. Start service and expose first-run bootstrap over HTTPS.
8. Report status and troubleshooting steps.
9. Preserve data and create backup before upgrade.
10. Provide rollback and documented uninstall.

No unverified remote script piped to root shell. No passwords in shell history, URLs or process arguments.

## 8. VPS-to-router reachability

A typical router is behind private addressing/NAT. Do not expect a public VPS to reach its management address automatically.

Approved paths:
- WireGuard or a site-to-site tunnel with explicit routing/firewall policy.
- Future Edge Collector inside the customer network making authenticated outbound connections to the VPS.

Do not publish 8728/8729 or router web management to the public internet as a convenience shortcut.

## 9. Backup/restore and upgrades

- Backup must include DB and a manifest of required key/config dependencies.
- Encrypt backup where it contains network identities or sensitive metadata.
- Verify backup integrity and restore to a test location.
- Document key loss implications.
- Upgrade runs schema migrations with backup-first behavior.
- On migration failure, preserve previous data and provide rollback path.
- Uninstall should clearly distinguish removing binaries from deleting user data.
- Purge and retention tasks must be auditable.

## 10. Operational diagnostics

Expose a local admin diagnostics view and safe diagnostic command output:
- App version/build.
- OS and architecture.
- DB migration version and health.
- Disk space.
- Collector/source status and last success.
- Router reachability summary.
- Clock/timezone.
- Last backup status.
- No password, key, full sensitive URL, or private data dump.

## 11. Release channels

Use versioned releases and at minimum:
- Preview/beta for pilot users.
- Stable for general deployment after upgrade/restore testing.

Release notes must list new features, compatibility changes, migrations, known limitations and security fixes. Never silently auto-upgrade a customer installation in the MVP.
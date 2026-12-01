# AVATAR / RADAR — QA and Acceptance Test Plan

Testing is part of the product, not a final polish task. A page or dashboard that renders is not proof that the feature works.

## 1. AVATAR website QA

### Functional
- Every documented route resolves.
- Navigation links, dropdowns, breadcrumbs and CTAs point to real routes.
- Mobile menu opens, closes and is keyboard-operable.
- Contact destination is configured; mailto fallback opens correctly if no backend exists.
- No button advertises an action it does not perform.
- Brand-studies route is not in public navigation.

### Content
- AVATAR is parent brand; Products, Services and Workshop remain distinct.
- RADAR is first product only.
- No fabricated testimonials, clients, metrics, company history, certifications or feature claims.
- Product preview is labelled illustrative until the real application exists.
- Service descriptions state capabilities rather than guarantees.

### Design/accessibility
- Test at narrow mobile, tablet, desktop and wide desktop sizes.
- Check heading hierarchy, keyboard focus, contrast, form labels, link names and SVG labels.
- Check prefers-reduced-motion.
- Check layouts with long text and no imagery.
- Every route uses deliberate composition; repeated generic card sections are rejected.
- Verify logo at favicon size and in one-color mode.

### SEO/performance
- Unique title/description and Open Graph metadata per route.
- Correct canonical domain after launch.
- Favicon and social images load.
- No broken assets, console errors or hydration errors.
- Images sized and optimized; avoid unnecessary client-side JavaScript.
- Lighthouse or equivalent checks on representative pages; record baseline, don't fabricate score.

## 2. RADAR automated test layers

### Unit
- Bootstrap state transition and atomic uniqueness.
- Password hashing and verification.
- Session rotation/expiry.
- RBAC permission matrix.
- Secret encryption/decryption and key-version handling.
- RouterOS sentence/response parsing.
- Counter delta math, wrap/reset and reboot detection.
- Time bucket and timezone conversion.
- Device/session attribution windows.
- Flow template parsing and sequence handling (P1).
- Category rule matching and expiry (P1).

### Integration
- SQLite migration from empty DB.
- Repository CRUD and transaction semantics.
- Auth middleware and CSRF.
- Every protected API route under each role.
- Credential storage/redaction.
- Collector start/stop and backoff.
- Export with time range and timezone.
- Backup/restore to a separate data directory.

### Adapter tests
- Sanitized API/REST fixtures from verified RouterOS releases.
- Permission-denied, bad password, certificate failure and timeout.
- Router reboot/version mismatch.
- Missing optional menu/package.
- Empty DHCP/HotSpot/PPP results.
- Counter reset.
- Unsupported capability state.

### End-to-end pilot
1. Fresh install.
2. First-run Super Admin creation.
3. Bootstrap endpoint closes.
4. Sign in and create a router profile.
5. Test connection.
6. Discover supported inventory/session/device data.
7. Start collection.
8. Verify source/freshness labels.
9. Check traffic totals against the router/source for matching time interval.
10. Export CSV and validate values/timezone.
11. Disconnect router and observe stale/offline state.
12. Reconnect and verify recovery without duplicate samples.
13. Restart RADAR and verify persistence.
14. Create backup, restore to separate directory and compare records.

## 3. Telemetry correctness

- Never show stale or missing readings as zero.
- Never attribute interface total to individual devices.
- Never merge overlapping interface and flow sources into a double-counted total.
- Preserve byte units, sample intervals and direction perspective.
- Distinguish sampled flow from complete counters.
- Mark inferred identity/category as inferred.
- Retain exporter/source and observation time.
- Handle timezone changes in display/export without changing UTC storage.

## 4. Security and privacy tests

- Local listener loopback by default.
- LAN mode requires explicit opt-in and authenticated access.
- No default credentials.
- No duplicate bootstrap under concurrent requests.
- No plaintext router credentials in DB or logs.
- Certificate validation is enforced.
- Secrets and personal/network identifiers are redacted from diagnostics.
- Sensitive category views default to network aggregate.
- Report export and audit permissions enforced server-side.
- Data retention purge works and is audited.
- Backup confidentiality/integrity and restore key handling verified.
- Service is not run as root on VPS.

## 5. Release checklist

- [ ] Build is reproducible enough for release pipeline.
- [ ] Dependencies and licenses reviewed.
- [ ] Unit/integration/E2E tests pass.
- [ ] Version and release notes set.
- [ ] RouterOS compatibility matrix updated with actual test evidence.
- [ ] Backup and restore tested.
- [ ] Installer/upgrade/rollback tested for target OS.
- [ ] Security review and secret scan pass.
- [ ] Known limitations published.
- [ ] Support diagnostics are safe and redact secrets.
- [ ] Pilot operator sign-off recorded.
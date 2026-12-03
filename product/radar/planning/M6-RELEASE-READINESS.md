# RADAR M6 — Release Readiness

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Proposed milestone specification. No work authorized.

---

## 1. Milestone Scope

| Item | Value |
|---|---|
| **Milestone ID** | `radar-m6` |
| **Name** | Release Readiness |
| **Target** | AV-025, AV-026, AV-027 complete |
| **Exit Gate** | Versioned binary, checksums, Wails packaging, diagnostics, honest state |
| **Duration** | 8–9 weeks after M0 |
| **Team** | Build, Ops, Quality, Security |

---

## 2. Required Owner Decisions

| Decision | ID | Required By | Default if Silent |
|---|---|---|---|
| Version for pilot release | OD-20 | T601 | Owner choice |
| Marketing site separation | OD-19 | T603 | Separate deployable |
| Public compatibility claims | OD-21 | T602 | "Tested on X" with matrix only |

---

## 3. Task Specifications

### T601 — Versioned Binary & Release Artifacts
- **Maps to:** AV-026 (partial — VPS installer), AV-025 (classification is P2 but versioning is M6)
- **Owner:** Ops
- **Depends On:** M5 complete, M4 complete
- **Files:** `.github/workflows/release.yml`, `apps/radar/internal/version/`, `apps/radar/scripts/sign-*`
- **Acceptance:**
  - Single version source: `apps/radar/internal/version/version.go` (Go), TS reads at build
  - Semantic versioning: `v<major>.<minor>.<patch>` + `-pilot`/`-rc` suffixes
  - `wails build` produces signed binaries for Windows/macOS/Linux
  - SHA256 checksums for every artifact
  - SBOM (CycloneDX) generated and published
  - Build metadata: commit SHA, timestamp, Go version, toolchain
  - Release notes template with provenance

### T602 — Diagnostics Bundle
- **Maps to:** AV-027 (partial — diagnostics)
- **Owner:** Build
- **Depends On:** M5 complete
- **Files:** `apps/radar/internal/diagnostics/*`, `apps/radar/internal/api/routes_admin.go`
- **Acceptance:**
  - `GET /api/v1/admin/diagnostics` — Super Admin only
  - Includes: daemon health, collector states, router connections, DB stats, memory/CPU, version
  - Provenance envelope on every section
  - No PII in diagnostics (MAC/IP redacted unless explicit consent)
  - Downloadable as JSON + text summary

### T603 — Honest State Communication
- **Maps to:** AV-025 (partial), AV-027
- **Owner:** Build + Ops
- **Depends On:** T601, T602
- **Files:** `apps/web/app/honest-state/*`, `apps/radar/internal/api/routes_status.go`
- **Acceptance:**
  - `/api/v1/status` returns: version, uptime, collector states, router connections, DB mode, auth mode
  - Explicit `DEMO`/`FALLBACK` indicators when workbench shows seeded data
  - No fake green lights; `UNAVAILABLE` shown when collectors down
  - Marketing site (separate deployable per OD-19) links to honest status page
  - Compatibility claims only from lab matrix (OD-21): "Tested on RouterOS v7.15, v7.16 with matrix attached"

### T604 — Wails Desktop Packaging Final
- **Maps to:** AV-026 (Wails desktop)
- **Owner:** Ops
- **Depends On:** T601
- **Files:** `apps/radar/wails.json`, `apps/radar/scripts/package-*`
- **Acceptance:**
  - Windows: signed `.exe` installer, shortcuts, uninstaller, auto-update awareness
  - macOS: signed `.dmg`, notarized, Gatekeeper compatible
  - Linux: `.AppImage`, `.deb`, `.rpm`, desktop entry
  - Each passes smoke test: install → launch → daemon → UI → health
  - Checksums and SBOM published with each

### T605 — Release Acceptance Tests
- **Owner:** Quality
- **Depends On:** T601–T604
- **Files:** `apps/radar/test/release/*`
- **Acceptance:**
  - Binary verification: checksums match, signatures valid
  - Installer test on each OS: clean install, launch, health, uninstall
  - Upgrade test: previous version → new version, data preserved
  - Diagnostics bundle generates without error
  - Honest status page shows correct state (no fake greens)
  - Runs in CI on exact release SHA

---

## 4. M6 Exit Gate (All Required)

- [ ] Versioned binary with checksums and SBOM
- [ ] Diagnostics bundle for Super Admin
- [ ] Honest state communication (no fake greens, explicit DEMO/FALLBACK)
- [ ] Wails desktop packages for all 3 OSes, signed, smoke tested
- [ ] Release acceptance tests pass on exact release SHA
- [ ] Compatibility claims only from lab matrix

---

## 5. Parallelization

| Group | Tasks | Can Start After |
|---|---|---|
| A | T601, T602 | M5 + M4 complete |
| B | T603 | T601, T602 |
| C | T604 | T601 |
| D | T605 | T601–T604 |

---

*This milestone spec is derived from read-only audit. No implementation changes were made.*
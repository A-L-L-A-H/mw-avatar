# RADAR — Test & Release Strategy

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Consolidated strategy. No implementation authorized.

---

## 1. Test Strategy Summary (from TEST-STRATEGY.md)

| Layer | Framework | Gate |
|---|---|---|
| Unit | `testing` (Go), `vitest` (TS) | PR checks |
| Integration | `testing` + testcontainers | PR checks |
| Contract | OpenAPI validation | PR checks |
| Adversarial | Custom suite | **T013 (CI gate), Release** |
| E2E | Wails + Playwright | M0 T014, M1 T104, M6 T605 |
| Lab | Custom harness | **M1 T102 (artifact)** |

**Adversarial suite is the release gate** — covers all P0 privacy/security gates.

---

## 2. Release Strategy

### 2.1 Versioning (D-R11 / OD-04)

| Scheme | Policy |
|---|---|
| **Stable** | `/api/v1/` — no breaking changes |
| **Breaking** | `/api/v2/` — new major version |
| **Semantic** | `v<major>.<minor>.<patch>` + `-pilot`/`-rc` suffixes |
| **Single source** | `apps/radar/internal/version/version.go` (Go); TS reads at build; Wails embeds |

### 2.2 Release Types

| Type | Trigger | Artifacts | Gates |
|---|---|---|---|
| **Pilot Build** | M0 complete + owner approval | Signed binaries (3 OS), checksums, SBOM | M0 exit gate |
| **Pilot Refresh** | M1/M2/M3 complete | Updated binaries, checksums | Milestone exit gate |
| **Release Candidate** | M6 complete + owner approval | Signed binaries, checksums, SBOM, release notes | M6 exit gate |
| **Stable Release** | RC validated + owner approval | Same + promotion | Owner decision |

### 2.3 Artifact Requirements (Every Release)

| Artifact | Format | Verification |
|---|---|---|
| Binary (Windows) | `.exe` installer (signed) | SHA256, signature, SBOM |
| Binary (macOS) | `.dmg` (signed, notarized) | SHA256, signature, SBOM |
| Binary (Linux) | `.AppImage`, `.deb`, `.rpm` | SHA256, signature, SBOM |
| Checksums | `SHA256SUMS` + `SHA256SUMS.sig` | GPG verify |
| SBOM | CycloneDX JSON | `syft` or `cyclonedx-gomod` |
| Release Notes | Markdown | Template with provenance |

### 2.4 Exact-SHA CI Contract (D-020 / D-R12)

| Requirement | Enforcement |
|---|---|
| CI triggers on exact commit SHA | No branch glob; `workflow_dispatch` with SHA input |
| Go toolchain pinned | `go.work` + CI `go-version: '1.23.2'` |
| Node/Bun toolchain pinned | `package.json` `packageManager` + CI `setup-node` |
| Race detector clean | `go test -race ./...` passes |
| Artifact metadata published | Checksums, SBOM, build info on every CI run |
| Green on exact SHA required | No merge/promotion without green exact-SHA CI |

---

## 3. CI Pipeline Stages

```yaml
# .github/workflows/ci.yml (conceptual)
stages:
  - lint:
      go: [vet, fmt, golangci-lint]
      ts: [eslint, prettier, tsc --noEmit]
  - unit:
      go: [test -race ./...]
      ts: [vitest run]
  - contract:
      go: [generate openapi; validate spec]
      ts: [generate client from spec; validate]
  - integration:
      go: [testcontainers router mock; integration tests]
  - adversarial:
      go: [test/adversarial/...]  # MUST PASS
  - e2e:
      wails: [build; install; launch; health]  # M0, M1, M6
  - artifact:
      go: [build; sign; checksum; sbom]
      publish: [SHA256SUMS, SBOM, binaries]
```

**Gate:** `adversarial` stage must pass for any merge to main and all releases.

---

## 4. Desktop Packaging & Distribution (Wails)

| OS | Format | Signing | Distribution |
|---|---|---|---|
| Windows | NSIS/Inno `.exe` | Authenticode (EV cert) | GitHub Releases, winget |
| macOS | `.dmg` | Developer ID + Notarization | GitHub Releases, Homebrew |
| Linux | `.AppImage`, `.deb`, `.rpm` | GPG sign | GitHub Releases, package repos |

**Auto-update awareness:** Version check endpoint (`/api/v1/version/check`); no auto-install. User initiates update.

---

## 5. Release Checklist (Per Release)

### Pre-Release
- [ ] All milestone exit gates passed
- [ ] Owner approval recorded
- [ ] Exact-SHA CI green on release candidate SHA
- [ ] Adversarial suite passes
- [ ] Lab matrix artifact attached (for pilot/RC)
- [ ] Release notes drafted with provenance

### Release Execution
- [ ] Tag exact commit: `git tag -s vX.Y.Z-pilot <SHA>`
- [ ] CI builds artifacts on tag
- [ ] Artifacts: binaries, checksums, SBOM, release notes
- [ ] GPG sign `SHA256SUMS`
- [ ] Publish to GitHub Releases
- [ ] Verify downloads: checksums match, signatures valid

### Post-Release
- [ ] Smoke test each OS binary
- [ ] Update version check endpoint
- [ ] Announce with honest state (no fake greens)
- [ ] Compatibility claims only from lab matrix

---

## 6. Rollback Plan

| Scenario | Action |
|---|---|
| Binary fails smoke test | Unpublish release; tag previous; investigate |
| Critical security issue | Emergency patch → new RC → expedited release |
| Lab matrix invalidated | Withdraw compatibility claims; block pilot |
| CI artifact corruption | Rebuild from same SHA; re-verify checksums |

---

## 7. Verification Checklist

- [x] Test strategy consolidated from TEST-STRATEGY.md
- [x] Release types defined with gates
- [x] Artifact requirements explicit
- [x] Exact-SHA CI contract detailed
- [x] CI pipeline stages with adversarial gate
- [x] Desktop packaging per OS
- [x] Release checklist pre/during/post
- [x] Rollback plan documented
- [x] No fabricated values

---

*This strategy consolidates TEST-STRATEGY.md and IMPLEMENTATION-ROADMAP.md release sections. No implementation changes were made.*
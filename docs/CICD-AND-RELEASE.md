# CI/CD, Docker & Release Guide

## Architecture Overview

```text
Local Dev -> Push `dev` -> CI Quality Gates (Bun, Go, Security, Docker Compose)
                                 |
                                 v
                        PR `dev` -> `main`
                                 |
                                 v
                    Merge `main` -> Release Pipeline
                      (SemVer Tag + GitHub Release + GHCR Images)
```

## Branch Strategy

- `dev`: Integration and development branch. All changes are tested here first.
- `main`: Production-ready branch. Protected by CI quality gates.

## Docker Compose Stack

The stack in [`docker-compose.yml`](../docker-compose.yml) runs two services on `avatar-net`:

1. `web` (`Dockerfile`): Next.js 16 standalone app on port `3000`, healthcheck at `/api/health`.
2. `radar` (`apps/radar/Dockerfile`): Go 1.26 RADAR daemon on port `8787`, healthcheck at `/api/v1/health`, persistent volume `radar-data` at `/app/data`.

### Local Usage

```bash
cp .env.example .env
# Fill in RADAR_ENCRYPTION_KEY, RADAR_SESSION_SECRET, RADAR_API_TOKEN
docker compose config --quiet
docker compose up -d --build
```

## CI/CD Workflows

- **CI** ([`.github/workflows/ci.yml`](../.github/workflows/ci.yml)): Runs on push/PR to `dev` and `main`.
  - `bun`: `tokens:check`, `rules:lint`, `lint`, `test:db`, `test:web`, `test:ui`, and workspace builds.
  - `go`: Builds RADAR embedded UI and runs `go test -race ./...` for `apps/radar`, `apps/e-isp`, and `apps/calo`.
  - `security`: Gitleaks secret scan and `govulncheck` on `apps/radar`.
  - `docker`: Validates `docker compose config`, builds `web` and `radar` images, starts the stack, and verifies both healthchecks.
- **Release** ([`.github/workflows/release.yml`](../.github/workflows/release.yml)): Runs on push to `main` or manual dispatch.
  - Computes next SemVer tag (`vMAJOR.MINOR.PATCH`), creates a GitHub Release with generated notes, and pushes `web` and `radar` images to `ghcr.io`.

## Rollback Procedure

1. Identify the previous stable tag (e.g., `v0.1.0`).
2. Pull and deploy the previous GHCR image tags (`ghcr.io/a-l-l-a-h/mw-avatar/web:v0.1.0` and `radar:v0.1.0`), or revert the merge commit on `main`.

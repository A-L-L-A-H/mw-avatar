# AVATAR Monorepo

Independent Systems Workshop monorepo containing the public web presence and the Go-powered **RADAR** network analytics tool.

## Workspace Layout

```text
.
├── apps/
│   ├── web/            # Next.js 16 bilingual website (EN/ID) + RADAR Live Workbench
│   └── radar/          # Go 1.23+ MikroTik-first, offline-first network analytics engine & CLI
├── package.json        # Monorepo root scripts & Bun workspaces
├── bun.lock            # Deterministic Bun install lockfile
└── .env.example        # Configurable environment variables (no secrets)
```

## Quickstart

### 1. Web App (`apps/web`)
```bash
bun run dev      # Starts Next.js on http://localhost:3000
bun run build    # Production build for apps/web
bun run lint     # TypeScript check for apps/web
bun run test:web # Runs unit tests for shared RADAR analytics logic
```

### 2. RADAR Go Engine (`apps/radar`)
Requires Go 1.23+ (zero external dependencies; uses Go standard library only):
```bash
bun run radar:test   # Run Go unit tests across classifier, parser, analytics, and HTTP API
bun run radar:build  # Compile binary to apps/radar/bin/radar
bun run radar:serve  # Start local RADAR API daemon on http://127.0.0.1:8787
```

When `RADAR_API_URL=http://127.0.0.1:8787` is set for `apps/web`, the server-side `/api/radar` route connects live to the Go daemon. Without a running daemon, `/api/radar` falls back cleanly to an identical in-memory analytics engine so the interactive workbench remains functional offline.

## Web Deployment (Coolify + Bun)

The web workbench is containerized with Bun and a Next.js standalone server.

- `docker compose up --build` builds and serves the web app on port `3000`.
- Coolify can use this repository's `docker-compose.yml` as its deployment source.
- Set `RADAR_API_TOKEN` in the deployment environment if the connected RADAR daemon requires bearer authentication. Leave optional integration variables empty to use honest preview/sandbox modes.
- CI uses Bun for the JavaScript/TypeScript workspace and Go for daemon tests (`.github/workflows/ci.yml`).

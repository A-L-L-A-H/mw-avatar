# syntax=docker/dockerfile:1
# Multi-stage build for AVATAR web (Next.js 16 standalone) using Bun, for Coolify.

FROM oven/bun:1-alpine AS deps
WORKDIR /app
COPY package.json bun.lock ./
COPY apps/web/package.json apps/web/package.json
COPY apps/radar-ui/package.json apps/radar-ui/package.json
COPY apps/radar/cmd/radar-desktop/frontend/package.json apps/radar/cmd/radar-desktop/frontend/package.json
COPY packages/ui/package.json packages/ui/package.json
COPY packages/db/package.json packages/db/package.json
COPY packages/admin-shell/package.json packages/admin-shell/package.json
COPY packages/radar-ui/package.json packages/radar-ui/package.json
RUN bun install --frozen-lockfile

FROM oven/bun:1-alpine AS builder
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
ENV NEXT_TELEMETRY_DISABLED=1
# Build workspace packages first (matching build:all sequence), then web app.
RUN bun run --filter @avatar/ui build && \
    bun run --filter @avatar/admin-shell build && \
    bun run --filter @avatar/radar-ui build && \
    bun run --filter @avatar/radar-ui-app build && \
    bun run --filter @avatar/web build

FROM oven/bun:1-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 PORT=3000 HOSTNAME=0.0.0.0
RUN addgroup -S avatar && adduser -S avatar -G avatar
COPY --from=builder /app/apps/web/.next/standalone ./standalone
COPY --from=builder /app/apps/web/.next/static ./standalone/apps/web/.next/static
COPY --from=builder /app/apps/web/public ./standalone/apps/web/public
RUN chown -R avatar:avatar /app
USER avatar
EXPOSE 3000
WORKDIR /app/standalone/apps/web
CMD ["bun", "server.js"]

# syntax=docker/dockerfile:1
# Multi-stage build for RADAR daemon (Go 1.26) using Bun base for consistency.

FROM oven/bun:1-alpine AS builder
WORKDIR /app

# Install Go
RUN apk add --no-cache go=1.26.0-r0

# Copy go modules first for caching
COPY apps/radar/go.mod apps/radar/go.sum ./apps/radar/
WORKDIR /app/apps/radar
RUN go mod download

# Copy source and build
COPY apps/radar/ ./apps/radar/
WORKDIR /app/apps/radar
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o bin/radar ./cmd/radar

FROM oven/bun:1-alpine AS runner
WORKDIR /app

# Install ca-certificates and tzdata for HTTPS/timezone support
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -S radar && adduser -S radar -G radar

# Copy binary
COPY --from=builder /app/apps/radar/bin/radar /app/bin/radar

# Data directory
RUN mkdir -p /app/data && chown -R radar:radar /app/data

USER radar
EXPOSE 8787
ENV RADAR_LISTEN_ADDR=0.0.0.0:8787
ENV RADAR_DATA_FILE=/app/data/radar.db
ENV RADAR_ENCRYPTION_KEY_FILE=/app/data/radar.db.key

CMD ["/app/bin/radar", "serve"]
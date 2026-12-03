# syntax=docker/dockerfile:1
# Multi-stage build for RADAR daemon (Go 1.26)

FROM golang:1.26.11-alpine AS builder
WORKDIR /src

RUN apk add --no-cache gcc musl-dev

# Copy go modules first for layer caching
COPY apps/radar/go.mod apps/radar/go.sum ./
RUN go mod download

# Copy source and build
COPY apps/radar/ ./
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/radar ./cmd/radar

FROM alpine:3.21 AS runner
WORKDIR /app

# Install ca-certificates, tzdata, and wget (for healthcheck)
RUN apk add --no-cache ca-certificates tzdata wget

# Create non-root user
RUN addgroup -S radar && adduser -S radar -G radar

# Copy binary
COPY --from=builder /out/radar /app/bin/radar

# Data directory
RUN mkdir -p /app/data && chown -R radar:radar /app/data

USER radar
EXPOSE 8787
ENV RADAR_LISTEN_ADDR=0.0.0.0:8787
ENV RADAR_DATA_FILE=/app/data/radar.db
ENV RADAR_ENCRYPTION_KEY_FILE=/app/data/radar.db.key

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -q -O - http://127.0.0.1:8787/api/v1/health >/dev/null 2>&1 || exit 1

CMD ["/app/bin/radar", "serve"]

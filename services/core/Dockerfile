# syntax=docker/dockerfile:1.6
#
# Core Backend image (spec 009).
# Multi-stage Alpine per .ai/steering/tech-stack.md.
# Port 5000 is the default of services/core/main.go (PORT env, default "5000").
# This Dockerfile does not set ENV PORT; the code's default is the contract.

FROM golang:1.26-alpine AS builder
WORKDIR /src

# Dependencies first so they cache across source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/core .

FROM alpine:3.24 AS runtime

# ca-certificates for outbound HTTPS; tzdata so Europe/Lisbon (MI-09) works.
# su-exec lets the entrypoint drop from root to `app` after repairing /data ownership.
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata su-exec \
 && addgroup -S app && adduser -S -G app app \
 && mkdir -p /data && chown app:app /data

WORKDIR /app
COPY --from=builder /out/core /app/core
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod 0755 /app/docker-entrypoint.sh

# /data is the DB volume (DB_PATH=/data/core.db in compose). Declared so a fresh
# named volume is seeded from this directory with app ownership; an existing
# volume's ownership is repaired by the entrypoint at every start.
VOLUME /data

# Entrypoint runs as root only to fix /data ownership, then execs the binary
# as `app` (su-exec). The long-lived process is non-root.
USER root
EXPOSE 5000
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:5000/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/docker-entrypoint.sh"]
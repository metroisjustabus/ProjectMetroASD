# syntax=docker/dockerfile:1.6
#
# Notification image (spec 009).
# Multi-stage Alpine per .ai/steering/tech-stack.md.
#
# BUILD DEFERRED (spec 009 D4): services/notification/main.go is currently a comment-only
# stub with no func main (checked 2026-12-08). This Dockerfile is written against the
# canonical layout in docs/architecture.md §"Layout of a service" and will build once the
# entrypoint exists. Port 5001 is the expected default.

FROM golang:1.23-alpine AS builder
WORKDIR /src

COPY go.mod ./
RUN go mod download || true

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/notification . \
    || (echo "notification: build deferred (spec 009 D4) — no runnable main.go yet" && exit 1)

FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app && adduser -S -G app app \
 && mkdir -p /data && chown app:app /data

WORKDIR /data
COPY --from=builder /out/notification /app/notification

VOLUME ["/data"]

USER app
EXPOSE 5001
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:5001/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/notification"]
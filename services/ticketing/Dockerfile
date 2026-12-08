# syntax=docker/dockerfile:1.6
#
# Ticketing & Occupancy image (spec 009).
# Multi-stage Alpine per .ai/steering/tech-stack.md.
# Port 5001 is the default of services/ticketing/main.go (PORT env, default "5001").
# DB_PATH default is "ticketing.db"; WORKDIR is /data so it lives on a volume.
# This Dockerfile does not set ENV PORT or ENV DB_PATH; the code defaults are the contract.

FROM golang:1.23-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ticketing .

FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app && adduser -S -G app app \
 && mkdir -p /data && chown app:app /data

WORKDIR /data
COPY --from=builder /out/ticketing /app/ticketing

VOLUME ["/data"]

USER app
EXPOSE 5001
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:5001/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/ticketing"]
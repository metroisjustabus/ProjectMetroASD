# syntax=docker/dockerfile:1.6
#
# Core Backend image (spec 009).
# Multi-stage Alpine per .ai/steering/tech-stack.md.
# Port 5000 is the default of services/core/main.go (PORT env, default "5000").
# This Dockerfile does not set ENV PORT; the code's default is the contract.

FROM golang:1.23-alpine AS builder
WORKDIR /src

# Dependencies first so they cache across source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/core .

FROM alpine:3.20 AS runtime

# ca-certificates for outbound HTTPS; tzdata so Europe/Lisbon (MI-09) works.
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app && adduser -S -G app app

WORKDIR /app
COPY --from=builder /out/core /app/core

USER app
EXPOSE 5000
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:5000/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/core"]
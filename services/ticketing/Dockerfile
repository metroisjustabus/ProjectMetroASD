# Image for the Ticketing & Occupancy service (spec 009, spec 011).
# Multi-stage Alpine per .ai/steering/tech-stack.md.
# Build context: services/ticketing

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Pure-Go build (modernc.org/sqlite), so no C toolchain is needed.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/service .

FROM alpine:3.24
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata \
 && addgroup -g 10001 -S app \
 && adduser -u 10001 -S -G app -h /data app \
 && mkdir -p /data && chown -R 10001:10001 /data
 
WORKDIR /data
COPY --from=build /out/service /app/service

VOLUME ["/data"]

USER app
ENV PORT=5001
EXPOSE 5001
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:5001/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/service"]
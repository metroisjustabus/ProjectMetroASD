
# Image for the Notification service (spec 011, used by deploy/docker-compose.local.yml).
# Minimal multi-stage build; plan task 5 (one image per service) may refine it.
# Build context: services/notification

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Pure-Go build (the SQLite driver is modernc.org/sqlite), so no C toolchain is needed.
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/service .

FROM alpine:3.24
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates && adduser -D -u 10001 app && mkdir /data && chown app /data
USER app
WORKDIR /app
COPY --from=build /out/service ./service
ENV PORT=8082
EXPOSE 8082
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s   CMD wget -qO- http://localhost:8082/health || exit 1
CMD ["./service"]

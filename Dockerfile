# ---- Stage 1: build the React frontend ----
FROM node:20-alpine AS frontend
WORKDIR /frontend
# CI-05 (spec 010): install exactly the versions locked in package-lock.json.
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./ 
RUN npm run build

# ---- Stage 2: build the Go backend ----
FROM golang:1.26-alpine AS backend
WORKDIR /backend
COPY services/core/go.mod services/core/go.sum* ./
RUN go mod download
COPY services/core/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/metro .

# ---- Stage 3: minimal runtime ----
FROM alpine:3.24
# Spec 031, SEC-07: the server runs as the unprivileged user "app". The entrypoint (shared with
# services/core/Dockerfile) starts as root only to give it /data, because volumes created by older
# images belong to root.
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates su-exec \
 && addgroup -S app && adduser -S -G app app \
 && mkdir -p /data && chown app:app /data
WORKDIR /app
COPY --from=backend /out/metro ./core
COPY --from=frontend /frontend/dist ./static
COPY services/core/docker-entrypoint.sh ./docker-entrypoint.sh
RUN chmod 0755 docker-entrypoint.sh

ENV DB_PATH=/data/core.db
EXPOSE 5000

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -qO- http://localhost:5000/health || exit 1

ENTRYPOINT ["/app/docker-entrypoint.sh"]

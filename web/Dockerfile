# syntax=docker/dockerfile:1.6
#
# Web App image (spec 009).
# Node 20 builder -> nginx:alpine runtime per .ai/steering/tech-stack.md.
# Runs as non-root (USER nginx), listens on 8080, PID in /tmp.
# /api/... reverse proxy is out of scope (separate task).

FROM node:20-alpine AS builder
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

FROM nginx:alpine AS runtime

# Replace Alpine's default nginx.conf entirely (spec 009). We own pid, user, events.
# Remove the distro default server so there is no duplicate server on port 80.
RUN apk upgrade --no-cache && rm -f /etc/nginx/conf.d/default.conf \
 && chown -R nginx:nginx /var/cache/nginx /usr/share/nginx/html

COPY nginx.conf /etc/nginx/nginx.conf
COPY --from=builder /app/dist /usr/share/nginx/html

USER nginx
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null 2>&1 || exit 1
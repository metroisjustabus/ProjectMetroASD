# Design — Full stack on the DEI dev VM

## CI (`.github/workflows/ci-docker.yml`, job `build-and-verify`)
- Image names: `ghcr.io/<repo>` (Core + WebApp, unchanged), `ghcr.io/<repo>-ticketing`,
  `ghcr.io/<repo>-notification`, built from `services/<name>/Dockerfile`.
- Smoke test of the two new images: `docker run` with `JWT_SECRET` set to a throwaway CI value and no
  broker, then `curl --fail /health` (5001, 8082). They must start without RabbitMQ (NFR1).
- Push steps keep the existing condition (push to `develop`/`main`); `latest` only on `main`.

## Compose (`deploy/docker-compose.dev.yml`)
Same services, names and variables as `docker-compose.local.yml`, but `image:` instead of `build:`:
- `app` (alias `core`, port 5000), `ticketing`, `notification`, `rabbitmq` (no published ports),
  `https` (Caddy, port 8443, existing `Caddyfile`).
- `RABBITMQ_URL` built from `RABBITMQ_USER` (default `metro`) and `RABBITMQ_PASSWORD` (required).
- Core gets `TICKETING_URL=http://ticketing:5001` and `NOTIFICATION_URL=http://notification:8082`
  (the latter is used once PR #102 is merged; ignored before).
- Volumes: `core-data` (kept, existing data), `ticketing-data`, `notification-data`,
  `rabbitmq-data`, `caddy-data`.

## CD (`.github/workflows/cd.yml`)
- `runs-on: [self-hosted, dev]`.
- Adds `RABBITMQ_PASSWORD` from secrets; `--wait-timeout 120`.

## Manual setup (documented in `docs/deploy-dev-vm.md`)
SSH to the VM, install Docker and Tailscale, join the team tailnet, register the runner with
`--labels dev` as a service, set `PUBLIC_HOST` and `RABBITMQ_PASSWORD` in the `development`
environment, remove the label-less dependency on the teammate's runner.

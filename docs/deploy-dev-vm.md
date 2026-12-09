# Dev environment on the DEI VM (spec 023)

The development environment runs on the DEI VM `metroisjustabus-dev.dei.uc.pt` (Ubuntu 24.04).
Every push to `develop` that passes CI is deployed there by `.github/workflows/cd.yml` with
`deploy/docker-compose.dev.yml`: Core + WebApp, Ticketing, Notification, RabbitMQ and Caddy (HTTPS).

The team opens the app through Tailscale (tailnet of the team, no UC VPN needed):

**https://metroisjustabus-dev.tail19f1b3.ts.net:8443**

The certificate comes from Caddy's internal CA, so the browser shows a warning the first time
(accept it). Sign-in only works on this HTTPS address (spec 017).

## How a deploy works

1. CI (`ci-docker.yml`) builds and smoke-tests three images and, on push to `develop`/`main`,
   publishes them to GHCR with the commit SHA: `projectmetroasd` (Core + WebApp),
   `projectmetroasd-ticketing` and `projectmetroasd-notification` (DV-01).
2. The `deploy-dev` job calls `cd.yml`, which runs only on the self-hosted runner labelled `dev`
   (the VM, DV-03). It pulls the images of that SHA and runs
   `docker compose up -d --wait --wait-timeout 120`; the job fails if a container is not healthy
   in time (DV-04).
3. Each service keeps its own SQLite volume; RabbitMQ, Ticketing and Notification are not
   published on the VM, only 8443 (HTTPS) and 5000 (Core `/health`, public reads) are (DV-06).

## Configuration (GitHub → Settings → Environments → `development`)

| Name | Kind | Value |
|---|---|---|
| `PUBLIC_HOST` | variable | `metroisjustabus-dev.tail19f1b3.ts.net` |
| `JWT_SECRET` | secret | shared by Core, Ticketing and Notification |
| `AUTH_STAFF_EMAIL`, `AUTH_STAFF_PASSWORD` | secrets | staff account created at Core start (MI-05) |
| `RABBITMQ_PASSWORD` | secret | broker password, random |

## One-time setup of the VM (already done on 2026-12-09)

```bash
ssh admin@metroisjustabus-dev.dei.uc.pt        # needs the UC VPN or the DEI network
passwd                                           # change the initial password
sudo apt update && sudo apt install -y curl ca-certificates
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker admin                    # log out and in again
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up --hostname metroisjustabus-dev # log in to the team tailnet
```

Runner: GitHub → Settings → Actions → Runners → **New self-hosted runner** (Linux x64). Run the
commands shown there as `admin` in `~/actions-runner`, with `--labels dev` added to `./config.sh`,
then install it as a service so it survives reboots:

```bash
./config.sh --url https://github.com/metroisjustabus/ProjectMetroASD --token <token> \
  --name metroisjustabus-dev --labels dev --unattended
sudo ./svc.sh install admin && sudo ./svc.sh start
```

## Useful commands on the VM

```bash
cd ~/actions-runner/_work/ProjectMetroASD/ProjectMetroASD
docker compose -f deploy/docker-compose.dev.yml ps         # state and health of the 5 containers
docker compose -f deploy/docker-compose.dev.yml logs -f app
sudo systemctl status 'actions.runner.*' tailscaled        # runner and Tailscale services
```

Out of scope here: the production deploy (`main`), rollback, public DNS and real certificates.

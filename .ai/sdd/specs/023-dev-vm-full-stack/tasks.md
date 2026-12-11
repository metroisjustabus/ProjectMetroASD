# Tasks — Full stack on the DEI dev VM

Branch: `feature/M3-dev-vm-deploy` (from `develop`)

## Task Checklist

- [x] **T1 - CI images** (DV-01) — build, smoke-test and push Ticketing and Notification.
- [x] **T2 - Dev compose** (DV-02, DV-05, DV-06) — five services from images; `docker compose config` valid;
  run locally with locally built images tagged as the compose expects, all healthy.
- [x] **T3 - CD** (DV-03, DV-04, DV-07) — label `dev`, new secret, 120 s wait.
- [x] **T4 - Setup guide** — `docs/deploy-dev-vm.md` (VM, Tailscale, runner, environment values);
  `docs/architecture.md` deploy row.
- [ ] **T5 - Verification** — after merge to `develop`: deploy job green on the VM runner and the app
  reachable at `https://<tailscale-name>:8443` (sign-in, tickets, alerts). Evidence in this spec.
- [x] **T6 - AI log** — next LOG entry and `convo_log_files/`.

## Evidence (2026-12-09)

- VM (member, guided by the agent): Ubuntu 24.04, Docker 29 + compose plugin (`hello-world` ok),
  Tailscale in the team tailnet as `metroisjustabus-dev.tail19f1b3.ts.net` (100.87.48.2), service
  `tailscaled` enabled. Secret `RABBITMQ_PASSWORD` created in the `development` environment
  (random, set with `gh secret set`, value not stored anywhere else).
- T1: the CI step script, run locally with the same variables: both images build and answer
  `/health` 200 without a broker (`"broker":"disabled"` on Notification).
- T2: `docker compose config` valid; with locally built images tagged `localtest`,
  `up -d --wait --wait-timeout 120` → 5 containers, 4 healthy + Caddy; only 8443 and 5000
  published; Notification "connected to broker"; over HTTPS: public lines 200, ticket types through
  the Core proxy, staff sign-in (CSRF) and a protected Core → Ticketing read. Port 5000 had to be
  remapped for the local test only (macOS AirPlay uses it).
- T3: `actionlint`: only the expected "unknown label dev" (custom label, already used by
  `test-runner.yml`) and a pre-existing shellcheck note (unused loop variable).
- T5: pending — needs the merge, `PUBLIC_HOST` switched and the runner registered.

- [ ] **T7 - Public access (amendment DV-08)** — Caddy `:8080` entry, `PUBLIC_ORIGIN`, Funnel on
  the VM; sign-in tested through a local TLS proxy that imitates Funnel.
  - Local check (2026-12-09): `caddy validate` ok; `docker compose config` gives
    `https://<host>:8443` without `PUBLIC_ORIGIN` and the Funnel origin with it; with a TLS proxy on
    `localhost:9443` → Caddy `:8080` and the Core origin set to `https://localhost:9443`: staff
    sign-in (CSRF, Secure cookie) and `/api/ticketing/ticket-types` (4) work; `:8443` still 200.

## Completion Criteria

CI green on the PR; T5 done after merge; PR to `develop` with the AI log.

## Approval

Approved by João Canais on 2026-12-09.
Amendment DV-08 requested by João Canais on 2026-12-09 ("este link so da no meu pc!!! corrige … funnel do tailscale").

## Closure review (2026-12-10, issue #94)

- PRs [#109](https://github.com/metroisjustabus/ProjectMetroASD/pull/109) (2026-12-09, `3c60366`) and [#110](https://github.com/metroisjustabus/ProjectMetroASD/pull/110) (DV-08, 2026-12-09, `7eb231b`) are merged into `develop`, with CI green on both merge commits. Since then the `deploy-dev` job has passed on every push to `develop` (for example run [48634048978](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48634048978), 2026-12-10). AI logs LOG-072 and LOG-073.
- **Remaining tasks:** T5 and T7 need the manual check on the VM to be recorded here: the app reachable over HTTPS (sign-in, tickets, alerts) and the public Funnel origin.
- Status stays `implementation:in-progress` until that evidence is recorded. Owner: João Canais.

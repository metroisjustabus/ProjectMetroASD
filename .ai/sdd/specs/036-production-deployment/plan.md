# Plan - Production deployment

1. Blue/green on one host: two copies ("colours") of Core + WebApp, Ticketing and Notification. Caddy
   sends every visitor to one of them.
2. RabbitMQ, Caddy and the SQLite volumes exist once and are not replaced by a release.
3. A release starts the idle colour with the new SHA, tests it, switches Caddy, then stops the previous
   colour and keeps it as the rollback target.
4. GitHub environment `production` with its own secrets and a required reviewer.

## Decisions

Answered by João Canais on 2026-12-11, who approved implementing this spec. The issue is assigned to
layonxd, who should confirm in the PR.

| ID | Question | Decision |
|---|---|---|
| D1 | Rolling, blue/green or canary? | Blue/green |
| D2 | Where does production run? | Another server, not the dev VM. It belongs to another person, who prepares it with `docs/deploy-prod.md` |
| D3 | Public address? | Tailscale Funnel on that server, as in dev, or its own HTTPS if it has a domain. Set in `PUBLIC_ORIGIN` |
| D4 | What starts a release? | Push to `main`, then approval in the `production` environment. A member merges to `main`, never the agent |
| D5 | Staff account in production? | The Core creates it from the `production` secrets (MI-05) |

Out of scope: several hosts, automatic scaling, an external database, a paid domain.

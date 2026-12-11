# Tasks - Production deployment

- [x] T1 - `deploy/docker-compose.prod.yml` (shared pieces) and `deploy/docker-compose.prod-app.yml` (one colour)
- [x] T2 - `deploy/release-prod.sh`: release, backup, smoke test, switch, rollback
- [x] T3 - Core: create the staff account from secrets when `APP_ENV=production` (D5), with a test
- [x] T4 - `cd-prod.yml` and the `deploy-prod` job for `main`, replacing the commented one
- [x] T5 - Local rehearsal (evidence below)
- [x] T6 - Server `debian` with runner `runner-ASD` (label `prod`), `production` environment with its secrets and João Canais as reviewer
- [x] T7a - Rehearsal on the production server (evidence below)
- [ ] T7b - First release from `main`, and the public address pointed at it
- [x] T8 - Documentation

## Approval

João Canais approved the strategy and its implementation on 2026-12-11 (D1-D5 in `plan.md`).

## Evidence of T5 (2026-12-11, macOS, Docker Desktop, local images tagged with fake SHAs)

| Case | Result |
|---|---|
| First release | Live in 13 s; staff can sign in |
| `latest` as version | Refused |
| Six switches in a row under load, from inside the Docker network | 18,786 reads and 748 purchases, no failure; 748 tickets |
| Image without the WebApp | Refused by the smoke test; the live version kept serving |
| Caddy settings without the security headers | Refused before the switch |
| Failure after the switch | Back to the previous version; 4,371 reads and 209 purchases, no failure |
| Rollback without any secret set | Works |
| Rollback after a failed release | Refused with a clear message; releasing an older SHA works |
| Restart of Caddy | Comes back to the live version |

In two earlier runs with the load on the Mac's own port, connections were dropped for about 10 s at a
switch. Traffic inside the Docker network had no failure in six switches, so this is attributed to
Docker Desktop's port forwarding under load.

## Evidence of T7a (2026-12-11, server `debian`, Debian 13, Docker 29.10.1)

Images built on the server from `develop` at `f9464b9`, secrets of the `production` environment, load
through the server's own port 8080. The public address was not changed.

| Case | Result |
|---|---|
| First release | Live in 1 min 14 s (first start of RabbitMQ included); security headers and `X-Release` present |
| Switch, rollback and switch again, under load | 14,187 reads and 783 purchases, no failure; 783 tickets |
| Staff sign-in with the production secrets | `200`, role `STAFF` |

Everything the rehearsal created was then removed (containers, volumes, images, build cache), so the
first release from `main` starts with an empty database.


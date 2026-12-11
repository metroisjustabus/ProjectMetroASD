# Design - Production deployment

## Pieces

| Piece | Compose project | Replaced by a release? |
|---|---|---|
| Caddy, RabbitMQ | `metro-prod` | No |
| Core + WebApp, Ticketing, Notification | `metro-prod-blue` and `metro-prod-green` | Yes, the idle one |
| `core-data`, `ticketing-data`, `notification-data`, `backups` | external volumes `metro-prod-*` | No, shared by both colours |
| Live colour, its Caddy settings, release history | volume `metro-prod-state` | Written by the release |

Each colour has its own network aliases (`core-blue`, `core-green`). A service only calls its own colour.

## Release (`deploy/release-prod.sh <sha>`)

1. Pull the three images of `<sha>`; stop if CI did not publish them. Their digests go to the log.
2. Read the live colour from the state; the other one is the target.
3. Back up the three databases with SQLite's online backup; keep the last five.
4. Start the target colour and wait for its health checks (120 s).
5. Smoke test the target directly: `/health` of the three services, `/`, `/api/lines`.
6. Try the new Caddy settings in a throwaway Caddy.
7. Point the real Caddy at the target with `caddy reload`, which keeps open connections.
8. Check the public entry: status, `X-Release` and security headers. On failure, point Caddy back.
9. Wait 15 s for open requests, then stop the previous colour. Only one version consumes events.

`--rollback` starts the previous colour, tests it and repeats steps 7 to 9. A failed release takes the
slot of the rollback target; an older SHA can then be released again.

## Two versions on one database

Both colours run on the same host and open the same files, which SQLite supports in WAL mode with the
`busy_timeout` of 5 s the services already use.

| Risk during the overlap | Why it is safe |
|---|---|
| Same purchase or validation sent to both | `UNIQUE` on the idempotency key, in the same transaction |
| Both consume from RabbitMQ | Each message goes to one consumer; repeats are dropped by `event_id` and `deduplication_key` |
| Both run the notification resender | `ClaimDue` leases each notification |
| Both run the ticket expiry job | The update only changes `ACTIVE` rows |
| Sign-in | Sessions are in the database and both colours share `JWT_SECRET` |
| New schema, old code | PD-07 |

Login limits live in memory, so they restart from zero at each switch.

## Rollback limits

Rolling back changes the code, not the data. Purchases made after the release are kept. Restoring a
backup loses them, so it is a manual last resort for a damaged database.

## Pipeline

`push main` → CI (tests, images by SHA) → `deploy-prod` waits for approval → `release-prod.sh $SHA` on
a runner labelled `prod`. One release at a time (`concurrency`).

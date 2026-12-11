# Authentication development setup

The WebApp sends authentication and ticket requests to the Core on the same origin. The Core owns the SQLite account and session tables. Ticketing receives a short-lived JWT issued by the Core.

## Server configuration

| Variable | Use |
|---|---|
| `AUTH_WEB_ORIGIN` | Exact public HTTPS origin of the WebApp, such as `https://localhost:5173`. Use the scheme, host and port. |
| `JWT_SECRET` | Deployment secret shared by the Core, Ticketing and Notification. Supply at least 32 bytes through server-side configuration; a shorter one is refused by the three services. |
| `TICKETING_URL` | Base origin of the Ticketing service as reachable from the Core. |
| `AUTH_TRUSTED_PROXIES` | Comma-separated proxy IPs or CIDRs whose `X-Forwarded-For` the Core believes. Supply only addresses belonging to your deployment proxies. Needed behind a proxy: without it every visitor shares the same sign-in limits. The compose files set the Docker networks. |
| `APP_ENV` | `development`, `test` or `production` create the staff account in `AUTH_STAFF_*` at startup. Any other value creates none. |
| `AUTH_STAFF_EMAIL`, `AUTH_STAFF_PASSWORD` | Provide both values to provision a staff account in the development or test profile. The password follows the signup password limits. |
| `DB_PATH` | Core SQLite file. The Core applies the account and session migration at startup. |

Set the server variables in the process environment. In a deployment, terminate HTTPS at the WebApp origin and route `/api` to the Core. Route Core-to-Ticketing traffic on the service network. The Core’s public network routes and `/health` remain available when auth or Ticketing is unconfigured.

## Run with Docker (spec 017)

The Docker stacks put a Caddy proxy (`deploy/Caddyfile`) in front of the Core. Caddy's internal
CA issues the certificate for `PUBLIC_HOST`, so no certificate or key is kept in the repository.
The browser shows a warning for that CA the first time; accept it for local and dev use.

1. `cp deploy/.env.example deploy/.env`, then set `JWT_SECRET` to `openssl rand -hex 32` and,
   for a Staff test account, `AUTH_STAFF_EMAIL` and `AUTH_STAFF_PASSWORD` (15–72 characters).
2. `docker compose --env-file deploy/.env -f deploy/docker-compose.local.yml up --build`
3. Open `https://localhost:8443`. Sign-in, tickets and the wallet work there. Plain
   `http://localhost:5000` still serves the public pages and `/health`, but login is refused.

Dev VM (`deploy/docker-compose.dev.yml`, run by `cd.yml`): set the `development` environment
variable `PUBLIC_HOST` to the VM's Tailscale name and the secrets `JWT_SECRET`, `AUTH_STAFF_EMAIL`,
`AUTH_STAFF_PASSWORD` and `RABBITMQ_PASSWORD` in GitHub. The app is then served on
`https://<PUBLIC_HOST>:8443` (see `docs/deploy-dev-vm.md`, spec 023).

### Demo data (spec 018)

The Core seed already creates the stop timetable of every trip from `docs/seed/01`. To add the
day-D scenarios of `docs/seed/02` (L1 08:30 delayed 10 min through the staff delay route of spec
019, L2 09:00 cancelled, L2 17:00 diverted) and `docs/seed/04` and a passenger with one ticket of each type,
run against the started stack (staff credentials and `JWT_SECRET` come from the env file):

```sh
python3 deploy/seed-demo.py --env-file deploy/.env                  # today
python3 deploy/seed-demo.py --env-file deploy/.env --date 2026-12-09
```

Set `DEMO_PASSENGER_EMAIL` / `DEMO_PASSENGER_PASSWORD` to choose the passenger; otherwise a password
is generated and printed. Running it again changes nothing that is already there.

## Run locally

1. Start the Core using its usual command from `services/core`. Start Ticketing with the same `JWT_SECRET` and the address of the Core in `CORE_URL`.
2. Provide a locally trusted HTTPS certificate and key for the Vite origin. Set `AUTH_DEV_TLS_CERT` and `AUTH_DEV_TLS_KEY` to their paths and run `npm run dev` from `web`. Keep the key and database files outside the repository.
3. Open the HTTPS address in the browser. The development server proxies `/api` and `/health` to the Core at port 5000.
4. Open **Sign in** and choose **Create a passenger account**. Sign in, buy a ticket under **Tickets**, and confirm it is listed in **Wallet**. A test staff account can sign in with the configured seed credentials and open **Staff inspection** to search validation history.

The WebApp reads a CSRF token from `/api/auth/csrf` and keeps it in memory. Browser writes send it in `X-CSRF-Token`. Purchase requests continue to carry the `Idempotency-Key` for the purchase attempt.

The Core retries transient Ticketing failures once within a four-second deadline, reusing the original purchase key. A repeat failure returns HTTP 503. The public network API remains available.

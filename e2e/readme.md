# E2E tests (Playwright)

Spec 037 · Issue #89 · NFR8. End-to-end tests against the local Docker Compose stack (Core, WebApp,
Ticketing, Notification, RabbitMQ), with real services and data.

| Spec | What it covers |
|---|---|
| `passenger.spec.ts` | Consults the network, signs in as a passenger, buys a ticket, sees it in the wallet (FR1, FR10, FR11) |
| `staff.spec.ts` | Staff signs in, picks a trip, validates the passenger's ticket by ID, sees "Valid" and the trip occupancy go up by one (FR13, FR15, FR16) |

Each run creates a new passenger (`e2e-<id>@example.test`) in `global-setup.ts`, so runs do not share
tickets. Staff uses the account from `AUTH_STAFF_*`. No credentials are stored in the repository.

## 1. Start the stack

From the repository root, create `deploy/.env` from `deploy/.env.example` and set `JWT_SECRET`
(at least 32 characters, e.g. `openssl rand -hex 32`), `AUTH_STAFF_EMAIL` and `AUTH_STAFF_PASSWORD`
(15 to 72 characters). Then:

```bash
docker compose --env-file deploy/.env -f deploy/docker-compose.local.yml up --build -d --wait
```

## 2a. Run in a container (recommended)

No local Node or browsers needed. The container shares the network of the `https` service, so
`https://localhost:8443` is the stack's HTTPS entry point.

```bash
docker compose --env-file deploy/.env -f deploy/docker-compose.local.yml \
  -f deploy/docker-compose.e2e.yml run --rm e2e
```

## 2b. Run on your machine

Needs Node.js 20+. The Staff values must match `AUTH_STAFF_*` in `deploy/.env`.

macOS / Linux:

```bash
cd e2e
npm ci
npx playwright install chromium
export E2E_STAFF_EMAIL='<AUTH_STAFF_EMAIL>' E2E_STAFF_PASSWORD='<AUTH_STAFF_PASSWORD>'
npx playwright test
npx playwright show-report
```

Windows (PowerShell):

```powershell
cd e2e
npm ci
npx playwright install chromium
$env:E2E_STAFF_EMAIL="<AUTH_STAFF_EMAIL>"
$env:E2E_STAFF_PASSWORD="<AUTH_STAFF_PASSWORD>"
npx playwright test
```

`E2E_BASE_URL` changes the target (default `https://localhost:8443`). It must be the HTTPS origin the
Core accepts (`AUTH_WEB_ORIGIN`, spec 017).

## Known limitations

- **Test order:** the staff test validates the ticket bought by the passenger test, so run the whole
  suite, not only `staff.spec.ts`.
- **Login rate limit (HTTP 429):** the Core limits login attempts per client IP. Many runs in a row
  can return `429`. Wait a few minutes, or restart the Core.
- **Data left behind:** each run leaves one test passenger and its validated ticket on the stack.
- **Not in CI:** the suite needs the full stack and runs locally.

## Results

| Run | Result | Notes |
|---|---|---|
| Initial run after merge | 1 passed, 1 failed | Staff login: credentials in the tests did not match `AUTH_STAFF_*` |
| Second run | 1 passed, 1 failed | Strict mode violation: "Validate tickets" link appears in both nav and footer |
| Third run | 1 passed, 1 failed | `429` from the login rate limiter, so the wallet call returned 401 |
| Fourth run | 2 passed | Passenger and staff scenarios pass |
| Container runs, 2026-12-11 (twice in a row) | 2 passed | New passenger per run; occupancy checked as before + 1 |

## Evidence

- HTML report: `e2e/playwright-report/` (`npx playwright show-report`); not committed
- Screenshots of failures: `e2e/test-results/`; not committed
- Traces: on first retry (`trace: 'on-first-retry'`)

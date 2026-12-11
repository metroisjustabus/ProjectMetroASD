# E2E tests (Playwright)

End-to-end tests against the local Docker Compose stack (Core, WebApp, Ticketing, Notification, RabbitMQ), using real services and test data.

## Prerequisites

- Node.js 20+
- Docker Desktop (Compose v2)
- Playwright browsers: `npx playwright install chromium`

## 1. Start the stack

From the repository root:

**PowerShell:**

```powershell
copy deploy\.env.example deploy\.env
```

**Bash (macOS/Linux):**

```bash
cp deploy/.env.example deploy/.env
```

Edit `deploy/.env` and set:

- `JWT_SECRET` to a random string of at least 32 characters (`openssl rand -hex 32`)
- `AUTH_STAFF_EMAIL` and `AUTH_STAFF_PASSWORD` (password between 15 and 72 characters)

`deploy/.env` is not committed. Then start the stack:

**PowerShell:**

```powershell
docker compose -f deploy/docker-compose.local.yml up --build -d
curl.exe http://localhost:5000/health
```

**Bash (macOS/Linux):**

```bash
docker compose -f deploy/docker-compose.local.yml up --build -d
curl http://localhost:5000/health
```

Wait for the health check to return 200.

## 2. Set the test credentials

The Staff values must match `AUTH_STAFF_*` in `deploy/.env`. The passenger account is created by `global-setup.ts` on each run, so any valid values work. None of these are committed.

```bash
cd e2e
npm install
```

**PowerShell:**

```powershell
$env:E2E_STAFF_EMAIL="<same as AUTH_STAFF_EMAIL>"
$env:E2E_STAFF_PASSWORD="<same as AUTH_STAFF_PASSWORD>"
$env:E2E_PASSENGER_EMAIL="passenger@e2e.test"
$env:E2E_PASSENGER_PASSWORD="E2e-Passenger-Pass-1"
```

**Bash (macOS/Linux):**

```bash
export E2E_STAFF_EMAIL="<same as AUTH_STAFF_EMAIL>"
export E2E_STAFF_PASSWORD="<same as AUTH_STAFF_PASSWORD>"
export E2E_PASSENGER_EMAIL="passenger@e2e.test"
export E2E_PASSENGER_PASSWORD="E2e-Passenger-Pass-1"
```

## 3. Run

```bash
npx playwright test
npx playwright show-report
```

## Scenarios

| Spec | What it covers |
|---|---|
| `passenger.spec.ts` | Consults the network, signs in as a passenger, buys a ticket, sees it in the wallet |
| `staff.spec.ts` | Staff signs in, picks a trip, validates the ticket by ID, sees the "Valid" result and trip occupancy above 0 |

## Known limitations

- **Login rate limit (HTTP 429):** Core limits login attempts per client IP. Running the suite several times in a row can return `429` / "Too many attempts". Wait a few minutes, or restart Core.
- **Test order:** the staff test uses the ticket bought by the passenger test, so run the whole suite, not only `staff.spec.ts`.
- **Shared passenger:** the passenger account is reused between runs, so tickets accumulate. The staff test currently selects the most recent ticket from the wallet; the test does not explicitly filter by `ACTIVE` status or remaining journeys.
- **Ticket validation through the WebApp** depends on issue #88. The staff scenario uses the WebApp form (Line, Trip, Ticket ID).
- **CI integration:** the E2E suite is currently not executed in the CI pipeline. Tests must be run locally against the Docker Compose stack. This is a known, non-blocking limitation.

## Results

| Run | Result | Notes |
|---|---|---|
| Initial run after merge | 1 passed, 1 failed | Staff login: credentials in the tests did not match `AUTH_STAFF_*` |
| Second run | 1 passed, 1 failed | Strict mode violation: "Validate tickets" link appears in both nav and footer |
| Third run | 1 passed, 1 failed | `429` from the login rate limiter, so the wallet call returned 401 |
| Final run | 2 passed | Passenger and staff scenarios pass |

## Evidence

- HTML report: `e2e/playwright-report/` (`npx playwright show-report`)
- Screenshots of failures: `e2e/test-results/`
- Traces: enabled on first retry (`trace: 'on-first-retry'`)

## Pull Request

Closes #35
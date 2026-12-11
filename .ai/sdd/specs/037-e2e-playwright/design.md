# Design - End-to-End Testing with Playwright

## Traceability
Task 35 · M3 (Testing & Validation) · NFR8 · Issue #35 ·
Branch `feature/M3-e2e-playwright` · Owner Rodrigo Rodrigues.

## Design Summary
A Playwright test suite that runs inside a dedicated Docker container (`mcr.microsoft.com/playwright:v1.49.0-jammy`). It connects to the `metroisjustabus_default` network to interact with the Web App (`http://web:8080`) and the backend services. 

## Components And Interfaces

### 1. Project Structure
- **Location:** Create a new top-level directory `e2e/`. This keeps UI tests separate from the `web/` unit tests and avoids polluting the frontend `package.json`.
- **Files:** 
  - `e2e/package.json` (contains Playwright).
  - `e2e/playwright.config.ts` (configures base URL and test directory).
  - `e2e/tests/passenger.spec.ts`
  - `e2e/tests/staff.spec.ts`

### 2. Docker Execution (D-01)
- Create `docker-compose.e2e.yml` in the `deploy/` folder.
- It extends the local stack but adds an `e2e` service:
  - Image: `mcr.microsoft.com/playwright:v1.49.0-jammy`
  - Command: `npx playwright test`
  - Network: `default` (so it can reach `web:8080`, `core:5000`, etc.)
  - Environment: `BASE_URL=http://web:8080`

### 3. Test Data Isolation (D-03)
- The `docker-compose.e2e.yml` will map the databases to temporary volumes (e.g., `e2e-core-data`, `e2e-ticketing-data`).
- A `global-setup.ts` script will run before the tests to trigger the seeding endpoints (if they exist) or make API calls to create the necessary passenger and staff accounts.

### 4. Scenarios

#### Scenario 1: Passenger Journey (E2E-02)
- **Consult:** Go to `/`, search for a line, click it, and assert the schedule is visible.
- **Login:** Click "Login", enter passenger credentials, and assert the dashboard loads.
- **Buy:** Go to the ticketing page, select a ticket type, purchase it, and assert the success message.
- **Wallet:** Navigate to the wallet and assert the ticket is listed.

#### Scenario 2: Staff Journey (E2E-03)
- **Login:** Go to `/`, click "Login", enter Staff credentials.
- **Validate:** Go to the Staff Inspection page. Because UI validation depends on #88, use Playwright's `request` context to send a `POST /api/validations` directly to the Core API (using the session cookie from the browser login).
- **Occupancy:** Navigate to the occupancy dashboard (or make an API call) and assert the occupancy for that trip increased.

## Failure Handling
- Tests are configured to run serially (`workers: 1`) to avoid race conditions on the shared SQLite databases.
- On failure, Playwright saves screenshots and videos in the `e2e/test-results/` directory.

## Files Expected To Change
- `e2e/package.json` (new)
- `e2e/playwright.config.ts` (new)
- `e2e/tests/*.spec.ts` (new)
- `e2e/global-setup.ts` (new)
- `deploy/docker-compose.e2e.yml` (new)
- `docs/testing.md` (update to add E2E instructions)
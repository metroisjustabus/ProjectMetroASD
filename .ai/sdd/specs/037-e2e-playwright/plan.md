# Plan - End-to-End Testing with Playwright

## Objective
Create a robust, reproducible Playwright test suite that validates the complete passenger and staff journeys against a real Docker Compose environment.

## Proposed Decisions
| ID | Question | Recommendation |
|---|---|---|
| D-01 | Where does Playwright run? | Inside a dedicated Playwright Docker container (`mcr.microsoft.com/playwright`) connected to the `metroisjustabus_default` network. This ensures reproducibility across Windows, Mac, and Linux. |
| D-02 | How to handle the #88 limitation? | The Staff validation scenario will use Playwright's `request.post()` to call the Ticketing API directly, simulating what the UI will do once #88 is implemented. This must be documented as a known limitation. |
| D-03 | Test data isolation | Use a dedicated `docker-compose.test.yml` for E2E that uses ephemeral databases (or a teardown script that wipes the DBs). |
| D-04 | Web App URL | Run tests against `http://localhost:8080` (Vite/Nginx) from the Playwright container. |

## Work Sequence
1. Add `playwright` to the project (package.json or a separate `e2e/` folder).
2. Create a `docker-compose.e2e.yml` that starts the stack and the Playwright runner.
3. Implement Scenario 1 (Passenger: consult, buy, wallet).
4. Implement Scenario 2 (Staff: validate, check occupancy).
5. Add the E2E runner to the CI (or document manual execution).
6. Write the documentation.
# End-to-End Testing with Playwright

## Source
- Task plan ID: Task 35 — M3 (Testing & Validation)
- Issue: #89
- Requirements: NFR8 (Automated tests), FR1, FR10, FR13, FR15
- Owner: Rodrigo Rodrigues
- Priority: Alta

## Problem
The system has unit and contract tests, but no automated verification of the full user journey through the Web App. We need a reproducible E2E suite that validates the integration of the Web App, Core, Ticketing, and Notification against a real Docker Compose stack. This will catch UI regressions and cross-service integration failures that unit tests miss.

## Intended Outcome
- A Playwright suite that runs against a real Docker Compose stack.
- Scenario 1: Passenger consults lines/schedules, logs in, buys a ticket, and sees it in the wallet.
- Scenario 2: Staff validates a ticket, and the occupancy for that trip increases.
- Isolated test data, reset between runs.
- Documentation on how to run the suite locally and in CI.# End-to-End Testing with Playwright

## Source
- Task plan ID: Task 35 — M3 (Testing & Validation)
- Issue: #89
- Requirements: NFR8 (Automated tests), FR1, FR10, FR13, FR15
- Owner: Rodrigo Rodrigues
- Priority: Alta

## Problem
The system has unit and contract tests, but no automated verification of the full user journey through the Web App. We need a reproducible E2E suite that validates the integration of the Web App, Core, Ticketing, and Notification against a real Docker Compose stack. This will catch UI regressions and cross-service integration failures that unit tests miss.

## Intended Outcome
- A Playwright suite that runs against a real Docker Compose stack.
- Scenario 1: Passenger consults lines/schedules, logs in, buys a ticket, and sees it in the wallet.
- Scenario 2: Staff validates a ticket, and the occupancy for that trip increases.
- Isolated test data, reset between runs.
- Documentation on how to run the suite locally and in CI.

### Known Limitations

- **CI Integration:** The E2E test suite is not currently integrated into the CI pipeline. Tests must be executed locally against the Docker Compose stack. This is a known, non-blocking limitation and does not prevent the E2E tests from being executed manually.
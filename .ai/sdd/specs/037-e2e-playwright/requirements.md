# Requirements - End-to-End Testing with Playwright

## Traceability
| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| E2E-01 Stack execution | NFR8 | D-01, D-03 |
| E2E-02 Passenger Journey | FR1, FR10, FR11 | D-04 |
| E2E-03 Staff Journey | FR13, FR15 | D-02, D-04 |
| E2E-04 Isolation | NFR8 | D-03 |
| E2E-05 Documentation | PROCESS | D-01 |

## Functional Requirements
### E2E-01 — Test Stack
- The test stack must include Core, WebApp, Ticketing, Notification, and RabbitMQ.
- No secrets in the repository (use env vars or default seed data).

### E2E-02 — Passenger Journey
- Navigate to the WebApp, consult a line and its schedule.
- Log in as a passenger.
- Purchase a ticket.
- Confirm the ticket appears in the wallet.

### E2E-03 — Staff Journey
- Log in as Staff.
- Validate a ticket (using API if #88 is pending).
- Confirm the validation succeeds and the trip occupancy increases.

### E2E-04 — Isolation & Cleanup
- Tests must not interfere with each other.
- The stack must be left in a consistent state after the tests.

### E2E-05 — Documentation
- Document how to run the suite locally (commands, prerequisites) and report results (including failures).
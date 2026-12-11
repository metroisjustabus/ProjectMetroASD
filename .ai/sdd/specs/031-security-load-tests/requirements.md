# Requirements - Security Scan and k6 Load Test

## SL-01 - Static security analysis

- gosec runs on `services/core`, `services/ticketing` and `services/notification`; npm audit runs on
  `web/`. Both run in Docker, so nothing is installed on the machine.
- The report lists the tool versions, every finding (rule, file, severity), its impact and the
  decision (fix, accept, false positive).
- **Acceptance:** the commands in the report reproduce the same findings on the same commit.

## SL-02 - Concurrent purchase (NFR3, AM-04)

- 20 concurrent `POST /api/ticketing/tickets` through the Core, same passenger session, same
  `Idempotency-Key`, same payload.
- **Acceptance:** every response is `201` or `200` with the same ticket `id`; no `5xx`; the passenger's
  wallet and the Ticketing database contain exactly one ticket for that key.

## SL-03 - Concurrent validation (NFR3, AM-05, AM-12)

- 20 concurrent `POST /api/ticketing/validations` through the Core, same staff session, same
  `Idempotency-Key`, same ticket and trip.
- **Acceptance:** every response returns the same validation `id` with status `ACCEPTED`; the ticket
  loses exactly one journey; the trip's occupancy count rises by exactly one; the database has one
  validation row for that key.

## SL-04 - Safe and reproducible

- No credentials in the repository: the staff account comes from the env file (`deploy/.env`, not
  committed); the passenger is created by the script with a random email and password.
- Runs against `deploy/docker-compose.local.yml` only, at demo scale (MI-08).
- **Acceptance:** a teammate can rerun it from the report's steps.

## SL-05 - Report

- Results (status codes, errors, response times p50/p95/max) and limits are recorded in the test
  report (D2), with an AI log entry.

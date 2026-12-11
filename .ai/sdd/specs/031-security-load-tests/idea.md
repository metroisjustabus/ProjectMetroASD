# Security Scan and k6 Load Test

## Source

- Issue: #92
- Milestone: M3 (final delivery)
- Requirements: NFR3, NFR8, MI-08, AM-04, AM-05
- Owner: Sofia Saraiva
- Priority: High (final delivery 2026-12-11)

## Problem

There is no recorded evidence of static security analysis, and the idempotency of ticket purchase and
validation (NFR3) is only tested inside the Ticketing service. Nothing shows the whole stack
(Caddy → Core → Ticketing) keeping one effect when many identical requests arrive at the same time.

## Intended Outcome

- gosec on the three Go modules and npm audit on the WebApp, with tool versions, findings, impact
  and a decision per finding.
- Two short k6 tests against the local compose stack: concurrent purchases and concurrent
  validations with the same `Idempotency-Key` and payload, showing exactly one ticket, one accepted
  validation, one journey used and one occupancy increment.
- Reproduction steps without credentials, at demo scale (MI-08), and the results and limits in the
  test report.

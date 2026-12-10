# Integrated failure, recovery and replay verification

## Objective

Verify on the local stack that passengers can consult the network and timetables
during a service outage, that affected features recover when the service returns,
and that retries do not duplicate tickets, validations or notifications.

## Traceability

- Issue: https://github.com/metroisjustabus/ProjectMetroASD/issues/91
- Requirements: NFR1, NFR2, NFR3.
- Related issues: #23, #29, #28, #32 and #33.
- Existing guidance: docs/failure-simulation.md.
- Handoff: evidence for final validation in issue #34.

## Deliverable

A reproducible procedure with observed results and evidence. Automation and
documented manual checks are both acceptable. Use the local stack. Record any
product defect discovered during verification for follow-up.

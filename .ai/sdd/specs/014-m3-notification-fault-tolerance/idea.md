# M3 Notification Fault Tolerance

## Source

- GitHub issue: #32 ([Task 28][NFR1][NFR2] Implementar tolerância a falhas nas notificações)
- Plano_Tarefas task ID: 29
- Milestone: M3 - Notifications
- Requirements: NFR1, NFR2; related AM-15, MI-06; AGENTS.md sections 3.2, 3.4, 4.4
- Owner: Sofia
- Priority: High

## Problem

What the Notification service does today (specs 011 and 013) when something fails:

- **Any handler error goes straight to the DLQ.** A temporary problem (e.g. the SQLite file is
  briefly locked) is treated like a broken message: no retry, the event is parked for good.
- **A failed delivery is never retried.** Notifications whose delivery fails stay `PENDING`
  forever; nothing sends them again.
- **Permanent failures are hard to see.** The DLQ is only visible in the RabbitMQ management UI;
  `/health` says nothing about stuck notifications or parked events.
- **Nothing proves the isolation.** No test or documented simulation shows that the rest of the
  system keeps working when Notification or the broker is down.

## Intended Outcome (issue #32 acceptance criteria)

1. The unavailability of a dependency does not bring down unrelated services.
2. There is an explicit retry/fallback strategy.
3. Permanent failures are observable so they can be recovered.
4. There are tests or simulations of failures.

## Candidate Scope

- Separate permanent errors (invalid message) from temporary ones; retry temporary ones a bounded
  number of times with backoff before the DLQ.
- A delivery step that can fail (email simulated), with resending of `PENDING` notifications and
  in-app as the fallback channel.
- Observability: `/health` counters, error logs with ids, a documented way to inspect and replay
  the DLQ.
- Automated failure tests and a manual simulation script/runbook with docker compose.

## Non-goals

- Outbox in Core/Ticketing publishers (decided 2026-12-06 in spec 011: known limitation).
- Ticketing → Core REST timeouts/retries (Ticketing owners, specs 003–005).
- Real email sending (MI-06: simulated).
- FR9 (IN-01 still open).

## Dependencies

- Stacked on `feature/M3-notification-matching` (spec 013, commit cb428c9).

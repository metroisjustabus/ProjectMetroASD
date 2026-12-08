# M3 Notification Matching and Deduplication

## Source

- GitHub issue: #28 ([Task 27][FR9][FR20] Implementar match e deduplicação de notificações)
- Plano_Tarefas task ID: 28
- Milestone: M3 - Notifications
- Requirements: FR9, FR20; related FR19, AM-12, AM-15, MI-04, MI-06, IN-01; AGENTS.md sections 4.4, 4.5
- Owner: Sofia
- Priority: High

## Problem

The consumer (spec 011) receives disruption events but only logs them. Nothing decides who is
affected, nothing is stored, and repeats are not detected. Subscriptions and preferences exist
(spec 012) but are not used yet.

## Intended Outcome (issue #28 acceptance criteria)

1. Affected passengers are selected according to their subscriptions.
2. Individual preferences are respected.
3. The same event never produces duplicate notifications for the same passenger.
4. Matching and deduplication have tests.

## Candidate Scope

- A handler for the four disruption events that finds matching subscriptions (FR20), filters by
  preferences (FR19) and stores one notification per passenger (AM-12).
- Event-level deduplication by `event_id` (AGENTS.md 4.4) and notification-level deduplication
  by `deduplication_key` = user + disruption + type (AGENTS.md 4.5).
- Simulated delivery: in-app (stored) and email (log line), status recorded (MI-06).
- Optionally, `GET /api/notifications` so a passenger can read them.

## Non-goals

- FR9 (ticket holders): blocked by IN-01; see plan.
- Retries, delivery fallback, failure simulations (#32).
- Publishing the events from Core (Rafa, tasks 21/22).

## Dependencies

- Stacked on `feature/M3-notification-subscriptions` (spec 012).

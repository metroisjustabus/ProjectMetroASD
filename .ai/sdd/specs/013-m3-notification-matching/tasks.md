# Tasks - M3 Notification Matching and Deduplication

## Implementation Order

Branch `feature/M3-notification-matching`, stacked on `feature/M3-notification-subscriptions`.

## Task Checklist

- [x] **T1 - Migration 0002** (MAT-03, MAT-04).
- [x] **T2 - Domain:** notification types, key, texts, payload decoding, matching helpers + tests.
- [x] **T3 - Store:** find subscribers, transactional save with both dedup levels, mark sent + tests
  (incl. concurrent identical events).
- [x] **T4 - Matcher handler** wired into the consumer; ticket events acked; tests with the contract
  examples, redelivery and concurrency.
- [x] **T5 - Read API** `GET /api/notifications` + contract + tests (if approved).
- [x] **T6 - Integration:** RabbitMQ integration test (publish → notification stored once even if
  published twice); manual compose run.
- [x] **T7 - Docs and evidence:** architecture.md, Plano_Tarefas, AI log. No commit until asked.

## Evidence (2026-12-06, local)

- `go test -race -count=1 ./...` in `golang:1.23`: all packages pass; `gofmt -l` empty; `go vet`
  with and without `-tags=integration` clean.
- Integration against RabbitMQ 4.1: `TestIntegrationDuplicatePublishNotifiesOnce` and the spec 011
  consumer tests pass with `go test -p 1` (packages share the real queues; without `-p 1` they
  steal each other's messages, so the CI job now uses `-p 1`).
- Mutation checks: removing `UNIQUE` from `deduplication_key` fails
  `TestSaveEventNotificationsDedup` and `TestSameDisruptionDifferentEventNotifiesOnce`; ignoring
  preferences fails `TestPreferencesAreRespected` and `TestResolvedFollowsOriginalTypePreference`.
- Manual compose run (RabbitMQ + Notification): subscription to the example line, the
  `TripDelayed` example published twice through the management API → one notification
  (`IN_APP`, `SENT`) in `GET /api/notifications`, log `duplicate event ignored`; accented
  descriptions stored as UTF-8.
- Docs: `docs/architecture.md` (Matching and deduplication), Plano_Tarefas task 28, AI log LOG-036.

## Completion Criteria

All tasks checked; tests pass locally and in CI; spec moves to `implementation:done`.

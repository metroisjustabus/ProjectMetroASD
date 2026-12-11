# Tasks - M3 Subscriptions and Notification Preferences

## Implementation Order

Branch `feature/M3-notification-subscriptions`, stacked on `feature/M3-rabbitmq-events`.

## Task Checklist

- [x] **T1 - Contract:** `contracts/openapi/notification.yaml` (SUB-06).
- [x] **T2 - Database:** migration 0001, store open/migrate, store tests (SUB-01).
- [x] **T3 - Domain:** target types, validation, preference defaults and `Wants`, tests (SUB-03, SUB-04).
- [x] **T4 - Store operations:** subscriptions create/list/change/remove, preferences get/upsert,
  tests incl. concurrent duplicate create (SUB-03, SUB-04).
- [x] **T5 - API:** router, JWT auth, handlers, error format, request logs, tests (SUB-02..SUB-05).
- [x] **T6 - Wiring:** `main.go`, `/health` with DB check, compose volume, Dockerfile data dir (SUB-06).
- [x] **T7 - Validation:** gofmt, vet, `go test -race`; manual run in compose with a minted token.
- [x] **T8 - Docs and evidence:** architecture.md, AGENTS.md/architecture note for decision 8 if
  approved, Plano_Tarefas, AI log. No commit or push until the human asks.

## Completion Criteria

All tasks checked; tests pass locally and in CI; spec moves to `implementation:done`.

## Deviations From The Design (2026-12-06)

- `contracts/openapi/notification.yaml` uses OpenAPI 3.0.3 (requirements said 3.1) to match
  `ticketing.yaml`.
- `PUT /api/subscriptions/{id}` and `DELETE` answer 400 for a non-UUID id (listed in the contract).
- The `/health` broker-down test moved from `main_test.go` to `internal/api/api_test.go`.

## Validation Evidence (2026-12-06)

- `gofmt`, `go vet`, `go vet -tags=integration`, `go test -race ./...` pass in
  `services/notification` (`golang:1.23`).
- Mutation checks on a copy: removing the owner filter from `RemoveSubscription` fails
  `TestSubscriptionsArePrivate`; turning the unique index into a plain index fails
  `TestSubscriptionLifecycle`, `TestUpdateToDuplicateIs409` and `TestConcurrentCreate`.
- Local compose with a minted token: 401 without token, 403 for STAFF, 201 then 200 with the same
  id for a repeated create, 400 for a bad target type, list, change (200), default and saved
  preferences, remove (204), empty list after remove; preferences kept after restarting the
  Notification container.

## Closure review (2026-12-10, issue #94)

- All tasks checked. PR #59 merged into `develop` on 2026-12-08 (merge commit `61a26d2`). AI log LOG-035.
- CI on `develop`: run [48634048978](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48634048978) (2026-12-10) green in all 12 jobs: `quality-go`, `tests` and `integration-broker` for core, ticketing and notification; `quality-web`; `build-and-verify`; `deploy-dev`.
- Re-run on `develop` at `72531f6`, in Docker (`golang:1.23`): `gofmt`, `go vet` (with and without `-tags=integration`) and `go test -race -count=1 ./...` pass in core, ticketing and notification. Integration tests (`-tags=integration -p 1`) pass against RabbitMQ 4.1 (`rabbitmq:4.1-management`).
- T8: architecture.md, LOG-035 and Plano_Tarefas task 27 are on `develop`; task 27 marked `Concluído` in this review.
- Open item for the team (not code of this spec): decision 8 (the WebApp calls Notification directly) was recorded in AGENTS.md §3.2 as "decided by Sofia on 2026-12-06" and was never confirmed by the team. Spec 029 has since replaced it: the WebApp reaches Notification through the Core (`docs/architecture.md`). The AGENTS.md line needs the team's wording; this review does not change AGENTS.md.
- Status moved to `implementation:done`. `review:done` waits for an independent human review.

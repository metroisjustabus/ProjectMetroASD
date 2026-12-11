# Tasks - M3 Notification Fault Tolerance

## Implementation Order

Branch `feature/M3-notification-fault-tolerance`, stacked on `feature/M3-notification-matching`.

## Task Checklist

- [x] **T1 - Consumer retries** (FT-01…FT-03, FT-11) + tests.
- [x] **T2 - Migration 0003 and store** (`ClaimDue`, `RecordDeliveryFailure`, `DeliveryCounts`,
  lease on insert) + tests incl. concurrent claims (FT-06…FT-09).
- [x] **T3 - Delivery package** (senders, dispatcher, resender) and matcher wiring (FT-04…FT-08,
  FT-12) + tests.
- [x] **T4 - Health and DLQ count** (FT-10) + contract + tests.
- [x] **T5 - Configuration:** `EMAIL_FAILURE_RATE` in main, compose, `.env.example`.
- [x] **T6 - Simulation** with compose (FT-13); write `docs/failure-simulation.md` with results.
- [x] **T7 - Docs and evidence:** architecture.md, Dados_Seed table 17 note, Plano_Tarefas task 29,
  AI log LOG-037. No commit until asked.

## Evidence (2026-12-06, local)

- `go test -race -count=1 ./...` in `golang:1.23`: all packages pass; `gofmt -l` clean for the
  changed files; `go vet` with and without `-tags=integration` clean.
- Integration against RabbitMQ 4.1 (`go test -p 1 -tags=integration`): spec 011 consumer tests,
  `TestIntegrationDuplicatePublishNotifiesOnce` and `TestIntegrationRetryAfterPartialFailureNotifiesOnce`
  pass. The plain `rabbitmq:4.1` image crashes at start on this machine (`.erlang.cookie: eacces`),
  so the local run used the compose broker (`rabbitmq:4.1-management`); CI uses its own service
  container.
- Mutation checks: retrying permanent errors fails `TestPermanentErrorIsNotRetried`; ignoring the
  lease in `ClaimDue` fails 5 store/delivery tests; ignoring the attempt limit fails
  `TestDeliveryGivenUp` and `TestDeliveryFailuresAndGiveUp`.
- Simulation (FT-13): the five scenarios of `docs/failure-simulation.md`, results recorded there.
- Note: plan.md option 1(a) said a retry "holds one of the 10 prefetch slots"; in fact messages are
  handled one at a time, so a retry pauses the queue for at most 7.5 s. Documented in the code and
  in `docs/architecture.md`; behaviour as approved.
- Docs: architecture.md (Failure handling), `docs/failure-simulation.md`, Dados_Seed table 17,
  Plano_Tarefas task 29, contract `/health`, AI log LOG-037.

## Completion Criteria

All tasks checked; tests pass locally and in CI; spec moves to `implementation:done`.

## Closure review (2026-12-10, issue #94)

- All tasks checked. PR #61 merged into `develop` on 2026-12-08 (merge commit `388cea1`). AI log LOG-037.
- CI on `develop`: run [48634048978](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48634048978) (2026-12-10) green in all 12 jobs: `quality-go`, `tests` and `integration-broker` for core, ticketing and notification; `quality-web`; `build-and-verify`; `deploy-dev`.
- Re-run on `develop` at `72531f6`, in Docker (`golang:1.23`): `gofmt`, `go vet` (with and without `-tags=integration`) and `go test -race -count=1 ./...` pass in core, ticketing and notification. Integration tests (`-tags=integration -p 1`) pass against RabbitMQ 4.1 (`rabbitmq:4.1-management`).
- Integration test passed: `TestIntegrationRetryAfterPartialFailureNotifiesOnce`.
- A fresh `rabbitmq:4.1-management` container still fails to start on this machine (`.erlang.cookie: eacces`); the run used the existing local compose broker, as on 2026-12-06.
- Status moved to `implementation:done`. `review:done` waits for an independent human review.

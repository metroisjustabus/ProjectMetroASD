# Tasks - M3 RabbitMQ and Asynchronous Events

## Implementation Order

Branch `feature/M3-rabbitmq-events`, stacked on `feature/M3-ci-all-services` (spec 010). Rebase or
merge onto `develop` once spec 010's PR is merged.

## Task Checklist

- [x] **T1 - Event contracts** (EV-02): envelope + 6 schemas; validate with a JSON Schema tool;
  send to Rafa and João Canais for confirmation.
- [x] **T2 - Local broker** (EV-01): compose + `.env.example`; `docker compose up` shows a healthy
  broker and the management UI.
- [x] **T3 - Notification consumer** (EV-04, EV-05): envelope validation, topology declaration,
  consume loop, DLQ, reconnect with backoff, `/health` broker state, slog JSON logs.
- [x] **T4 - Publishers** (EV-03): Core and Ticketing `internal/events` with bounded publish timeout.
- [x] **T5 - Tests** (EV-06): unit tests; integration tests behind the `integration` tag; CI job
  `integration-broker`.
- [x] **T6 - Manual check:** compose up → publish a sample event → see it logged by Notification
  and in the management UI → stop RabbitMQ → Notification stays healthy → start RabbitMQ →
  reconnects.
- [x] **T7 - Docs and evidence:** architecture.md state rows, AI log entry, Plano_Tarefas.
  No commit or push until the human asks.

## Deviations From The Design (2026-12-06)

- **Broker image:** `rabbitmq:4.1-management` instead of `3.13-management`. The Debian 3.13 image
  fails to start on the developer machine (`Error when reading /var/lib/rabbitmq/.erlang.cookie:
  eacces`); 4.1 starts, and 3.13 is out of community support. Same AMQP 0-9-1 protocol.
- **CI:** besides the `integration-broker` job, `quality-go` also runs `go vet -tags=integration`, so
  the integration test files are vetted. The CI broker uses a throwaway `ci` account because
  `guest` only accepts loopback connections.
- **Health:** `/health` reports `"broker": "disabled"` when `RABBITMQ_URL` is not set.
- **Contracts:** added `trip-disruption-base.json` (shared fields) and `examples/` (one valid
  event per type, used by the contract tests in all three services).
- **Notification default port** stays `8082` (spec 010).

## Validation Evidence (2026-12-06)

- Schemas: all 8 pass `check_schema`; the 6 examples validate against `envelope.json`; 5 broken
  variants are rejected (missing field, extra field, wrong producer, bad UUID, wrong type).
- `gofmt`, `go vet`, `go vet -tags=integration` and `go test -race ./...` pass in core, ticketing and
  notification (`golang:1.23`).
- Integration tests (real RabbitMQ 4.1, `-tags=integration`, not skipped): publish reaches the
  exchange and the publisher reconnects after its connection is dropped (core, ticketing); a valid
  event is consumed; an invalid one lands in the DLQ (notification). Also passed through a
  published port with a `ci` account, as in the CI job.
- `docker compose -f deploy/docker-compose.local.yml up --build`: all 4 containers healthy;
  Notification started before the broker, retried after 1 s and connected.
- Manual T6: the TripDelayed example published via the management API was logged by
  Notification; an invalid message went to the DLQ; with RabbitMQ stopped, Core, Ticketing and
  Notification kept answering `/health` (Notification: `"broker":"disconnected"`), retries at
  1-2-4-8 s were logged, and after restarting RabbitMQ it reconnected in about 8 s. A persistent
  message in the DLQ survived a broker restart (a non-persistent test message did not, as
  expected).
- Workflow passes actionlint (only the pre-existing SC2034 warning); compose file passes
  `docker compose config`.

## Completion Criteria

All tasks checked; local and CI validation recorded; spec moves to `implementation:done`.

## Closure review (2026-12-10, issue #94)

- All tasks checked. PR #58 merged into `develop` on 2026-12-08 (merge commit `01156ca`). AI log LOG-034.
- CI on `develop`: run [48634048978](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48634048978) (2026-12-10) green in all 12 jobs: `quality-go`, `tests` and `integration-broker` for core, ticketing and notification; `quality-web`; `build-and-verify`; `deploy-dev`.
- Re-run on `develop` at `72531f6`, in Docker (`golang:1.23`): `gofmt`, `go vet` (with and without `-tags=integration`) and `go test -race -count=1 ./...` pass in core, ticketing and notification. Integration tests (`-tags=integration -p 1`) pass against RabbitMQ 4.1 (`rabbitmq:4.1-management`).
- Integration tests passed: `TestIntegrationPublishReachesExchange` (core, ticketing), `TestIntegrationPublishedEventIsConsumed` and `TestIntegrationInvalidEventGoesToDLQ` (notification), and `TestIntegrationStaffDelayPublishesTripDelayed` (core, spec 027).
- Contracts re-validated in Docker (`python:3.12-slim`, `jsonschema`): all schemas pass `check_schema`, the 6 examples validate and the 5 broken variants are rejected.
- T7: architecture.md rows, LOG-034 and Plano_Tarefas task 26 are on `develop`; task 26 marked `Concluído` in this review.
- Note: the "Current state" row "Events" in `docs/architecture.md` still says the publishers are not called by any business flow; specs 024 and 027 now publish. That table (dated 2026-12-06) is shared and left for the team's final docs pass.
- Status moved to `implementation:done`. `review:done` waits for an independent human review.

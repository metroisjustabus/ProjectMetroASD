# Design - M3 Notification Fault Tolerance

## Consumer (`internal/consumer`)

- `Permanent(err) error` wraps an error so `IsPermanent` recognises it. `ParseEnvelope` failures are
  permanent already (FT-01).
- `Config.RetryDelays []time.Duration`, default `{500ms, 2s, 5s}` (FT-02). `handle` calls the
  handler; on a non-permanent error it waits the next delay (`select` on `ctx.Done()`) and tries
  again. After the last delay: `Nack(requeue=false)` → DLQ, `ERROR` log with `event_id`,
  `event_type`, `error`, `attempts` (FT-11).
- Context cancelled while waiting → `Nack(requeue=true)` (FT-03).
- `DeadLetterCount(ctx) (int, bool)`: opens a short-lived channel on the current connection and
  reads the DLQ depth with `QueueDeclarePassive`; `false` when disconnected (FT-10).

## Matcher (`internal/matcher`)

- `ParseDisruptionEvent` errors are returned as `consumer.Permanent` (FT-01). Store errors stay
  temporary (FT-02).
- After `SaveEventNotifications`, delivery is handed to the `delivery.Dispatcher` (below) instead
  of the inline `deliver`.

## Delivery (`internal/delivery`, new package)

- `Sender` interface: `Send(ctx, domain.Notification) error`.
  - `InApp`: no-op (stored = visible).
  - `Email{FailureRate, Rand, Logger}`: fails with that probability (`"simulated email failure"`),
    otherwise logs `"email sent (simulated)"` (FT-05).
- `Dispatcher.Deliver(ctx, []Notification)`: for each notification, send with its channel's
  sender; success → `store.MarkSent`; failure → `store.RecordDeliveryFailure(id, err, next)`
  with `next = now + Backoff(attempts)` (30 s doubling, max 10 min), `WARN` log; at the 5th
  failure `ERROR` "delivery given up" (FT-06, FT-07).
- `Resender.Run(ctx)`: every 30 s, `store.ClaimDue(ctx, now, lease 60 s, limit 100)` then
  `Dispatcher.Deliver`. Errors are logged; the loop never exits until `ctx` is done (FT-12).

## Store (`internal/store`)

- Migration `0003_delivery_attempts.sql`:
  `delivery_attempts INTEGER NOT NULL DEFAULT 0 CHECK (delivery_attempts >= 0)`,
  `last_delivery_error TEXT`, `next_attempt_at TEXT` (UTC), index `(status, next_attempt_at)`.
- New notifications are inserted with `next_attempt_at = created_at + 60 s`: the first delivery
  is done inline by the matcher; if the process dies before it, the resender picks it up after
  the lease (FT-08).
- `ClaimDue`: in one transaction, select `PENDING` rows with `delivery_attempts < 5` and
  `next_attempt_at <= now`, and push their `next_attempt_at` to `now + lease` with
  `UPDATE ... WHERE id = ? AND next_attempt_at <= now`; only rows actually updated are returned
  (FT-09).
- `RecordDeliveryFailure(id, err, next)`: `delivery_attempts + 1`, `last_delivery_error`,
  `next_attempt_at`; returns the new attempt count.
- `DeliveryCounts`: pending (attempts < 5) and given up (attempts ≥ 5) (FT-10).

## API

`/health` adds `pending_notifications`, `failed_deliveries` and `dlq_messages` (omitted when the
broker is disconnected or disabled). A database error still answers 503; anything else 200
(FT-10). Contract `contracts/openapi/notification.yaml` updated.

## Configuration

`EMAIL_FAILURE_RATE` (default 0) in `main.go`, `deploy/docker-compose.local.yml` and
`deploy/.env.example`. Retry delays, resend interval, lease and maximum attempts are constants
(changeable in tests).

## Docs

- `docs/architecture.md`: "Failure handling (spec 014)" section.
- `docs/failure-simulation.md`: step-by-step compose simulation and DLQ inspection/replay
  procedure (FT-13), with the results observed.
- `docs/planning/Dados_Seed.md` table 17: note the three new columns (decision 2).

## Tests

| FT | Test |
|---|---|
| 01–03, 11 | consumer unit tests with a fake delivery and a fake handler (fails N times / permanent / ctx cancelled), fast delays |
| 04 | matcher: store fails twice then works → one notification per passenger |
| 05–07 | delivery: email rate 0 / 1, backoff, failure recorded, given up after 5 |
| 08 | store/resender: PENDING row with expired lease is delivered |
| 09 | 20 concurrent `ClaimDue` → each notification claimed once |
| 10, 12 | API: `/health` counts, 200 with broker down; resender keeps running when the store errors |
| 13 | manual simulation, results in tasks.md and `docs/failure-simulation.md` |

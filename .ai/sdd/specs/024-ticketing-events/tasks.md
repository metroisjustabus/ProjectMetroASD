# Tasks — Ticketing publishes its events

Branch: `feature/M3-ticketing-events` (from `develop`) · Issue #31

## Task Checklist

- [x] **T1 - Store** (TE-02) — `ExpireTickets` returns the expired tickets; tests: returned once, not again.
- [x] **T2 - Expiry job** (TE-02, TE-03) — publishes per ticket; test with a fake publisher, broker error logged and job continues.
- [x] **T3 - Purchase** (TE-01, TE-03) — publish after commit, not on replay; tests: one event, none on replay, purchase still 201 when publish fails.
- [x] **T4 - main.go** (TE-04) — wiring and warning without `RABBITMQ_URL`.
- [x] **T5 - Integration** — with RabbitMQ: purchase → `TicketPurchased` on `metro.events`; local stack: Notification consumes it.
- [x] **T6 - Docs and AI log**.

## Evidence (2026-12-09)

- T1–T4: `gofmt`, `go vet`, `go test ./...` green; `-race` on `api`, `expiry`, `store` green.
  New tests: `TestPurchasePublishesTicketPurchasedOnce` (one event, none on replay, payload in
  UTC), `TestPurchaseSucceedsWhenPublishFails`, `TestRunOncePublishesOneEventPerExpiredTicket`
  (one per ticket, failure logged, next one still sent), `TestRunOnceWithoutPublisherOrTickets`;
  `TestExpireTicketsIsIdempotent` now checks that a ticket is returned by one run only.
- T5: local stack (RabbitMQ, Ticketing rebuilt from this branch). Demo passenger buys T1 through
  the Core → Ticketing log "event published … TicketPurchased" and Notification "ticket event
  recorded … TicketPurchased". A second T1 with `valid_until` moved to the past in the local
  database → next job run "tickets expired count 1", "event published … TicketExpired", consumed by
  Notification.
- **Gap found (not in this spec):** when a validation uses the last journey, the validation itself
  stores EXPIRED (`store/validations.go`), so the job never sees that ticket and no
  `TicketExpired` is published for it. Proposed follow-up: publish from the validation after the
  commit when the ticket became EXPIRED. Waiting for the member's decision.

## Completion Criteria

Go tests (unit + integration) green; PR to `develop` with `Closes #31`; AI log.

## Approval

Approved by João Canais on 2026-12-09 ("aprovo da pr").

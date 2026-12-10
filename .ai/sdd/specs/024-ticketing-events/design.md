# Design — Ticketing publishes its events

- `internal/api`: `Config.Events` (interface `Publish(ctx, eventType, payload) (events.Envelope, error)`,
  nil = disabled). `purchase` handler, after `PurchaseTicket` returns `replayed == false`, starts a
  goroutine with `context.WithoutCancel` that publishes `TicketPurchasedPayload` (from the stored
  ticket) and logs a failure. A `sync.WaitGroup` lets tests wait (`WaitForEvents`).
- `internal/store`: `ExpireTickets(ctx, now) ([]ExpiredTicket, error)` with
  `UPDATE … SET status='EXPIRED' WHERE … RETURNING id, user_id` (one statement, so a ticket is
  returned by exactly one run).
- `internal/expiry`: `Run`/`RunOnce` take an optional publisher; after the update, publish one
  `TicketExpiredPayload{ticket_id, user_id, expired_at: now}` per row, logging failures.
- `main.go`: `RABBITMQ_URL` → `events.NewPublisher`, closed on shutdown; passed to API and job.
- Docs: `docs/architecture.md` event table (TicketPurchased / TicketExpired now published).

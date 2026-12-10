# Plan — Ticketing publishes its events

1. `main.go`: when `RABBITMQ_URL` is set, create the publisher; otherwise log a warning (NFR1).
2. Purchase: after the transaction commits, publish `TicketPurchased` once per new ticket (not on an
   idempotent replay), in the background, without delaying or failing the HTTP answer.
3. Expiry: the store returns the tickets it marked EXPIRED; the job publishes one `TicketExpired`
   per ticket.
4. Tests with a fake publisher; integration test against RabbitMQ; contract checks reuse the
   existing payload tests.

Out of scope: outbox / guaranteed delivery; consumers (Notification already records ticket events).

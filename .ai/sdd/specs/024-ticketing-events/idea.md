# Idea — Ticketing publishes its events (issue #31)

The Ticketing service has an `events` package (envelope, payloads, publisher, contract tests) but no
business flow calls it: a purchase never publishes `TicketPurchased` and the expiry job never
publishes `TicketExpired`. Issue #31 asks that "producers publish events in the agreed format".
The Core side is wired in PR #100 (spec 027). Same team decision as spec 027: best effort, no
outbox (João Canais, 2026-12-09).

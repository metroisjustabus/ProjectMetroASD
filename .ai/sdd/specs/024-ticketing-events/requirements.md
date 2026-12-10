# Requirements — Ticketing publishes its events

| ID | Requirement | Source |
|---|---|---|
| TE-01 | A purchase that creates a ticket publishes one `TicketPurchased` (contract `contracts/events/TicketPurchased.json`) after the commit. An idempotent replay (same key + payload) publishes nothing. | FR10, NFR3, #31 |
| TE-02 | Each ticket the expiry job turns from ACTIVE to EXPIRED publishes one `TicketExpired` with `expired_at` = the job's run time (UTC). A ticket already EXPIRED publishes nothing on later runs. | FR12, #31 |
| TE-03 | Publishing never delays or fails a purchase, and a broker outage never stops the expiry job; failures are logged with the event type and ticket id (best effort, no outbox). | NFR1, NFR2, NFR7 |
| TE-04 | Without `RABBITMQ_URL` the service starts and works, with a warning. | NFR1 |

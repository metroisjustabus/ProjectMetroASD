# Failure simulation and recovery (spec 014, issue #32)

How to reproduce the failure scenarios of NFR1 and NFR2 with the local compose stack, and how to
recover messages parked in the dead-letter queue (DLQ). Results observed on 2026-12-06 are at the
end.

The [issue #91 evidence index](../test-evidence/issue-91/README.md) is the handoff for issue #34. See the [repository-relative reproduction procedure](../test-evidence/issue-91/reproduce.md) for the combined baseline, outage and replay checks.

## Setup

```bash
export JWT_SECRET=local-dev-secret-at-least-32-bytes-long
docker compose -f deploy/docker-compose.local.yml up -d --build
curl localhost:8082/health
# {"broker":"connected","dlq_messages":0,"failed_deliveries":0,"pending_notifications":0,"status":"ok"}
```

- **Publishing an event by hand:** open <http://localhost:15672> (user/password `metro`/`metro`
  unless changed in `deploy/.env`) → *Exchanges* → `metro.events` → *Publish message*. Set
  *Routing key* to the event type (e.g. `TripDelayed`), *Delivery mode* to *2 - Persistent*,
  paste a file from `contracts/events/examples/` as *Payload*, and change its `event_id` (and
  `payload.disruption_id` for a new disruption) every time you want a new event.
- **A passenger token:** a JWT signed with `JWT_SECRET` (HS256, claims `sub`, `role: PASSENGER`,
  `exp`), as Core will issue. To see notifications, subscribe that passenger to the example line
  `3c4d5e6f-7a8b-4c9d-8e1f-2a3b4c5d6e7f` with `POST /api/subscriptions`.

## What `/health` tells you

| Field | Meaning |
|---|---|
| `broker` | `connected`, `disconnected` (the consumer keeps reconnecting) or `disabled` |
| `pending_notifications` | Stored but not delivered yet; the resender retries them every 30 s |
| `failed_deliveries` | Given up after 5 failed deliveries. Still visible in-app; see "Recovery" |
| `dlq_messages` | Events parked in `notification.events.dlq`. Omitted while the broker is unreachable |

`/health` answers 200 whenever the database answers, whatever the broker does (NFR1).

## Scenarios

### 1. Notification down

```bash
docker compose -f deploy/docker-compose.local.yml stop notification
curl localhost:5000/health; curl localhost:5001/health      # Core and Ticketing still answer
# publish a TripDelayed (see Setup): it waits in notification.events
docker compose -f deploy/docker-compose.local.yml exec rabbitmq rabbitmqctl list_queues name messages
docker compose -f deploy/docker-compose.local.yml start notification
# the queued event is processed: the subscribed passenger gets the notification (SENT)
```

### 2. Broker down

```bash
docker compose -f deploy/docker-compose.local.yml stop rabbitmq
curl localhost:8082/health        # 200, "broker":"disconnected"
# the REST API of every service keeps working
docker compose -f deploy/docker-compose.local.yml start rabbitmq
curl localhost:8082/health        # "connected" again after a few seconds (backoff 1 s doubling, max 30 s)
```

Events published by Core/Ticketing **while** the broker is down are lost (no outbox; known
limitation decided in spec 011).

### 3. Email failures and resending

```bash
# passenger with "channel":"EMAIL" in PUT /api/preferences
EMAIL_FAILURE_RATE=1 docker compose -f deploy/docker-compose.local.yml up -d notification
# publish an event: log "delivery failed, will retry"; the notification is PENDING but already
# visible in GET /api/notifications (in-app fallback); /health "pending_notifications":1
EMAIL_FAILURE_RATE=0 docker compose -f deploy/docker-compose.local.yml up -d notification
# within about a minute: log "email sent (simulated)", status SENT, "pending_notifications":0
```

Retries wait 30 s, 1 min, 2 min, 4 min; after the 5th failure the log shows `ERROR` "delivery
given up" and `/health` counts it in `failed_deliveries`. With a rate between 0 and 1 (e.g.
`0.5`) some emails fail and are resent.

### 4. Temporary database errors

Covered by automated tests (a real broker cannot easily lock the SQLite file):
`TestTemporaryErrorIsRetriedThenAcked`, `TestRetriesAreBoundedAndLogged`,
`TestIntegrationRetryAfterPartialFailureNotifiesOnce`. A temporary error is retried after 0.5 s,
2 s and 5 s; if it still fails the event goes to the DLQ (`ERROR` "event handler failed after
retries, sent to DLQ").

### 5. Invalid event → DLQ

Publish a `TripDelayed` without `payload.delay_minutes`. It goes to the DLQ at once, without
retries: `ERROR` "event handler failed permanently, sent to DLQ" with the `event_id` and the
reason; `/health` shows `"dlq_messages":1`.

## Recovery

### Events in the DLQ

1. Find the cause in the logs: search the `event_id` in the Notification `ERROR` lines.
2. Fix the cause. A bug in Notification: deploy the fix. A bad message from a producer: fix the
   producer; the parked message has to be corrected by hand.
3. Take the message out: <http://localhost:15672> → *Queues* → `notification.events.dlq` →
   *Get messages*, *Ack mode* = *Reject requeue false* (removes it from the DLQ), *Messages* = 1.
   Copy its payload and routing key.
4. Publish it again to `metro.events` with the same routing key (correct it first if the message
   itself was wrong). Keeping the same `event_id` is safe: Notification ignores events it has
   already processed, and an event that failed was not recorded.
5. Check `/health`: `dlq_messages` back to 0, and the passenger has the notification.

Publishing an unchanged invalid message sends it straight back to the DLQ.

### Given-up deliveries

They stay `PENDING` and visible in-app, so passengers do not lose them. To retry them after
fixing the email channel, stop Notification, reset their counter with any SQLite client on the
database file (volume `notification-data`, file `notification.db`; local/dev only, the image has
no SQLite client) and start it again:

```sql
UPDATE notifications
SET delivery_attempts = 0, next_attempt_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
WHERE status = 'PENDING' AND delivery_attempts >= 5;
```

The resender picks them up when the service starts.

## Results (2026-12-06, local compose, project name `metro-sim`)

| Scenario | Observed |
|---|---|
| 1 | Core and Ticketing `/health` 200 while Notification was stopped; the event published meanwhile was waiting in the queue and became a `SENT` notification after the restart |
| 2 | Notification `/health` 200 `disconnected`, `GET /api/subscriptions` 200; reconnected about 6 s after RabbitMQ started |
| 3 | Rate 1: `WARN` "delivery failed, will retry", notification `PENDING` and listed in-app, `pending_notifications` 1. Rate 0: `email sent (simulated)` 32 s later, `SENT`, `pending_notifications` 0 |
| 4 | Automated tests pass (unit and RabbitMQ integration) |
| 5 | `ERROR` "event handler failed permanently, sent to DLQ" with `attempts` 1; `dlq_messages` 1; after taking it out, adding `delay_minutes` and republishing: notification created, `dlq_messages` 0 |

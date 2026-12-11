# T5 — Notification deduplication

[Evidence index](README.md) · [Reproduction procedure](reproduce.md)

Command blocks in the historical records show what was executed. Temporary paths there are provenance. The reproduction procedure uses repository-relative helpers.

## Historical record LOG-090

[Exact prompt and outcome](../../convo_log_files/2026-12-11/LOG-090-issue-91-t5-notification-dedup.md)

## Execution

Revision `ab1ad53`, branch `test/failure-validation-recovery-idempotency`, service date 2026-12-11 Europe/Lisbon. The retained local stack was healthy. Runtime sources in `web`, `services` and `deploy` match build revision `a064267`.

```bash
run=$(cat /tmp/metro-91-updated-active)
docker compose --env-file "$run/local.env" -p metro-91-t1-updated -f deploy/docker-compose.local.yml ps --format '{{.Service}} {{.State}} {{.Health}}'
PYTHONDONTWRITEBYTECODE=1 python3 /tmp/metro-91-t5.py "$run/local.env" | tee "$run/t5-checks.jsonl"
```

[Verification driver](helpers/historical/LOG-090-t5-driver.py) and [full published envelopes, consumer log lines, queue readings, and persisted inbox snapshots](artifacts/t5/notification-deliveries.jsonl). To repeat from the repository root, use the evidence driver in place of the temporary driver. It creates fresh test passengers and subscription records on the local stack. The original, exact replay, equivalent event, and positive control are persistent AMQP deliveries published to `metro.events` using the RabbitMQ management API. The exact replay republishes the same serialized envelope deliberately, exercising consumer deduplication by identity. The broker was not forced to redeliver an unacknowledged message.

The driver reads `docker compose … logs --no-log-prefix notification` and waits for the expected event-specific log before checking queue drain and authenticated passenger results via Core's `GET /api/notification/notifications`. Credentials, session tokens and broker authentication are excluded.

## Results

Two passengers subscribed to trip instance `087d7e5a-1df7-5265-ac0a-ddf02d44b493`. A third passenger had no subscriptions. All inboxes were empty at baseline. The deduplication key is `passenger UUID:disruption UUID:DELAY`, so changing only the event ID leaves both intended passengers' keys unchanged.

| Delivery | Consumer evidence | Subscriber A | Subscriber B | Unsubscribed |
|---|---|---:|---:|---:|
| Original event `38ed157e-24ba-4733-be9b-7a5b8e408b06`, occurrence `4ff8f0e8-2998-4c1a-bd44-f4cca16c3dda` | `event processed`, notified 2 | 1 | 1 | 0 |
| Identical envelope with the same event ID | `duplicate event ignored` for the same ID | 1 | 1 | 0 |
| New event ID `258ccc66-7e35-4e12-9a12-bb15252d7481`, same occurrence/type | `event processed`, notified 0, already notified 2 | 1 | 1 | 0 |
| New event ID `14093fbf-1640-428a-aee5-5652761ee454`, new occurrence `7105fabb-a7ab-4e89-b749-e4ae4e10da90`, same type | `event processed`, notified 2 | 2 | 2 | 0 |

All four subscriber rows at the end were `SENT` and type `DELAY`, exactly one per subscriber and occurrence. Both original row IDs remained unchanged after both replays and after the control. RabbitMQ returned zero ready and zero unacknowledged messages after each delivery, with one active consumer. The DLQ was empty at the end. Local stack and fixtures remain available for the next task. Raw output: `/tmp/metro-91-updated.ThKcdy/t5-checks.jsonl`.

## Supporting artifacts

- [t5-checks.jsonl](artifacts/t5/notification-deliveries.jsonl)

See the [artifact inventory](inventory.md) for all historical sources, deduplication and missing files.

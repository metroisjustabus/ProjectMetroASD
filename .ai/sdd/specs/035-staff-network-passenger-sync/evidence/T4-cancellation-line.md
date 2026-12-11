# T4 cancellation notifications

Verified on 2026-12-11 against revision `e87883cd78ada7dbf14c3697aa93895ce40878dd` with the T4 working tree. A fresh local Compose project ran Core, RabbitMQ, Notification, WebApp and HTTPS. Staff and the passenger used separate sessions. A temporary RabbitMQ binding captured the same cancellation events independently of the Notification queue.

## Production path

A Staff POST to `/api/trips/{id}/disruptions` committed a cancellation. Core loaded the trip's versioned departure and authoritative `lines.code` and published `TripCancelled` after the commit. Notification parsed the envelope, matched subscriptions using the line UUID, formatted the text from the event, persisted the deduplicated notification and dispatched it. The passenger's authenticated `GET /api/notification/notifications` returned the stored message, which Chromium displayed on `/notifications`.

## Observed results

| Trip | Trip instance ID | Message displayed |
|---|---|---|
| L2 outbound | `bc7c10fc-e932-5fcb-a04b-7b329680fe74` | The 08:00 trip on line L2 on 2026-12-12 has been cancelled. T4 road closure near Aeminium. |
| L3 outbound | `db58d9c7-11f2-5043-83db-fe20f0131e12` | The 08:00 trip on line L3 on 2026-12-12 has been cancelled. T4 service interruption. |
| Legacy v1 replay fixture | Derived from the captured L2 event with distinct event and disruption IDs | The 08:00 trip on 2026-12-12 has been cancelled. |

Both original Core events produced one `SENT` notification for the passenger subscribed to both lines. Replaying the same two event IDs produced no notifications. Republishing the L2 disruption with a different event ID also produced no notification. The legacy fixture omitted `line_code` and `description` and produced one `SENT` notification. Chromium showed exactly three cards after the replay.

The [optional v1 field](../../../../../contracts/events/TripCancelled.json) keeps existing events valid. Deploy the accepting Notification consumer before Core starts sending the field because the previous consumer rejects unknown keys. Notification formats the notice from the event and keeps line UUIDs for matching. The Staff cancellation API still requires a description. The matcher test also covers a labeled cancellation with no description.

## Evidence

- [Staff responses, captured envelopes and passenger API responses](t4-api-broker.jsonl)
- [Matcher log showing both deduplication checks](t4-matcher.log)
- [Passenger screenshot](t4-notifications.png) and [Chromium text assertions](t4-browser.jsonl)
- The six checked-in examples, both captured envelopes and the legacy fixture passed JSON Schema draft 2020-12 validation.
- [Go test output](t4-go-tests.log)
- [Compose cleanup](t4-cleanup.log). No test project containers, volumes or networks remained.

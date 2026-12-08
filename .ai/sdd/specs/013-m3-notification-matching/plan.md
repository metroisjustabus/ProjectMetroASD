# Plan - M3 Notification Matching and Deduplication

## Objective

Turn each disruption event into at most one notification per affected passenger, following their
subscriptions and preferences, and never twice for the same event or disruption.

## Proposed Decisions

1. **Matching rule (FR20).** A passenger is affected by a trip-disruption event if they have an
   active subscription with
   - `LINE` = payload `line_id`, or
   - `STOP` ∈ payload `stop_ids` (for `TripDiverted` this already includes the skipped stops), or
   - `TRIP_TEMPLATE` = payload `trip_template_id`, or
   - `TRIP_INSTANCE` = payload `trip_instance_id`.
   One passenger matching several ways still gets one notification (AM-12).
2. **Preferences (FR19).** `TripDelayed` needs `notify_delays`, `TripCancelled`
   `notify_cancellations`, `TripDiverted` `notify_diversions` (`Preferences.Wants`, spec 012).
   Passengers without saved preferences get the defaults (all on). The channel comes from the
   preferences at the moment the notification is created.
3. **`DisruptionResolved` (MI-04):** *open question 2.*
4. **Notification types and deduplication key (AM-12, AGENTS.md 4.5).** Type = `DELAY`,
   `CANCELLATION`, `DIVERSION` or `RESOLVED`. Key = `<user_id>:<disruption_id>:<type>`, `UNIQUE`.
   Consequence: a LINE disruption expanded by Core into many trip events (AM-09) gives a passenger
   subscribed to the line **one** notification, not one per trip; a later update of the same
   delay (10 → 20 min) does not notify again. This is what AM-12 states; noted as a limitation.
5. **Event deduplication (AGENTS.md 4.4, AM-15).** New table `processed_events(event_id PK,
   event_type, processed_at)`. Inserting it and all notifications of the event happen in **one
   transaction**: a redelivered event finds its id and is acked without effect. Not in the
   17-table model, so it needs approval: *open question 1.*
6. **Ticket events and FR9.** IN-01 (which tickets "match" a trip) is still open, so FR9 is not
   implemented. `TicketPurchased` / `TicketExpired` are acked and recorded in `processed_events`
   but do nothing else. The handler is written so FR9 can be added as a second source of
   affected users later. *Open question 3: confirm.*
7. **Delivery (MI-06).** `IN_APP`: stored with status `SENT` (it is visible in the app).
   `EMAIL`: simulated by a structured log line, then `SENT`. Failures and retries are #32.
8. **Text.** Title and message are generated from the payload. Language: *open question 4.*
9. **Read API:** *open question 5.*
10. **Failure handling for now.** If the transaction fails, the handler returns an error and the
    message goes to the DLQ (spec 011). Nothing is half-stored. #32 adds retries.

## Open Questions (need a human answer before `plan:approved`)

1. **Approve the `processed_events` table** (new, not in Dados_Seed)? Without it, event-level
   dedup would rely only on the notification key, which does not cover ticket events or events
   that matched nobody.
2. **`DisruptionResolved`:** notify the same people as the original disruption, filtered by the
   preference of the original type (recommended), or always notify regardless of preferences?
3. **FR9 / IN-01:** confirm FR9 stays out of this spec until the team decides IN-01.
4. **Language of the notification text:** English (MI-09 says single language, English) or
   Portuguese (the Dados_Seed example is "Atraso na Linha 1")?
5. **Add `GET /api/notifications`** (passenger's own, newest first) in this spec so the web app and
   the demo can show them (recommended), or leave it for later?

## Exit Criteria

All four acceptance criteria of #28 covered by tests, including a redelivered event and the same
event processed concurrently.

## Decisions (2026-12-06, Sofia)

1. **`processed_events`:** approved (new table in Notification's own database).
2. **`DisruptionResolved`:** notifies the passengers matching the event, filtered by the preference
   of the original disruption type (payload `disruption_type`); notification type `RESOLVED`.
3. **FR9 / IN-01:** FR9 stays out of this spec until the team decides IN-01. Ticket events are
   acked and recorded in `processed_events` only.
4. **Language:** English (MI-09).
5. **Read API:** `GET /api/notifications` is in scope (MAT-06).

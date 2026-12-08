# Issue #28 — Notification matching and deduplication (plan task 28, FR9, FR20)

**Spec:** `.ai/sdd/specs/013-m3-notification-matching/` · **Log:** LOG-036 · **Branch:** `feature/M3-notification-matching`

## What the issue asked for

When a disruption event arrives, create notifications for the passengers affected by it, never
twice for the same thing.

## What was done

- **Matcher** (`services/notification/internal/matcher/`) turns each disruption event into
  notifications:
  1. finds active subscriptions to the affected line, stop or trip;
  2. keeps only passengers whose preferences accept that type (`DisruptionResolved` follows the
     preference of the original disruption);
  3. stores the notifications with English texts.
- **Two layers of deduplication**, in one transaction (AGENTS §4):
  - `processed_events(event_id)` — the same event delivered twice is ignored;
  - `notifications.deduplication_key UNIQUE` (`user:disruption:TYPE`) — at most one per user,
    disruption and type.
- **New endpoint:** `GET /api/notifications` — the passenger's own notifications.
- Migration `0002_notifications.sql`.
- CI runs the integration tests one package at a time (`go test -p 1`) because they share queues.

## What the team needs to know

- **FR9 is left out** until the team decides IN-01.
- Notifications are only created when Core actually publishes disruption events (Rafa, see #31).

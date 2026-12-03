# Design - Dynamic Trip Occupancy

## Traceability

| Requirement | Design element |
|---|---|
| TO-01, TO-02 | `domain.Occupancy(accepted, manual, max, thresholds)` |
| TO-03 | `store.incrementOccupancy(tx, trip)` called from the validation transaction |
| TO-04 | `GET /api/occupancy/{id}`, `GET /api/occupancy?trip_instance_id=` |
| TO-05 | `PUT /api/occupancy/{id}/adjustment` |

## Components And Interfaces

| Method | Path | Auth | Request | Responses |
|---|---|---|---|---|
| GET | `/api/occupancy/{trip_instance_id}` | public | — | `200 Occupancy` |
| GET | `/api/occupancy?trip_instance_id=a,b` | public | — | `200 [Occupancy]` (max 100 ids, else `400`) |
| PUT | `/api/occupancy/{trip_instance_id}/adjustment` | STAFF | `{"manual_adjustment": int}` | `200 Occupancy`, `400`, `401`, `403` |

`Occupancy`: `trip_instance_id, current_occupancy, max_capacity, remaining, status, manual_adjustment, updated_at`.

## Data

Migration `0003_trip_occupancy.sql`:

```sql
CREATE TABLE trip_occupancy (
  id TEXT PRIMARY KEY,
  trip_instance_id TEXT NOT NULL UNIQUE,   -- logical id (Core), D13
  current_occupancy INTEGER NOT NULL DEFAULT 0 CHECK (current_occupancy >= 0),
  max_capacity INTEGER NOT NULL CHECK (max_capacity > 0),   -- D14
  status TEXT NOT NULL CHECK (status IN ('LOW','MEDIUM','FULL')),
  manual_adjustment INTEGER NOT NULL DEFAULT 0,
  updated_at TEXT NOT NULL
);
```

`current_occupancy` stores the clamped value. The accepted count is read with
`SELECT COUNT(*) FROM ticket_validations WHERE trip_instance_id=? AND status='ACCEPTED'` inside the
same transaction, so the stored value can always be recomputed (no drifting counter).

## Failure Handling

Upsert (`INSERT ... ON CONFLICT(trip_instance_id) DO UPDATE`) inside the caller's transaction.
Thresholds and default capacity from env (`OCCUPANCY_MEDIUM_PCT=50`, `OCCUPANCY_FULL_PCT=90`,
`DEFAULT_MAX_CAPACITY=80`).

## Files Expected To Change

`internal/domain/occupancy.go`, `internal/store/occupancy.go`, `internal/api/occupancy.go`,
tests, `migrations/0003_*.sql`, `contracts/openapi/ticketing.yaml`.

## Validation

Table-driven thresholds (39/40/71/72/80, clamping below 0 and above max); validation flow
tests from spec 004 assert occupancy; STAFF/PASSENGER on adjustment.

## Risks

Seed rows of `docs/seed/04-ocupacao.md` need Core trip instance ids; seeded later with the
Core seed (task 12/20).

## Approval

Approved by João Canais on 2026-12-03, including the extra tables/columns and dependencies listed.

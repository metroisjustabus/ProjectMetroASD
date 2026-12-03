# Requirements - Dynamic Trip Occupancy

## Traceability

| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| TO-01 Occupancy formula | FR17, AM-06 | D14 |
| TO-02 Status thresholds | FR16, AM-07 | — |
| TO-03 Updated with validations | FR17, AM-05, NFR3 | — |
| TO-04 Read occupancy | FR15, FR16, IN-02 | D13, D15 |
| TO-05 Manual adjustment | AM-06, FR15 | D15 |

## Functional Requirements

### TO-01 - Occupancy formula

- `trip_occupancy` row per `trip_instance_id` (UNIQUE), created on first use with
  `max_capacity = DEFAULT_MAX_CAPACITY` (default 80).
- `current_occupancy = clamp(accepted_validations + manual_adjustment, 0, max_capacity)`;
  `remaining = max_capacity − current_occupancy`.

### TO-02 - Status thresholds

- `LOW` < `OCCUPANCY_MEDIUM_PCT` (50 %) ≤ `MEDIUM` < `OCCUPANCY_FULL_PCT` (90 %) ≤ `FULL`,
  thresholds from environment variables.
- Acceptance (max 80): 39 → LOW, 40 → MEDIUM, 71 → MEDIUM, 72 → FULL, 80 → FULL.

### TO-03 - Updated with validations

- Each `ACCEPTED` validation increments the count inside the same transaction as the
  validation (spec 004). `DUPLICATE` and `REJECTED` do not. A replayed request (same key)
  does not increment again.
- `updated_at` set on every change.

### TO-04 - Read occupancy

- `GET /api/occupancy/{trip_instance_id}` and `GET /api/occupancy?trip_instance_id=a,b,…` are
  public and return `current_occupancy`, `max_capacity`, `remaining`, `status`, `updated_at`.
  Unknown trip → zero occupancy, `LOW`.

### TO-05 - Manual adjustment

- `PUT /api/occupancy/{trip_instance_id}/adjustment` (role `STAFF`) with
  `{"manual_adjustment": <int>}` sets the value (may be negative); status recomputed.
- PASSENGER → `403`.

## Non-functional Constraints

As spec 003.

## Evidence Requirements

Table-driven threshold tests, validation-driven increment tests, CI run, PR, AI log entry.

## Approval

Approved by João Canais on 2026-12-03.

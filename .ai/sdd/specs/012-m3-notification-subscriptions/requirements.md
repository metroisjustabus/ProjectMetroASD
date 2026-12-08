# Requirements - M3 Subscriptions and Notification Preferences

## Traceability

- GitHub issue: #30; Plano_Tarefas task 27
- Project requirements: FR18, FR19, AM-13, MI-07, IN-02, NFR4, NFR7; AGENTS.md sections 3, 5, 6

## Functional Requirements

### SUB-01 - Database

- Notification opens its own SQLite file (`DB_PATH`) and applies embedded migrations once each,
  in order, recorded in `schema_migrations`; applied files are never edited.
- Tables `subscriptions` and `notification_preferences` follow Dados_Seed tables 15 and 16
  (plus the columns approved for open question 1). Enums use `CHECK (... IN (...))`; ids are UUID
  `TEXT`; timestamps are UTC ISO-8601 `TEXT`; `user_id` has no foreign key (it lives in Core).

### SUB-02 - Authentication and ownership

- Missing, malformed, wrongly signed or expired token → 401.
- Role other than `PASSENGER` → 403.
- The user id is taken only from the token `sub`; requests never carry a user id.
- A subscription of another user is reported as 404.

### SUB-03 - Subscriptions

- Create with `target_type` ∈ {LINE, STOP, TRIP_TEMPLATE, TRIP_INSTANCE} and a UUID `target_id`.
- List returns only the caller's active subscriptions, newest first.
- Change replaces `target_type` and `target_id` (if approved).
- Remove makes the subscription disappear from the list and stops it matching events.
- A duplicate active subscription is never stored twice.

### SUB-04 - Preferences

- `GET` returns the saved preferences or the defaults (all on, `IN_APP`).
- `PUT` with `notify_delays`, `notify_cancellations`, `notify_diversions` (booleans) and
  `channel` ∈ {IN_APP, EMAIL} saves them; all four fields are required.
- A domain function answers "does this user want a notification of type X?" for #28.

### SUB-05 - Invalid input

- Bad JSON, unknown fields, missing fields, unknown enum values, non-UUID ids → 400 with
  `{"error": "invalid_request", "message": ...}`.

### SUB-06 - Contract and health

- `contracts/openapi/notification.yaml` (OpenAPI 3.1) describes every endpoint, body and error.
- `/health` answers 503 if the database is unreachable, otherwise 200 with the broker state.

### SUB-07 - Tests

- Store tests (SQLite in a temp dir) and API tests (httptest + minted tokens) for every rule
  above, including two passengers and the concurrent duplicate create.

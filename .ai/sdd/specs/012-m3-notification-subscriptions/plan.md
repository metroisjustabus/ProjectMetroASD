# Plan - M3 Subscriptions and Notification Preferences

## Objective

Store each passenger's subscriptions (FR18, AM-13) and notification preferences (FR19) in the
Notification database and let the passenger manage them through a JWT-protected REST API.

## Proposed Decisions

1. **Same stack and patterns as Ticketing** (specs 003–005): `modernc.org/sqlite`, embedded
   migrations applied in order, `golang-jwt/jwt/v5`, `google/uuid`, JSON errors
   `{"error": code, "message": text}`, structured request logs. These are new to the Notification
   module but already used in the repository (no new technology).
2. **Auth:** decision D3 of spec 003. Every endpoint requires a valid token with role
   `PASSENGER`; `STAFF` gets 403 (subscriptions are personal). The user id comes only from the
   token's `sub` (AGENTS.md section 6). A passenger only sees and changes their own rows; another
   user's id answers 404 (no information leak).
3. **Removal and MI-07 (no hard delete):** *open question 1.*
4. **Target existence:** `target_id` is only checked to be a UUID. Notification does not call
   Core to confirm the line/stop/trip exists: AGENTS.md section 3.2 lists no Notification → Core
   call, and a typo'd id simply never matches an event. *Open question 2 (needs confirmation).*
5. **Duplicates:** at most one active subscription per `user + target_type + target_id`,
   enforced by a UNIQUE index. Creating one that already exists returns the existing one with
   200 (idempotent), not an error. *Open question 3.*
6. **"Change" a subscription (criterion 1):** `PUT /api/subscriptions/{id}` replaces its
   `target_type` / `target_id`. *Open question 4.*
7. **Preferences:** one row per user (`UNIQUE(user_id)`). If a passenger never saved any, the
   defaults are all three types on, channel `IN_APP` (the Dados_Seed example row); `GET` returns
   the defaults without writing them. `PUT` creates or replaces the row (upsert), all four fields
   required.
8. **Web App → Notification REST:** AGENTS.md section 3.2 names only Web App → Core/Ticketing,
   but passengers must manage subscriptions in Notification (architecture.md open question 2).
   This spec adds that REST API. *Open question 5 (needs confirmation).*

## Endpoints

| Method | Path | Result |
|---|---|---|
| GET | `/api/subscriptions` | 200, list of the caller's active subscriptions |
| POST | `/api/subscriptions` | 201 created, or 200 if it already existed |
| PUT | `/api/subscriptions/{id}` | 200 updated; 404 if not the caller's / removed |
| DELETE | `/api/subscriptions/{id}` | 204; 404 if not the caller's / already removed |
| GET | `/api/preferences` | 200, saved or default preferences |
| PUT | `/api/preferences` | 200, saved preferences |

## Open Questions (need a human answer before `plan:approved`)

1. **How to "remove" without hard delete (MI-07)?** Dados_Seed's `subscriptions` has no status
   column. Options: (a) add `is_active` and `removed_at` columns in this service's migration
   (recommended; schema addition needs approval, AGENTS.md section 5.1); (b) hard delete
   (contradicts MI-07).
2. **Confirm** that Notification does not check target existence with Core (decision 4).
3. **Confirm** idempotent create for duplicates (decision 5).
4. **Is `PUT` to change a subscription what "alterar" means**, or is delete + create enough?
5. **Confirm** Web App → Notification REST (decision 8), and record it in AGENTS.md /
   architecture.md.

## Exit Criteria

All four acceptance criteria of #30 are covered by automated tests; the OpenAPI contract matches
the implementation.

## Decisions (2026-12-06, Sofia)

1. **Removal:** option (a). Notification's migration adds `is_active` and `removed_at` to
   `subscriptions` (schema addition approved); removed rows are kept and stop matching (MI-07).
2. **Target existence:** confirmed. Only the UUID format is checked; no call to Core.
3. **Duplicates:** confirmed. Creating an existing active subscription returns it with 200.
4. **Change:** confirmed. `PUT /api/subscriptions/{id}` replaces the target.
5. **Web App → Notification REST:** confirmed. To be recorded in `docs/architecture.md`
   (open question 2) and AGENTS.md section 3.2.

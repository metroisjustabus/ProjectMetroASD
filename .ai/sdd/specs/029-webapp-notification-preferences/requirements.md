# Requirements

| ID | Requirement | Source |
|---|---|---|
| NP-01 | Core routes `GET/POST /api/notification/subscriptions`, `DELETE /api/notification/subscriptions/{id}`, `GET/PUT /api/notification/preferences`: passenger session only (403 staff, 401 guest), CSRF/Origin on writes, user id only from the session (never from the body). | FR18, FR19, AGENTS.md §6 |
| NP-02 | Core → Notification uses `NOTIFICATION_URL`, the service JWT (same claims as Ticketing), a 4 s timeout and one retry; 5xx/timeout/unset URL → `503 notification_unavailable`. | NFR2, AGENTS.md §3.2 |
| NP-03 | "Alerts" page (passenger only): list of followed targets with names (line code/name, stop name, trip line + departure), "Unfollow", add a line or a stop from selects. | FR18, AM-13 |
| NP-04 | Preferences: delays, cancellations, diversions (checkboxes) saved together; the channel is kept as returned by Notification. | FR19 |
| NP-05 | "Follow line" on the Lines page and "Follow this trip" on trip tracking (passenger only); a second follow of the same target does not duplicate (Notification answers 200). | FR18, NFR3 |
| NP-06 | Notification down → the page shows a recoverable message with "Try again"; Lines, trips and tickets keep working. | NFR1, NFR2 |
| NP-07 | Changes persist after reload (data always read back from the API). | #83 |
| NP-08 | Tests: Core proxy (auth, CSRF, forward, 503) and WebApp (list, follow, unfollow, preferences, unavailable). | NFR8 |
| NP-09 | Unfollowing is safe to repeat: if the removal worked but its answer was lost, the `404 not_found` of the retry is shown as success, not as an error. | Review of PR #102, NFR3 |

Out of scope: the notification inbox (#62).

# Requirements — Passenger notifications in the WebApp

| ID | Requirement | Source |
|---|---|---|
| PN-01 | A signed-in passenger sees only their own notifications (user id from the session; staff and guests get 403/401). | FR20, AGENTS.md §6 |
| PN-02 | Each notification shows its type (title, e.g. "Trip delayed"), the message and the date/time in Europe/Lisbon, newest first. | FR20, MI-09 |
| PN-03 | The list shows loading, empty ("No notices yet") and error states; an error never hides the rest of the Alerts page and offers "Try again". | NFR1, #62 |
| PN-04 | The design follows `design/` (tokens, Parkinsans, cards); states carry text, not colour only. | AGENTS.md §9.6 |
| PN-05 | A test proves that a notification generated for the passenger appears in the WebApp (unit with a stubbed API, plus a manual end-to-end check on the local stack). | #62 |

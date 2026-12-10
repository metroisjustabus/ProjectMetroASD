# Issue #62 — Passenger notifications in the Web App (FR20; FR9 waits for IN-01)

**Spec:** `.ai/sdd/specs/015-webapp-passenger-notifications/` · **Log:** LOG-076 (renumerado de LOG-038) e LOG-075 · **Branch:** `feature/M3-webapp-notifications`

## What the issue asked for

A notifications area in the Web App where a logged-in passenger sees only their own notices about
delays, cancellations and diversions, with the type, the information and the date. It needs
loading, empty and error states, must follow the common design (#48), and a test must show that a
notification generated for the passenger appears in the Web App.

## What was done

- **API:** `GET /api/notifications` now returns `type` (`DELAY`, `CANCELLATION`, `DIVERSION`,
  `RESOLVED`), taken from `deduplication_key`, so no migration. The contract is updated.
- **Web App:**
  - new "Notifications" tab, page in `web/src/pages/passenger/Notifications.jsx`;
  - each notification shows a type label (Delay, Cancellation, Diversion, Resolved), the title,
    the message and the date in Lisbon time;
  - states: loading, empty, service unavailable (with "Try again") and not logged in;
    "Refresh" reloads the list;
  - in English, as MI-09 says (team decision, 2026-12-08);
  - styles follow `design/` (Parkinsans, navy/yellow, 16 px cards, pill buttons, state colours
    always with text), only on this page.
- **Client:** `web/src/api/notification.js` sends only the JWT (the server picks the user), with a
  5 s timeout; network errors, 5xx and non-JSON answers show "unavailable".
- **Development access:** Vite proxies `/notification` to `localhost:8082`
  (`NOTIFICATION_PROXY_TARGET` to change it; `VITE_NOTIFICATION_URL` for the client).
- **Tests:** 15 new web tests (39 in total), including the issue's "a notification for the
  passenger appears" test; Go tests for `type`. Checked by hand with compose + Vite: event
  published → notification visible through the proxy.

## What the team needs to know

- **Language (MI-09):** the team confirmed English for everything (2026-12-08). The new tab is in
  English; the other tabs ("Início", "Bilhetes", "Carteira") stay Portuguese until João Canais
  translates his pages. The event examples in `contracts/events/examples/` have a Portuguese
  `description`, which is appended to the English message; whoever publishes the events (Rafa)
  should write descriptions in English.
- **No events, no notifications:** the page is empty until Core publishes disruption events (Rafa).
- **Login (task 15) is missing:** to try the page, put a passenger token in `localStorage` under
  `metro.token`.
- **AGENTS.md §3.2** mentions Web App → Notification for subscriptions and preferences only; this
  page also reads notifications (part of the team confirmation asked in PR #59).
- **Production:** Notification is not reachable from the deployed Web App yet (deploy task).

# Web App: Passenger Notifications

## Source

- GitHub issue: #62 ([WebApp][FR9][FR20] Mostrar notificações ao passageiro), opened by Rafasta236
- Plano_Tarefas task ID: none yet (new issue, M3 - WebApp)
- Requirements: FR20; FR9 deferred (IN-01); MI-09; NFR1; AGENTS.md §3.2, §6, §9.6
- Owner: Sofia
- Priority: High (needed for the demo, task 34)

## Problem

The Notification service stores the notifications for affected passengers (spec 013) and serves
them on `GET /api/notifications`, but the Web App has no page for them. A passenger can only see
them with curl or Postman.

## Intended Outcome (issue #62 acceptance criteria)

1. A logged-in passenger opens the notifications area and sees only their own notifications.
2. Each notification shows the type of occurrence, the relevant information and the date.
3. The page has loading, empty and error states and follows the common visual guide (#48,
   `design/`).
4. A test confirms that a notification generated for the passenger appears in the Web App.

## Candidate Scope

- A "Notifications" page in the Web App with a client for `GET /api/notifications`.
- A `type` field in the API response, so the page does not guess the type from the text.
- English texts, as MI-09 says (single language).
- A Vite proxy so the Web App reaches Notification in development.

## Non-goals

- FR9 (ticket notifications): blocked by IN-01; Notification creates none yet.
- Marking notifications as read, automatic refresh, push.
- Subscriptions and preferences pages (FR18, FR19): not asked by #62.
- Restyling the app shell or the ticket pages to the design.
- Reaching Notification in the deployed environment (deploy task).

## Dependencies

- `GET /api/notifications` from spec 013 (PR #60), not merged yet: this branch is stacked on
  `feature/M3-notification-fault-tolerance` (PR #61), with `develop` merged in for the design
  (PR #64).
- Login (task 15) does not exist yet: tests and manual checks use a hand-made token, as in
  spec 006.

# Requirements - Web App: Passenger Notifications

## Traceability

- GitHub issue: #62
- FR20 (FR9 deferred, IN-01), MI-09, NFR1, NFR8; AGENTS.md §3.2, §6, §9.6; spec 013 (MAT-06)

## Functional Requirements

### WN-01 - Type in the API (D1)
- Every item of `GET /api/notifications` has `type`: `DELAY`, `CANCELLATION`, `DIVERSION` or
  `RESOLVED`, equal to the type in its `deduplication_key`.
- The contract `contracts/openapi/notification.yaml` lists `type` as required with that enum.

### WN-02 - Language (D2, MI-09)
- The page is in English, like the notification titles and messages from spec 013, which do not
  change (team decision, 2026-12-08: single language English, as MI-09 says).

### WN-03 - Notifications page (FR20)
- A "Notifications" tab opens the page.
- A logged-in passenger sees their notifications, newest first, as returned by the API.
- Each item shows a type label (Delay, Cancellation, Diversion, Resolved), the title, the
  message and the creation date in Europe/Lisbon (MI-09), formatted `DD/MM/YYYY, HH:MM`.
- The type label always has text; colour only supports it (AGENTS.md §9.6).

### WN-04 - States
- Not logged in as passenger (no token, expired token or other role): "Log in as a passenger to
  see your notifications." and no request is sent.
- Loading: "Loading notifications…".
- Empty: "You have no notifications yet."
- Notification service unavailable (network error, timeout, 5xx or non-JSON answer):
  "Notifications are temporarily unavailable. The rest of the app keeps working." with "Try
  again" (NFR1).
- 401/403 from the API: the not-logged-in message.
- A "Refresh" button reloads the list.

### WN-05 - Only own notifications (AGENTS.md §6)
- The client sends the JWT; it never sends a user id. Filtering is done by the server.

### WN-06 - Design (AGENTS.md §9.6)
- The page uses only the `design/` tokens: Parkinsans, navy/yellow, surface and outline colours,
  16 px card corners, pill buttons, state colours with text. No line colours.

### WN-07 - Dev access (P4)
- In development the Web App reaches Notification through `/notification` (Vite proxy).

### WN-08 - Tests (NFR8)
- Go: `type` in the API and the domain.
- Web: client (auth header, unavailable cases, 401/403); page (a notification from the API
  appears with label, title, message and Lisbon date; empty; loading; unavailable + retry; not
  logged in sends no request; refresh).

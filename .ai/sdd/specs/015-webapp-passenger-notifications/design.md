# Design - Web App: Passenger Notifications

## Backend (services/notification)

- `internal/domain/notification.go`: `Notification.Type()` returns the last `:`-part of
  `DeduplicationKey` (WN-01).
- `internal/api/notifications.go`: the JSON item gains `"type"`.
- `contracts/openapi/notification.yaml`: `Notification.type` (required, enum).
- Titles and messages stay as in spec 013 (English, WN-02). No migration and no change to stored
  columns.

## Web (web/)

| File | Change |
|---|---|
| `src/api/notification.js` | `listMyNotifications()`: `GET {NOTIFICATION_URL}/api/notifications` with `Authorization: Bearer`, 5 s timeout over the whole exchange, `ServiceUnavailableError` for network error, timeout, 5xx or non-JSON, `ApiError` for 4xx. Same shape as `api/ticketing.js`. `NOTIFICATION_URL = import.meta.env.VITE_NOTIFICATION_URL ?? "/notification"`. |
| `src/pages/passenger/Notifications.jsx` | Page with the WN-04 states, the list and the "Refresh" button. Uses `isPassenger()`. Date formatted in the page with `Intl.DateTimeFormat("en-GB", { timeZone: "Europe/Lisbon" })` (the shared `format.js` is `pt-PT` and belongs to the ticket pages). Same loading pattern as `TicketWallet.jsx`. |
| `src/pages/passenger/Notifications.css` | Styles scoped under `.notifications` (below). |
| `src/components/NotificationUnavailable.jsx` | The unavailable notice of WN-04 with "Try again". |
| `src/pages/passenger/index.js` | Export the page. |
| `src/App.jsx` | `{ id: "notifications", label: "Notifications" }` in `PAGES`. |
| `vite.config.js` | Proxy `/notification` → `NOTIFICATION_PROXY_TARGET` or `http://localhost:8082`, rewrite removing `/notification`. |
| `index.html` | Parkinsans link (P5). |

The ticketing client is not refactored into a shared helper (stay in scope); the duplicated
request code is small.

### Page structure

```
<section class="notifications" aria-labelledby="notif-title">
  <header> <h2 id="notif-title">Notifications</h2> <button class="notif-btn">Refresh</button> </header>
  <ul class="notif-list">
    <li class="notif-card">
      <span class="notif-type notif-type--warn">Delay</span>
      <h3>Trip delayed</h3>
      <p>The 08:30 trip on 2026-12-11 is running 10 minutes late.</p>
      <time datetime="2026-12-11T08:21:00Z">11/12/2026, 08:21</time>
    </li>
  </ul>
</section>
```

### Styles (design/ tokens only)

- Font `Parkinsans, sans-serif`: title 600, text 400, button 500; text 16 px; page title ≤ 36 px.
- Card: `#FFFFFF` on page `#F7F6F2`, border `1px solid #E6E3EC`, radius 16 px; text `#191428`;
  date `#625D72`.
- Button: pill, `1.5px solid #191428`; main action yellow `#FAC85A` with navy text.
- Type label (text always present): Delay and Diversion → warning `#9A5700`; Cancellation → error
  `#B3261E`; Resolved → ok `#137A43`; shown as coloured text with a left bar in the same colour, on
  white (contrast from `design/README.md`).
- An unknown `type` shows "Notice" in navy (forward compatible).

## Tests

- Go: `go test -race` for Notification; gofmt and vet.
- Web: Vitest + Testing Library with mocked `fetch` and `fakeToken` (as spec 006):
  `api/notification.test.js` and `pages/passenger/Notifications.test.jsx`. The main test returns
  the contract example and checks the label, title, message and Lisbon date appear (issue #62
  criterion 4). `npm run lint`, `npm test`, `npm run build`.
- Manual (evidence): compose stack + `npm run dev`; subscribe a token's user to the example line,
  publish the `TripDelayed` example, read it through `/notification`.

# Tasks - Web App: Ticket Store and Wallet

Branch: `feature/M3-webapp-ticket-store` (after spec 003) · Issue #27

## Task Checklist

- [x] **T1 - Test setup** — Vitest, Testing Library, jsdom (dev); `npm test` script (WS-06).
- [x] **T2 - API client** — `ticketing.js`, `auth.js`, timeout and `ServiceUnavailableError` (WS-01, WS-05).
- [x] **T3 - Store page + `usePurchase`** — key reuse, button disabled in flight (WS-02, WS-03).
- [x] **T4 - Wallet page** — Ativos / Expirados, Lisbon time, journeys (WS-04).
- [x] **T5 - Unavailable state and navigation** (WS-05).
- [x] **T6 - CI** — `npm test` in the quality job.
- [x] **T7 - Manual check** — screenshots against a running Ticketing service.
  - Done by the agent without a browser: Ticketing (task 22) + Vite dev server, purchase twice with the same key through `/ticketing` → 201 then 200, wallet with 1 ticket.
  - 2026-12-09, Chrome (Playwright) on the local HTTPS stack, demo passenger: screenshots in `evidence/` (see below).

## Issue #27 acceptance evidence (2026-12-09)

Implemented in PR #53 (merged into `develop`); the issue stayed open because a merge into `develop`
does not close issues. Re-checked on `develop` @ `cc4f9aa`: `npm run lint`, `npm test` and `npm run build` pass.

| Acceptance criterion | Evidence |
|---|---|
| The passenger can see the available ticket types. | `TicketStore.test.jsx` "lists prices in euros and unlimited journeys (WS-02)"; `evidence/ws-store.png` (T1–T4 with prices) |
| The purchase flow shows a confirmation or an error. | `TicketStore.test.jsx` "buys once on a double click (WS-03)", "shows the unavailable message…" (two tests); Chrome: "Ticket purchased: Single Ticket. View in wallet" (`ws-bought.png`); Ticketing stopped → "Tickets are temporarily unavailable." with "Try again" (`ws-down.png`) |
| The wallet separates active and expired tickets. | `TicketWallet.test.jsx` "splits active and expired tickets and shows Lisbon times"; `ws-wallet.png` (Active / Expired sections) |
| The state shown matches the data returned by the backend. | Chrome: wallet counts compared with `GET /api/ticketing/tickets/me` in the same session: UI `{active: 9, expired: 2}` = backend `{active: 9, expired: 2}` |

## Completion Criteria

Lint, tests and build green; PR with `Closes #27`; AI log; `.status` → `implementation:done`.

## Approval

Approved by João Canais on 2026-12-03 ("Aprovo as 5").

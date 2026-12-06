# Design - Web App: Ticket Store and Wallet

## Traceability

| Requirement | Design element |
|---|---|
| WS-01 | `web/src/api/ticketing.js` |
| WS-02, WS-03 | `web/src/pages/passenger/TicketStore.jsx`, `usePurchase` hook |
| WS-04 | `web/src/pages/passenger/TicketWallet.jsx` |
| WS-05 | `TicketingUnavailable` component, error type `ServiceUnavailableError` |
| WS-06 | Vitest + Testing Library tests next to the components |

## Components And Interfaces

- `ticketing.js`: `listTicketTypes()`, `purchaseTicket(typeId, idempotencyKey)`, `listMyTickets()`.
  `fetch` with `AbortController` (5 s); network error, timeout or 5xx → `ServiceUnavailableError`.
- Token from `web/src/auth.js` (`getToken()`), a small helper task 15 will replace/fill.
- `usePurchase`: keeps `{typeId, key}` in a ref; same type retried → same key
  (`crypto.randomUUID()` created once per attempt); success → key cleared.
- Dates: `Intl.DateTimeFormat('pt-PT', {timeZone: 'Europe/Lisbon'})`; money:
  `Intl.NumberFormat('pt-PT', {style:'currency', currency:'EUR'})` on `price_cents / 100`.
- Navigation: simple state switch in `App.jsx` (no router dependency).

## Data

None stored by the web app.

## Failure Handling

Ticketing down → store and wallet show the unavailable message; other pages unaffected (NFR1).

## Dependencies (to justify in the PR)

`vitest`, `@testing-library/react`, `@testing-library/jest-dom`, `jsdom` (dev only, D17).

## Files Expected To Change

`web/src/api/ticketing.js`, `web/src/auth.js`, `web/src/pages/passenger/*`, `web/src/App.jsx`,
`web/package.json`, `web/package-lock.json`, `web/vite.config.js` (test config),
`.github/workflows/ci-docker.yml` (`npm test`).

## Validation

Tests: key reused on retry and cleared after success; unavailable message on timeout; prices
and dates formatted. Manual run against the Ticketing service with screenshots.

## Approval

Approved by João Canais on 2026-12-03, including the extra tables/columns and dependencies listed.

## Changes After Review (PR #53) — awaiting human approval

The PR #53 review (Rafasta236, 2026-12-05, changes requested) found three gaps. Fixes on
`feature/M3-webapp-ticket-store`:

1. **Key kept after leaving the store (WS-03, NFR3).** The pending attempt
   (`{userId, typeId, key}`) is saved in `sessionStorage` under `metro.pendingPurchase`, not
   only in a ref, and is removed after a success. Coming back to the store (or reloading the
   tab) after an error retries with the same key. It is ignored for another user.
2. **Non-JSON success → unavailable (WS-05).** A `2xx` whose body is not JSON (the current
   deploy answers `200` with HTML for `/ticketing/...`) raises `ServiceUnavailableError`, so the
   store shows «Bilhetes temporariamente indisponíveis» instead of staying on «A carregar
   bilhetes…». Routing `/ticketing` in the deploy stays with the deploy task.
3. **Timeout covers the body (WS-01).** The 5 s timer is cleared only after the body is read.

Tests: 4 new (`usePurchase.test.js`, `ticketing.test.js` ×2, `TicketStore.test.jsx`); all 4
fail against the previous code.

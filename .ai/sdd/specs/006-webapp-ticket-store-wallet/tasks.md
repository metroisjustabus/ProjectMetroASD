# Tasks - Web App: Ticket Store and Wallet

Branch: `feature/M3-webapp-ticket-store` (after spec 003) · Issue #27

## Task Checklist

- [x] **T1 - Test setup** — Vitest, Testing Library, jsdom (dev); `npm test` script (WS-06).
- [x] **T2 - API client** — `ticketing.js`, `auth.js`, timeout and `ServiceUnavailableError` (WS-01, WS-05).
- [x] **T3 - Store page + `usePurchase`** — key reuse, button disabled in flight (WS-02, WS-03).
- [x] **T4 - Wallet page** — Ativos / Expirados, Lisbon time, journeys (WS-04).
- [x] **T5 - Unavailable state and navigation** (WS-05).
- [x] **T6 - CI** — `npm test` in the quality job.
- [ ] **T7 - Manual check** — screenshots against a running Ticketing service.
  - Done by the agent without a browser: Ticketing (task 22) + Vite dev server, purchase twice with the same key through `/ticketing` → 201 then 200, wallet with 1 ticket. **Screenshots still to be taken by the member.**

## Completion Criteria

Lint, tests and build green; PR with `Closes #27`; AI log; `.status` → `implementation:done`.

## Approval

Approved by João Canais on 2026-12-03 ("Aprovo as 5").

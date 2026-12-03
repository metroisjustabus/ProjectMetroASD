# Web App: Ticket Store and Wallet

## Source

- Task plan ID: 18 (`docs/planning/Plano_Tarefas.md`)
- Issue: #27 — [Task 17][FR10][FR11] Criar loja e carteira de bilhetes
- Milestone: M3
- Requirements: FR10, FR11, FR12 (display), NFR1, NFR3
- Owner: João Canais
- Priority: Alta
- Depends on: spec 003 (Ticketing API), task 15 (login, Rafa)

## Problem

Passengers have no UI to buy tickets or see the tickets they own.

## Intended Outcome

- **Store** page: lists ticket types (name, price in €, validity, journeys) and lets a logged-in
  passenger buy one. The page generates one `Idempotency-Key` per purchase attempt and reuses it
  on retry, so a double click or a network retry never buys twice (NFR3).
- **Wallet** page: the passenger's tickets, split into Active / Expired, with remaining validity
  (in `Europe/Lisbon`, MI-09) and remaining journeys (FR11).
- If Ticketing is down, these pages show "feature unavailable" and the rest of the app keeps
  working (NFR1).

## Candidate Scope

- `web/src/api/ticketing.js` client.
- `web/src/pages/passenger/` store and wallet pages.
- Lint clean (`npm run lint`).

## Non-goals

- Login page and token storage (task 15, Rafa) — this spec only reads the token it provides.
- Staff pages (task 19).

## Open Questions For Planning

See D16–D17 in `plan.md`.

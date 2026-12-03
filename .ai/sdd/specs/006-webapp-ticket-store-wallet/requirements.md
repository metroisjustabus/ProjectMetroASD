# Requirements - Web App: Ticket Store and Wallet

## Traceability

| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| WS-01 Ticketing API client | NFR4 | D16 |
| WS-02 Store | FR10 | — |
| WS-03 Idempotent purchase from the UI | NFR3 | — |
| WS-04 Wallet | FR11, FR12, MI-09 | — |
| WS-05 Service unavailable | NFR1 | — |
| WS-06 Tests | NFR8 | D17 |

## Functional Requirements

### WS-01 - Ticketing API client

- `web/src/api/ticketing.js` uses base URL `VITE_TICKETING_URL`, sends the JWT from the auth
  helper, and times out requests after 5 s.

### WS-02 - Store

- Lists the ticket types: name, price formatted in € from cents, validity, journeys
  ("Ilimitado" when `NULL`), conditions.
- "Comprar" is enabled only for a logged-in passenger; otherwise the page asks to log in.

### WS-03 - Idempotent purchase from the UI

- One `Idempotency-Key` (UUID) per purchase attempt, reused on retries of the same attempt and
  cleared after success. The button is disabled while the request is in flight.
- Acceptance: double click and a retried request produce one ticket.

### WS-04 - Wallet

- Shows the passenger's tickets in two groups, Ativos / Expirados; each with type, purchase
  time and `valid_until` in `Europe/Lisbon`, remaining time and remaining journeys.

### WS-05 - Service unavailable

- If Ticketing does not answer (timeout, network error, 5xx), the store and wallet show
  "Bilhetes temporariamente indisponíveis" and the rest of the app keeps working.

### WS-06 - Tests

- Vitest + Testing Library (D17) cover WS-03 key reuse and WS-05; `npm run lint`, `npm test`
  and `npm run build` run in CI.

## Non-functional Constraints

No other new dependencies. Lint clean.

## Evidence Requirements

Test output, screenshots of store and wallet against a running service, CI run, PR, AI log entry.

## Approval

Approved by João Canais on 2026-12-03.

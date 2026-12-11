# Tasks

- [x] T1 - Core: attempts left and `retry_after_seconds` (D2, D3), with Go tests (LA-01, LA-02, LA-03, LA-05)
- [x] T2 - Contract: optional fields in `Error` (D5)
- [x] T3 - WebApp: message with the attempts left, countdown and disabled button (D4), with tests (LA-01, LA-04)
- [x] T4 - Check on the local stack in the browser, Go and WebApp tests, lint and build (LA-06)
- [x] T5 - `docs/AI_LOGS.md` entry

## Approval

João Canais approved the spec on 2026-12-11 (D1-D5), keeping the fixed 15-minute window: the countdown shows the real time left, up to 15 minutes.

## Evidence (2026-12-11, local stack)

| Check | Result |
|---|---|
| Go tests (`TestAuthValidationAndLimits`): attempts_left 4→0, `retry_after_seconds` on the last 401 and on the 429, equal to `Retry-After`, known and unknown emails identical | Pass |
| WebApp lint, 191 tests (3 new in `AuthPanel.test.jsx`), build | Pass |
| Browser, six wrong passwords for one email | "4 attempts left…", then 3, 2, "1 attempt left…"; the 5th shows "Try again in 14:57" and the button is disabled; 2 s later "14:55". [Attempts left](evidence/attempts-left.png), [countdown](evidence/blocked-countdown.png) |

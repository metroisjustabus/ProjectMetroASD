# Plan

| ID | Decision |
|---|---|
| D1 | The limits stay as they are: 5 attempts per email and 30 per client IP, in a 15-minute window. Only what the client is told changes. |
| D2 | The Core adds `attempts_left` to the `401 invalid_credentials` login response: the smaller of the email and IP attempts left. The counter is per email whether or not the account exists, so this does not reveal accounts. |
| D3 | Every `429 rate_limited` response, and the 401 that uses the last attempt, adds `retry_after_seconds`. This is the same value as the existing `Retry-After` header, but the WebApp reads JSON bodies, not headers. |
| D4 | The WebApp shows the attempts left in the error message, and a `mm:ss` countdown while blocked. The Sign in button stays disabled until the countdown ends. Changing the email address clears the block on screen, because the email limit is per address. |
| D5 | Additive contract change in `contracts/openapi/core.yaml`: optional `attempts_left` and `retry_after_seconds` in `Error`. |

# Requirements

| ID | Observable result |
|---|---|
| LA-01 | After a failed sign-in, the response has `attempts_left`, and the page says "N attempts left before sign-in is blocked for up to 15 minutes". |
| LA-02 | The response for a known and an unknown email address is identical (no account enumeration). |
| LA-03 | When the last attempt is used, or sign-in is blocked (429), the response has `retry_after_seconds` (≥ 1 and ≤ 900), matching `Retry-After`. |
| LA-04 | While blocked, the page shows a countdown (`mm:ss`) and the Sign in button is disabled. When the countdown reaches zero, the button is enabled and the page says the person can try again. |
| LA-05 | The limits themselves do not change (5 per email, 30 per IP, 15 minutes). |
| LA-06 | Go and WebApp tests cover LA-01 to LA-04. The visual design follows `design/` (no new colours or fonts). |

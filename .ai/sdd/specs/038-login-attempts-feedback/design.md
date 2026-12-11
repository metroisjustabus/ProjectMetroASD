# Design

## Core (`services/core/internal/api`)

- `authLimiter.allow` also returns how many attempts are left in the bucket.
- `withinLimit` returns the attempts left, and adds `retry_after_seconds` to the body of a 429.
- `login` keeps the attempts left from `login-ip` and `login-email`. `loginDenied` writes `{error, message, attempts_left}`, and adds `retry_after_seconds` when `attempts_left` is 0.

## WebApp

- `ApiError` keeps the response body as `details` (`web/src/api/core.js`).
- `AuthPanel.jsx`:
  - the message for `invalid_credentials` includes the attempts left;
  - `rate_limited`, or 0 attempts left, starts a block that ends at now + `retry_after_seconds`;
  - a one-second timer shows the time left as `<time>` inside a `role="status"` paragraph;
  - the Sign in button stays disabled while blocked;
  - editing the email address ends the block on screen.
- No new styles: it uses the existing alert and status paragraphs.

## Contract

`Error` gets the optional `attempts_left` (integer ≥ 0) and `retry_after_seconds` (integer ≥ 1).

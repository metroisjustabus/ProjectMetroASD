# Idea - Login attempts left and lockout timer

Requested by João Canais on 2026-12-11.

## Problem

The Core already limits sign-in attempts (spec 010 and spec 031): 5 per email address and 30 per client IP within a 15-minute window. The person signing in only finds out when they are already blocked, and then sees "Too many attempts. Please try again later." without knowing for how long.

## Expected outcome

- After a failed sign-in, the page says how many attempts are left before sign-in is blocked.
- When sign-in is blocked, the page shows a visible countdown until the block ends (at most 15 minutes), and the Sign in button stays disabled until then.

## Traceability

FR1 (accounts and sign-in), NFR6 (security), spec 010 and spec 031 (SEC-01, login limits). No issue yet.

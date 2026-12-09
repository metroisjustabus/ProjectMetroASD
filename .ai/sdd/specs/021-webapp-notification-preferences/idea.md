# Idea — Subscriptions and notification preferences in the WebApp (spec 021)

Issue #83 · FR18, FR19, NFR1, NFR2. Notification already offers subscriptions and preferences
(spec 012-m3) with a Bearer JWT. The WebApp keeps its session in a Core cookie, so it cannot call
Notification directly without exposing a token.

# Plan

- Branch `feature/M3-webapp-shell-https` from `develop` (after #72 and #73).
- HTTPS: put a TLS-terminating reverse proxy in front of the Core in the Docker stacks, as
  `docs/authentication.md` already asks ("terminate HTTPS at the WebApp origin and route `/api` to
  the Core"). The Core code is not changed: cookies stay `Secure` and the origin stays HTTPS.
- Frontend: rebuild the app shell (navbar, home hero, footer) and the ticket card style from
  `design/index.html`, reusing the existing pages and routes. No new routes, no new API calls.

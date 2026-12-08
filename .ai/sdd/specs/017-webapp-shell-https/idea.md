# Idea - WebApp shell from the design and HTTPS for login

Two gaps left after PR #73 (login, issue #20):

1. **Login needs HTTPS.** The Core only accepts an `https://` `AUTH_WEB_ORIGIN` and sets `Secure`
   session cookies (FR1, NFR6). The local Docker stack and the dev VM serve the app on
   `http://…:5000`, so sign-in, the ticket store, the wallet and the Staff area cannot be used there.
2. **The WebApp shell does not follow the design yet** (`design/`, AGENTS.md rule 9.6). The home page
   is still the M1 placeholder ("Backend says…"), there is no hero, no footer, the navbar has no
   wordmark/"Buy ticket" button/mobile menu, and ticket cards do not use the ticket style.

## Out of scope (owned by other assigned tasks)

| Design section | Owner |
|---|---|
| Lines stop by stop, network map, live departures board (FR2–FR4) | #16 Rafa (PR #75) |
| Line status ribbon (disruptions, FR7/FR8) | #22 Rafa (PR #74) |
| Passenger notifications (FR9/FR20) | #62 Sofia |
| Journey planner card in the hero | no requirement in `docs/requirements.md`, not built |

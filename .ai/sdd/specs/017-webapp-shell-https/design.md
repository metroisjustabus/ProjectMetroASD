# Design

## HTTPS (SH-01..03)

- New service `https` (image `caddy:2-alpine`) in `deploy/docker-compose.local.yml` and
  `deploy/docker-compose.dev.yml`, config in `deploy/Caddyfile`:
  `{$PUBLIC_HOST}:8443 { tls internal; reverse_proxy core:5000 }`, with `skip_install_trust`.
  Caddy's internal CA issues the certificate (also for an IP address), so no certificate files are
  committed. The browser shows a warning for the local CA the first time, which is accepted for dev
  and the demo. **New dependency (container image only), reason: Rafa's auth design requires an
  HTTPS origin and Caddy does it with one config line and no certificate management.**
- Core gets `AUTH_WEB_ORIGIN=https://${PUBLIC_HOST}:8443`, `JWT_SECRET`, `TICKETING_URL`,
  `DB_PATH` on a volume, and optional `APP_ENV`/`AUTH_STAFF_EMAIL`/`AUTH_STAFF_PASSWORD` for the
  Staff test account. Port 5000 stays published for HTTP consultation and `/health` (CI uses it).
- `deploy/.env.example` documents `PUBLIC_HOST`, `APP_ENV`, `AUTH_STAFF_*`.
- `docs/authentication.md` gets a "Run with Docker" section.
- Dev VM: `docker-compose.dev.yml` keeps the single app image (the full dev stack is task #12/#36);
  without Ticketing, login works and ticket pages show "Ticketing unavailable".
  `cd.yml` passes `PUBLIC_HOST`, `JWT_SECRET`, `AUTH_STAFF_*` from GitHub variables/secrets.

## Frontend (SH-04..08)

- `App.jsx`: new `SiteHeader`, `HomeHero`, `SiteFooter` components in `web/src/components/`.
  Same state and routes as today (page switch, `/trips/:id`, `#/staff/inspection`).
- CSS copied from the design tokens/classes into `App.css` (`.nav`, `.links`, `.hero`, `.scene`,
  `footer`, `.tk`). No new colours or fonts.

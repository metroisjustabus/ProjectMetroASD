# Plan — Full stack on the DEI dev VM

1. CI publishes three images on push to `develop`/`main`: Core + WebApp (as today), Ticketing and
   Notification, each tagged with the commit SHA and smoke-tested on `/health` before the push.
2. `deploy/docker-compose.dev.yml` runs the five containers of the local stack (RabbitMQ, Core,
   Ticketing, Notification, Caddy) from the published images, with one volume per service database.
3. `cd.yml` runs only on a runner labelled `dev` and passes the new settings.
4. Manual part (member): Docker, Tailscale and the runner (`--labels dev`) on the VM; GitHub
   `development` environment values.

Out of scope: production (`main`) deploy, rollback strategy, public DNS / real certificates.

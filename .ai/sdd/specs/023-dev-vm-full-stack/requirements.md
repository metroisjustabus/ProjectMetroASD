# Requirements — Full stack on the DEI dev VM

| ID | Requirement | Source |
|---|---|---|
| DV-01 | On push to `develop`/`main`, CI builds, smoke-tests (`/health`) and publishes the Ticketing and Notification images to GHCR with the commit SHA, as it already does for Core. A failed smoke test publishes nothing. | NFR5, NFR8 |
| DV-02 | The dev deploy runs Core + WebApp, Ticketing, Notification, RabbitMQ and Caddy (HTTPS 8443) with the images of that same SHA; each service keeps its own SQLite volume. | NFR4, NFR5 |
| DV-03 | The deploy job runs only on a self-hosted runner with the `dev` label. | colleague's instructions, CD-02 |
| DV-04 | The deploy waits for every container's health check and fails when one is not healthy in time (120 s, RabbitMQ needs ~20–30 s). | NFR7, CD-03 |
| DV-05 | No service waits for the broker or for another service to boot; with Ticketing or Notification down, consultation still works. | NFR1 |
| DV-06 | Only the HTTPS port (8443) and the Core HTTP port (5000, health/public reads) are published on the VM; RabbitMQ, Ticketing and Notification stay on the internal Docker network. | NFR6 |
| DV-07 | Secrets come from the `development` environment: `JWT_SECRET`, `AUTH_STAFF_EMAIL`, `AUTH_STAFF_PASSWORD` (existing) and `RABBITMQ_PASSWORD` (new); `PUBLIC_HOST` is the VM's Tailscale name. Nothing secret in the repository. | AGENTS.md §6 |
| DV-08 | (Amendment, 2026-12-09) Anyone can open the dev app by link, without Tailscale, with a publicly trusted certificate: Tailscale Funnel publishes `https://<vm>.ts.net` and forwards to a plain-HTTP Caddy entry on `127.0.0.1:8080`; that address is the sign-in origin (`PUBLIC_ORIGIN`). | member request, FR1, NFR6 |

# Idea — Full stack on the DEI dev VM

The DEI VM `metroisjustabus-dev.dei.uc.pt` (10.17.0.82) becomes the **development** environment.
Today the CD job runs on any self-hosted runner (no label) and deploys only the Core + WebApp image,
so on the server Tickets, Alerts and occupancy show "unavailable". Decisions by João Canais on
2026-12-09: this VM is **dev** (it replaces the teammate's machine as the dev target) and the deploy
carries the **whole app** (Core + WebApp, Ticketing, Notification, RabbitMQ). Access for the team is
through Tailscale, as the teammate already does (`PUBLIC_HOST` is a `*.ts.net` name).

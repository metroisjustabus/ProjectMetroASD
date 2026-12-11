# Production environment and deployment strategy

Issue [#36](https://github.com/metroisjustabus/ProjectMetroASD/issues/36) (DEPLOY, NFR5, NFR7). Draft
requested by João Canais on 2026-12-11; the issue is assigned to layonxd.

The app only runs on the dev VM. The delivery needs a production environment, with its own
configuration and secrets, a documented strategy, immutable versions and a rollback.

Today `deploy/docker-compose.prod.yml` is a placeholder and `deploy-prod` in `cd.yml` is commented
out. It would deploy over SSH and restart the containers in place.

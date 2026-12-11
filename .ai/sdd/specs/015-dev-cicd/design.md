# Desenho — CI seguido de deploy em Dev

- Em `ci-docker.yml`, o job `build-and-verify` mantém os seus pré-requisitos e publica a imagem do smoke test com `github.sha`. A tag `latest` só é publicada em pushes a `main`.
- O job `deploy-dev` tem `needs: build-and-verify` e chama `cd.yml` após sucesso em pushes a `develop`.
- O workflow `cd.yml` usa `workflow_call`. O job de Dev mantém o runner self-hosted e o ambiente `development`. O Compose exige `IMAGE_TAG` e usa-a para descarregar `ghcr.io/metroisjustabus/projectmetroasd`.
- O deploy espera pelo health check `/health` definido no Dockerfile, com `docker compose up --wait --wait-timeout 60`.

---
id: LOG-033
date: 2026-12-03 a 2026-12-06
member: Sofia Saraiva
phase: DevOps / CI
task: Issue #17 (Tarefa 2, NFR8) - CI para todos os serviços Go e build reproduzível (spec 010)
tool: Claude Code (Opus 5.5)
autonomy: 70%
human_minutes: 45
pull_requests: []
---

# CI para todos os serviços Go e build reproduzível

A mesma conversa cobriu as issues #17, #31, #30, #28 e #32 (LOG-033 a LOG-037). Este ficheiro
inclui também o planeamento inicial das cinco issues.

## Prompts (texto integral do membro)

1. > i have some issues i need to do, however the repo is still very underdeveloped which means we will have to do some things practically blind. help me work through what i need to do for each, the order on which i should do them etc
2. > i forgot to send them, here they go:

   (colou o texto das issues #17, #30, #32 e #28)
3. > isnt the RabbitMQ my task? isnt it in the issue with task number 25?
4. > i forgot to paste it then:

   (colou o texto da issue #31)
5. > explain each one, what im meant to build, how it correlates with the others, whats already there etc. assume i dont know anything so explain everything step by step
6. > develop is up to date, i fetched it
7. > first, briefly explain#17
8. > whats a lock file?
9. > ok, create a branch and start working on it
10. > each issue needs a spec?
11. > go ahead with the implementation, i read the files and agree
12. > explain this "Ask an admin to turn on required checks for develop and main. Until then a red check won't actually block merging. The check names to require are:"
13. > how do you know thats not turned on?
14. > go ahead
15. > is everything fully tested?
16. > dont push right now, commit and lets start working on the next issue

## Decisões humanas

- Ordem das issues: #17 → #31 → #30 → #28 → #32 (cada uma depende da anterior).
- Spec 010 lida e aprovada antes da implementação ("i read the files and agree").
- Quando a `develop` recebeu os PRs #50–#52 (Ticketing) a meio do trabalho: aprovou o merge da
  `develop` no ramo e a renumeração da spec 003 → 010 e do registo LOG-020 → LOG-033 (números já
  usados por outros membros).
- Não fazer push; commit local e passar à issue seguinte.

## O que o agente fez

- Explicou as cinco issues, o que já existia no repositório, as dependências entre elas e propôs
  a ordem.
- Escreveu a spec `010-m3-ci-all-services` (idea, plan, requirements, design, tasks).
- `.github/workflows/ci-docker.yml`: jobs em matriz sobre `core`, `ticketing` e `notification`
  (`quality-go`: gofmt e `go vet`; `quality-web`; `tests`: `go test -race`); `build-and-verify`
  depende de todos.
- `Dockerfile` da raiz: copia `web/package-lock.json` e usa `npm ci` (build reproduzível).
- `services/notification`: `main.go` mínimo com `GET /health`, teste e `go.mod`/`go.sum`, para o
  CI ter algo a verificar.
- Merge da `develop` atualizada (Ticketing): conflitos em `ci-docker.yml` e `AI_LOGS.md`
  resolvidos; os passos de ticketing copiados na `develop` foram substituídos pela matriz.
- Verificou pela API do GitHub que `develop` e `main` não têm branch protection.
- Validou em Docker (`golang:1.23`): gofmt, `go vet` e `go test -race` dos três serviços; build da
  imagem da raiz com `/health`, `/api/hello` e `/` a responder.

## Erros / problemas encontrados

- Colisão de numeração com trabalho de outros membros (spec 003, LOG-020): renumerado.
- `gofmt` acusava ficheiros sem problemas por causa de `core.autocrlf=true` (CRLF na cópia de
  trabalho); a verificação passou a ser feita sobre cópias com LF.
- Go não está instalado na máquina; toda a validação foi feita em contentores Docker.
- O ramo seguia `origin/develop` como upstream, o que podia levar a um push acidental para a
  `develop`; o upstream foi removido.
- Sem branch protection, um CI vermelho não bloqueia o merge: falta um admin exigir os checks.

## Evidência

- Commits `ceb7298` e `2232f67` no ramo `feature/M3-ci-all-services` (local, ainda sem push nem PR)
- Spec `.ai/sdd/specs/010-m3-ci-all-services/`

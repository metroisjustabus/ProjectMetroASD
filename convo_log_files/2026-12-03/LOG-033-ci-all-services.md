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
- Identificou que a issue do RabbitMQ (#31) também era sua, o que o agente não tinha visto porque
  essa issue não tinha sido colada.
- Corrigiu o agente: a `develop` já estava atualizada com a `main` (o lembrete do agente estava
  desatualizado).
- Spec 010 lida e aprovada antes da implementação ("i read the files and agree").
- Quando a `develop` recebeu os PRs #50–#52 (Ticketing) a meio do trabalho: aprovou o merge da
  `develop` no ramo e a renumeração da spec 003 → 010 e do registo LOG-020 → LOG-033 (números já
  usados por outros membros).
- Não fazer push; commit local e passar à issue seguinte.

## O que o agente fez

### Planeamento inicial das cinco issues (prompts 1–8)

- **Sem acesso às issues** (`gh` não instalado), pediu a lista e adiantou o estado do repositório:
  serviços só com esqueleto (`main.go` e `doc.go` vazios, sem migrações, base de dados nem
  broker); cada issue precisa de uma spec aprovada até `tasks:approved` antes de código (AGENTS.md
  §7); decisões da equipa em aberto (utilizadores seed, data da avaliação, tarifário).
- **Depois de colar #17, #30, #32 e #28**, explicou:
  - os números "Task N" das issues estão um abaixo dos IDs do Plano_Tarefas (#30 = tarefa 27,
    #28 = 28, #32 = 29) e a tarefa 26 do plano é a configuração do RabbitMQ, de que #28 e #32
    dependem;
  - as datas do plano já estavam ultrapassadas (entrega final a 11/12), por isso cada issue devia
    ficar pequena;
  - o que cada issue exigia (CI só verificava o Core; Dockerfile sem `package-lock.json`;
    contratos de eventos e OpenAPI do Notification ainda vazios; tabelas, testes e deduplicação
    necessários);
  - uma tabela de decisões em aberto: dono do RabbitMQ, formato do JWT, se a Web App pode chamar o
    Notification, como "remover" subscrições sem apagar (MI-07), preferências por omissão, IN-01
    para o FR9 e como registar entregas falhadas.
- **Depois de colar #31** (prompts 3–4): confirmou que o broker era da Sofia e fixou a ordem
  #17 → #31 → #30 → #28 → #32; analisou #31 critério a critério (compose local partido e da
  responsabilidade do Rodrigo, contratos dos eventos por escrever, cliente `amqp091-go` como nova
  dependência a justificar, uma cópia do código de publisher/consumer por serviço, limite entre
  #31 e #32).
- **Explicação desde o início** (prompt 5), para quem não conhece nada do projeto: arquitetura
  (Web App, Core, Ticketing, Notification e RabbitMQ, uma base de dados por serviço, REST vs
  eventos e porque as notificações são assíncronas) e conceitos (CI, Docker, módulos Go, Gin,
  vocabulário do RabbitMQ — exchange, fila, routing key, ack/nack, DLQ, persistência —, eventos e
  envelope, idempotência e deduplicação na base de dados, JWT, migrações e o fluxo SDD), seguido de
  cada issue em detalhe.
- **Com a `develop` atualizada** (prompt 6): retirou do âmbito da #17 o CI em PRs para a `main`
  (já feito no PR #45) e avisou que cada merge na `develop` passa a fazer deploy para dev.
- Explicou a #17 em resumo e o que é um lock file (`npm install` vs `npm ci`, prompts 7–8).

### Implementação da #17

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

- No início o agente repetiu um lembrete antigo ("a `develop` está atrás da `main`") que já não
  era verdade; a Sofia corrigiu e o lembrete foi apagado.
- No primeiro plano o agente não sabia que a #31 era da Sofia (a issue não tinha sido colada) e
  tratou o RabbitMQ como dependência externa até a Sofia o indicar.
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

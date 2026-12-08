# LOG-053 — Planeamento e implementação da API de leitura da rede

- **Data** — 2026-12-04 a 2026-12-08
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento, implementação e testes
- **Tarefa** — Issue #24, Task 19 no GitHub, spec 009
- **Ferramenta de IA** — ChatGPT Work / Codex
- **Autonomia** — 80% (estimativa do revisor humano)
- **Tempo humano** — 45–60 min (estimativa)

## Contexto

Iniciar a API pública de linhas, paragens e instâncias de viagem. A primeira prioridade é permitir que o Ticketing confirme uma viagem no Core.

## Resultado

- Na `develop` remota, commit `b589f71`, o Core ainda não expõe rotas da rede. A consulta de viagens por ID está proposta no contrato do PR #51.
- A spec 009 foi iniciada em `plan:draft` na pasta principal do projeto. O plano propõe começar pela rota de viagem por ID, definir as restantes consultas e validar a integração com Ticketing.
- A suite existente do Core passou com `go test -count=1 ./...` no commit `b589f71`.
- As questões de contrato passaram a suposições no plano. A rota por ID segue o `200`/`404` proposto pelo #51, porque o cliente interpreta outros `4xx` como indisponibilidade. Para a listagem de viagens, a proposta é uma data de serviço explícita e um filtro opcional por linha. Os horários serão alinhados com a interface da #16.
- Rafael aprovou o plano em 2026-12-04. A spec passou por `plan:approved` e avançou para `requirements:draft`.
- O rascunho definiu a consulta de uma viagem por ID, as consultas públicas da rede, os filtros de viagens por data e linha e os respetivos critérios de aceitação. Rafael aprovou os requisitos em 2026-12-04.
- A spec passou por `requirements:approved` e avançou para `design:draft`. O desenho documenta as rotas e os payloads, a base SQLite do Core, o seed repetível e o teste de integração com Ticketing. Rafael aprovou o desenho em 2026-12-04.
- A spec passou por `design:approved` e `tasks:draft`. Rafael aprovou as sete tarefas e autorizou a implementação em 2026-12-04. A spec passou por `tasks:approved` e `implementation:in-progress`.

## Implementação e validação

- O Codex preparou a spec, implementou e correu os testes. Rafael reviu o contrato e as alterações, aprovou as etapas e fez o commit e o push.
- As seis rotas públicas e o contrato OpenAPI foram implementados numa branch local `feature/M3-core-network-read`, num checkout separado a partir de `develop` em `b589f71`. A primeira rota confirma uma viagem persistida. As consultas restantes expõem linhas, paragens e viagens por data.
- O SQLite do Core tem migrações versionadas e um seed repetível. A verificação confirmou 4 linhas, 42 paragens e 444 templates. O horário inicial de sábado da L1 foi corrigido para 07:00 durante a validação do seed. As coordenadas e distâncias que faltam na fonte ficam a `NULL`.
- O Core passou `gofmt`, `go vet`, `go test -race -count=1 ./...` e compilou com `CGO_ENABLED=0`. O YAML do OpenAPI foi lido e as seis rotas e referências internas foram verificadas.
- O teste local com o cliente do PR #51 em `7a29768` confirmou `200` para uma viagem existente e `404` para um ID desconhecido no Core. O Ticketing devolveu, respetivamente, `201 ACCEPTED` e `422 trip_not_found`. A repetição da verificação usou bases novas para evitar reaproveitar chaves de compra do teste anterior.
- A spec passou para `implementation:done`. Rafael fez o commit da implementação e publicou a branch `feature/M3-core-network-read`.

## Acompanhamento do PR

- O [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56) foi aberto para `develop`. `quality`, `tests` e `build-and-verify` passaram no [CI em `87bd136`](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/47381973678).
- Em 2026-12-06, após o merge do #53 (`c84d2d4`), a branch foi atualizada localmente. O conflito no OpenAPI ficou resolvido com uma única rota de consulta de viagens por ID, compatível com o contrato do #51. O índice de IA preserva os registos de `develop` e inclui `LOG-053`.
- Na versão integrada passaram `gofmt`, `go vet`, `go test -race -count=1 ./...` e os builds do Core e do Ticketing. No Node 20 passaram o lint, os 24 testes e o build da WebApp. A validação do OpenAPI confirmou as seis rotas e as referências internas.
- Com os dois serviços a correr e bases de dados temporárias, o Core serviu a WebApp e a consulta de viagens respondeu `200` para um ID existente e `404` para um ID desconhecido. No Ticketing, a validação devolveu `201 ACCEPTED`, a repetição devolveu `200` com o mesmo resultado e a viagem desconhecida devolveu `422 trip_not_found`.
- A branch integrada foi publicada. A revisão de Sofia e a correção estão registadas abaixo.
- Na [revisão de 8 de dezembro](https://github.com/metroisjustabus/ProjectMetroASD/pull/56#issuecomment-7519611365), Sofia assinalou a rota partilhada com o #63 e os campos de partida e template em falta na listagem. Rafael autorizou a correção. `GET /api/trips` passou a devolver `departure_time` (`HH:mm:ss` em Lisboa) e `trip_template_id` a partir do SQLite. O novo teste detetou os campos ausentes antes da correção. Passaram o vet e o build do Core, os testes do Core e do Ticketing com deteção de corridas, a validação do OpenAPI e a leitura HTTP. O comentário sobre a rota partilhada foi tratado na última integração abaixo.

- Em 2026-12-08, passou o [CI da correção em `4e14773`](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48083900115). Ao sincronizar com `develop` em `388cea1`, preservámos os registos de IA dos dois ramos e os checksums de SQLite e RabbitMQ.
- Na integração local em `388cea1` passaram a formatação, o vet (incluindo os ficheiros com a tag `integration`), os testes com deteção de corridas e os builds de Core, Ticketing e Notification. Passaram o lint, os 24 testes e o build da WebApp. O ensaio HTTP confirmou o health check, a WebApp servida pelo Core, os novos campos na listagem e os estados 200/404 no detalhe. Os testes com RabbitMQ real ficam para o CI.

- A `develop` avançou entretanto para `263bf39` com o #63 integrado. Rafael aprovou usar SQLite para confirmar a existência da viagem e manter as nove paragens da demonstração quando essa instância já existe na base. O Core usa o handler do #63. Para outras viagens persistidas sem horários, devolve `stops: []` até à #26. Um ID ausente devolve 404, incluindo o ID de demonstração quando falta na base. O registo passou para LOG-053 porque a `develop` já usa LOG-032.

- Na nova base passaram o vet com e sem a tag `integration`, os testes com deteção de corridas e os builds dos três serviços. Passaram o lint, os 40 testes e o build da WebApp, além da validação das seis rotas do OpenAPI. No ensaio HTTP, o Core devolveu 200 para a viagem de demonstração com nove paragens, 200 com `stops: []` para outra viagem e 404 para um ID desconhecido. O Ticketing devolveu 201 `ACCEPTED` para a segunda viagem e 422 `trip_not_found` para o ID desconhecido. A execução com RabbitMQ real e o smoke test Docker desta versão ficam para o CI.

## Referências

- [commit `1364ce8`](https://github.com/metroisjustabus/ProjectMetroASD/commit/1364ce80d09b1368ae71386c1dc2edf2b64b041d)
- [Issue #24](https://github.com/metroisjustabus/ProjectMetroASD/issues/24)
- [PR #51](https://github.com/metroisjustabus/ProjectMetroASD/pull/51)
- [Plano da spec 009](../../.ai/sdd/specs/009-core-network-read/plan.md)
- [Requisitos da spec 009](../../.ai/sdd/specs/009-core-network-read/requirements.md)
- [Desenho da spec 009](../../.ai/sdd/specs/009-core-network-read/design.md)
- [Tarefas da spec 009](../../.ai/sdd/specs/009-core-network-read/tasks.md)

# Tarefas — API de leitura da rede no Core

- [Issue #24](https://github.com/metroisjustabus/ProjectMetroASD/issues/24) · Core Backend · FR2 e NFR4
- Branch proposta: `feature/M3-core-network-read`, a partir de `develop`.

## Ordem de implementação

`T1 → T2 → T3 → T4 → T5 → T6 → T7`. A primeira entrega verificável termina em T4, quando o Core já consegue confirmar uma viagem persistida. A issue fica completa depois de validar as restantes consultas e a integração com o Ticketing.

## Checklist

- [x] **T1 — Documentar o contrato OpenAPI** (RN-01, RN-02, RN-03, RN-05)
  - Preencher `contracts/openapi/core.yaml` com as seis rotas públicas, os filtros e os schemas de sucesso e erro do desenho.
  - Validar o ficheiro e confirmar que a rota por ID mantém o `200` com `id` e o `404` da proposta do PR #51. A integração dos PRs deve consolidar a definição desta rota numa única entrada.
- [x] **T2 — Abrir e migrar o SQLite do Core** (RN-04, RN-05)
  - Adicionar o driver SQLite compatível com Go 1.23. Criar as migrações versionadas das tabelas da rede e do calendário e ativar as chaves estrangeiras.
  - Ligar a base ao arranque do Core através de `DB_PATH`, preservando o router atual. Validar o arranque com uma base nova e a reabertura de uma base já migrada.
- [x] **T3 — Carregar os dados da rede e do calendário** (RN-04)
  - Carregar linhas, paragens, relações, tipos de dia, exceções e templates a partir do seed documentado. Gerar as instâncias na janela de `D−1` a `D+7` segundo o dia de serviço em `Europe/Lisbon`.
  - Executar o seed duas vezes para uma data fixa. Confirmar que os IDs se mantêm, as instâncias não se duplicam e as alterações a registos existentes são preservadas.
- [x] **T4 — Consultar uma viagem por ID** (RN-01, RN-05)
  - Ligar `GET /api/trips/{trip_instance_id}` à base do Core e devolver o ID da instância persistida.
  - Testar `200` com o ID esperado, `404` para um identificador sem correspondência e `500` se a leitura falhar. Confirmar que os erros da API são JSON.
- [x] **T5 — Consultar linhas e paragens** (RN-02)
  - Implementar as quatro rotas de linhas e paragens. A consulta de paragens por linha deve respeitar `sequence_order` e o detalhe de uma paragem deve incluir as linhas que a servem.
  - Testar a ordem das paragens, o detalhe, listas vazias e os recursos inexistentes.
- [x] **T6 — Listar viagens por data e linha** (RN-03)
  - Implementar a consulta de instâncias por `date` e pelo filtro opcional `line_id`. Validar a data de calendário e devolver os erros definidos no contrato.
  - Testar com instâncias de várias linhas e datas. Cobrir pedidos inválidos e consultas válidas sem resultados.
- [x] **T7 — Verificar o Core e a integração com Ticketing** (RN-01, RN-05)
  - Executar `gofmt`, `go vet` e `go test` no Core. Verificar `/health`, `/api/hello`, o fallback da WebApp e o `404` JSON para uma rota desconhecida da API.
  - Testar o cliente do PR #51 contra o Core com uma viagem do seed e um ID desconhecido. Registar o resultado dos testes e a evidência de CI quando estiver disponível.

## Critérios de conclusão

- As seis rotas públicas estão documentadas e verificadas pelos testes acima.
- O seed preserva os IDs existentes e a integração distingue uma viagem conhecida de uma desconhecida.
- A conclusão é associada à issue #24 no PR e registada em `docs/AI_LOGS.md` e `convo_log_files/`.
- O estado passa a `implementation:done` depois de concluídas e verificadas as tarefas.

## Evidência de implementação

- O Core passou `gofmt`, `go vet` e `go test -race -count=1 ./...`. O executável foi compilado com `CGO_ENABLED=0`.
- A verificação do seed confirmou 4 linhas, 42 paragens e 444 templates. As nove regras de frequência foram comparadas com a documentação do seed.
- O teste local com Core e Ticketing em processos separados confirmou `200` e `404` no Core. No Ticketing `7a29768`, uma viagem do seed permitiu uma validação `201 ACCEPTED` e um ID desconhecido devolveu `422 trip_not_found`.
- O PR e a execução de CI ficam por associar quando a branch for publicada.
- Revisão do #56 (2026-12-08) — `GET /api/trips` inclui `trip_template_id` e `departure_time`. O teste de filtros confirma partidas distintas e a reutilização do template em duas datas. A verificação HTTP confirmou que a consulta por ID continua a devolver o campo `id` usado pelo Ticketing.

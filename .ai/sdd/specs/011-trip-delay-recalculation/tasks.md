# Tarefas — Recálculo de chegadas por atraso

- [Issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26) · Task 20 · Core Backend · FR6
- Branch proposta: `feature/M3-trip-delay-recalculation`.

## Base e ordem de implementação

Usar uma branch de trabalho que inclua a base SQLite e as instâncias datadas do [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56). Se o #56 continuar em revisão, o respetivo commit permite iniciar a implementação local. Antes da integração, confirmar a numeração da migração face à #20.

`T1 → T2 → T3 → T4 → T5 → T6`. A primeira entrega verificável termina em T4. Num cenário de teste com quatro ocorrências, o Core regista o atraso a partir da terceira e a consulta pública mostra as duas últimas estimativas recalculadas.

## Checklist

- [x] **T1 — Documentar o contrato de consulta** (AT-04, AT-05)
  - Acrescentar ao OpenAPI `GET /api/trips/{trip_instance_id}/stop-schedules`, com os campos da instância e a lista ordenada de horários proposta no desenho.
  - Documentar instância conhecida com lista vazia (`200`), instância desconhecida (`404`) e falha de leitura (`500`). Validar o OpenAPI e preservar o contrato da consulta por ID do #56.
- [x] **T2 — Persistir as ocorrências de paragem** (AT-01, AT-03, AT-05)
  - Criar a migração aditiva para `stop_schedules`, com referências dentro da base do Core, unicidade de sequência por instância e instantes completos em UTC.
  - Aplicar a migração sobre uma base do #56 e verificar que os IDs de viagem existentes se mantêm. Inserir uma viagem de teste com uma paragem repetida em posições distintas e verificar a persistência após reabrir a base.
- [x] **T3 — Implementar o recálculo transacional** (AT-01, AT-02, AT-03)
  - Implementar a operação interna que recebe a instância, o ID da primeira ocorrência restante e o atraso total. Usar as chegadas planeadas como base e persistir o atraso e as estimativas na mesma transação.
  - Testar atraso positivo, repetição, redução, atraso zero, segunda ocorrência da mesma paragem, preservação das paragens anteriores e isolamento entre viagens. Incluir mudança de dia e rollback perante entrada inválida, ocorrência alheia ou quebra de ordem.
- [x] **T4 — Ligar a consulta pública ao Core** (AT-04, AT-05)
  - Ler o estado da viagem e os horários numa só consulta, ordenada pela sequência da instância. Expor horas planeadas e estimadas segundo o contrato.
  - Testar o resultado antes e depois do atraso, lista vazia, viagem desconhecida e compatibilidade da consulta por ID do Ticketing. Executar os testes do Core.
- [ ] **T5 — Verificar o cenário do passageiro** (AT-02, AT-04)
  - Executar o percurso local com horários de teste explícitos. Alinhar com a #21 o consumo da rota, apresentação em Europe/Lisbon e atualização periódica enquanto a viagem estiver visível.
  - Quando a vista estiver disponível, medir o tempo desde a alteração no Core até à apresentação das novas chegadas. Registar o resultado ou a dependência pendente de forma explícita. A equipa valida a fonte dos horários de demonstração e a origem da indicação de paragem restante.
- [x] **T6 — Registar configuração e evidência** (AT-05)
  - Registar migração, testes e exemplo de leitura, com o resultado do CI quando publicado. Atualizar o log da sessão e o índice de IA.
  - Associar o futuro PR à #26 e referenciar o estado das integrações com #21 e #22. Coordenar a publicação do evento `TripDelayed` através de #31 e #28.

## Evidência local

- A migração `0003_stop_schedules.sql` passou no teste de atualização de uma base do #56. As migrações da #20 e da #26 também foram verificadas em SQLite nas duas ordens, com as chaves estrangeiras ativas.
- O teste `TestTripStopSchedulesEndpointAfterNetworkUpgrade` confirmou o mesmo ID no endpoint de viagem e uma lista vazia quando faltam horários. Depois de aplicar seis minutos de atraso a partir da terceira ocorrência, a API passou de 08:20/08:30 para 08:26/08:36 nas duas últimas. As duas primeiras e todas as horas planeadas ficaram preservadas.
- O teste integrado pode ser reproduzido em `services/core` com `go test -run TestTripStopSchedulesEndpointAfterNetworkUpgrade -v .`. A verificação local usa horários sintéticos explícitos.
- Os testes do Core confirmaram repetição, redução, atraso zero, mudança de dia, paragem repetida, paragem ignorada, isolamento por viagem e rollback após uma falha de escrita. Passaram `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...`, o build do Core com `CGO_ENABLED=0` e a validação do OpenAPI. O Core compilado respondeu a `/health`, à consulta de viagem e ao endpoint de horários.
- O patch foi integrado localmente sobre `5728206` do #56. O teste do Core confirmou que a rota de horários e o detalhe consultado pelo tracking concordam antes e depois do atraso. A consulta usada pelo Ticketing mantém o ID e os estados HTTP.
- No Chromium, com horários sintéticos e o Core e Ticketing locais, as estimativas passaram de 08:20/08:30 para 08:26/08:36 sem recarregar, em cerca de 5,4 segundos incluindo a invocação da atualização. As duas primeiras chegadas foram preservadas. Uma falha de ligação ao Ticketing apresentou ocupação indisponível e manteve os horários no ecrã.
- O ensaio visual de T5 está concluído com dados de teste. A fonte dos horários operacionais e a origem da indicação de paragem restante ficam por acordar. T6 aguarda publicação da branch, PR, CI e alinhamento do evento `TripDelayed`.

## Critérios de conclusão

- A operação calcula as estimativas para a instância e o segmento certos. Repetir um atraso mantém o resultado e uma atualização rejeitada preserva os valores anteriores.
- O Core expõe chegadas planeadas e estimadas pela ordem da viagem. A migração e os testes confirmam a compatibilidade com as viagens do #56.
- A evidência local, a verificação com a WebApp e o resultado do CI ficam registados à medida que cada verificação for executada.

## Revisão de fecho (2026-12-10, issue #94)

- T6 concluída: o [PR #72](https://github.com/metroisjustabus/ProjectMetroASD/pull/72) foi merged na `develop` a 2026-12-08 (`0d3da4c`) e fechou a [issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26). No merge commit passaram `quality-go`, `quality-web`, `tests`, `integration-broker` e `build-and-verify`; o `deploy-dev` falhou nesse commit e passou nos merges seguintes (#73–#75). Registo de IA LOG-054. A publicação de `TripDelayed` ficou feita pela spec 027 (`implementation:done`).
- **Tarefa restante (T5):** a equipa ainda tem de validar a fonte dos horários de demonstração e a origem da indicação de paragem restante. O ensaio do passageiro com dados de teste está registado acima.
- O estado fica em `implementation:in-progress` até essa validação. Dono: Rafael.

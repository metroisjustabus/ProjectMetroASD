# Tarefas — Consulta pública da rede na WebApp

[Issue #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16), Task 15. Rafael aprovou esta checklist, baseada no [desenho aprovado](design.md).

## Base de implementação

A branch `feature/M3-webapp-network-consultation` parte da `develop` com o guia visual do #64. A consulta depende do catálogo do [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56) e da tabela `stop_schedules` da [#26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26). Se uma dependência ainda estiver em revisão, usar a respetiva versão numa base local isolada para testar o percurso. Antes de publicar o PR, rever o diff contra `develop` e confirmar que as dependências estão integradas ou explicitamente encadeadas.

## Checklist

- [x] **T1 — Formalizar o contrato de horários no OpenAPI** (FR4, IN-02)
  - Documentar `GET /api/stops/{stop_id}/schedules?date=YYYY-MM-DD`, as datas disponíveis, o indicador de demonstração e as ocorrências com chegadas e partidas em UTC.
  - Registar lista vazia e respostas de erro no formato do Core. Validar o ficheiro e os contratos já consumidos por Ticketing e live tracking.
- [x] **T2 — Implementar a consulta pública no Core** (FR4, AM-01, AM-02, MI-09)
  - Ler as ocorrências da paragem e do dia de serviço a partir da SQLite do Core. Ordenar pela partida e pelo ID da ocorrência. Devolver as datas geradas para a janela atual em Lisboa.
  - Testar paragem desconhecida, data inválida, resposta vazia, desempate, paragem repetida, feriado e mudança de dia. Confirmar que a consulta por viagem da #26 continua a responder.
- [ ] **T3 — Preparar os dados de teste e de demonstração** (FR4, AM-01)
  - [x] Montar e testar a base isolada que compara um dia útil com um feriado.
  - [x] Usar a base de demonstração própria e confirmar que os horários chegam ao ecrã através do Core com a origem identificada.
  - [ ] Validar os valores de demonstração com a equipa antes da apresentação.
- [x] **T4 — Construir a página Rede** (FR2, FR3, IN-02)
  - Acrescentar a entrada à navegação existente. Permitir procurar diretamente uma paragem e abrir os percursos seguintes por linha e sentido. Manter a vista Linhas com as paragens por ordem e acesso ao mesmo detalhe.
  - Validar o percurso com teclado, em computador e em telemóvel. Verificar que abre sem sessão e que a consulta da rede continua a funcionar quando Ticketing ou Notification estão indisponíveis.
- [x] **T5 — Ligar o seletor e o painel de horários** (FR4, MI-09, NFR2)
  - Integrar a consulta no cliente do Core, coordenando o transporte HTTP com a #20. Mostrar dia e data no seletor e os horários planeados em hora de Lisboa. Assinalar a mudança de dia.
  - Cobrir carregamento, vazio, erro e nova tentativa. Testar timeout e a chegada de uma resposta antiga depois da resposta da seleção atual.
- [x] **T6 — Validar o percurso completo e registar a evidência** (FR2–FR4, NFR8)
  - [x] Correr vet e testes do Core. Correr lint, testes e build na WebApp. Demonstrar pesquisa por paragem → dia e navegação pela vista Linhas com WebApp e Core.
  - [x] Registar os resultados locais no `LOG-056` e no índice de IA.
  - [x] Associar o PR à #16 e acrescentar a evidência do CI quando estiver disponível.

## Evidência e execução local

- OpenAPI validado quanto a chaves únicas, referências e respostas `200`, `400`, `404` e `500`. No Core passaram `gofmt`, `go vet ./...`, `go test -race -count=1 ./...` e build. A suite de Ticketing também passou.
- Os testes do Core confirmaram que o feriado de 8 de dezembro usa o calendário de domingo e feriado, que a passagem após a meia-noite mantém o dia de serviço e que ocorrências com a mesma partida são ordenadas pelo ID.
- Com Node 20 passaram o lint, 29 testes e o build. A suite cobre pesquisa, ordem dos percursos, data, horários em Lisboa, respostas antigas e recuperação após timeout. Os três testes de sessão da #20 também passaram com o cliente HTTP da #16 numa cópia de teste.
- No Chromium a 1440, 390 e 320 px, foi possível pesquisar Coimbra-B por teclado, expandir um sentido, mudar de dia e abrir a mesma paragem através da vista Linhas, com pedidos reais ao Core através do Vite.
- Para reproduzir com a #20, seguir o [arranque HTTPS da autenticação](../../../../docs/authentication.md) e definir `NETWORK_TIMETABLE_DEMO=1` ao iniciar o Core. Em **Network → Stops**, pesquisar **Coimbra-B** e mudar **Service date**. A vista **Lines** apresenta as correspondências. A mesma aplicação permite continuar por **Sign in → Tickets → Wallet**. O modo de demonstração ouve em loopback e usa uma base temporária independente de `DB_PATH`.
- A versão inglesa combina a navegação e os estilos da #20 com o guia do #65. Mantém os nomes próprios das paragens. Passaram lint, build, 33 testes da WebApp, vet e os testes do Core com deteção de corridas. No Chromium a 1280 e 390 px, o mesmo percurso consultou horários sem sessão, mudou de dia, mostrou as correspondências, iniciou sessão, comprou e confirmou o bilhete na carteira.
- Na revisão visual, a navegação por paragens passou a abrir a primeira paragem do catálogo e a destacar a seleção na lista. O horário mostra cinco serviços de início e pode ser expandido. A vista móvel apresenta o horário logo após a pesquisa e a seleção da data, com uma ação para abrir a lista de paragens.
- O diff atualizado da #16 parte de uma base local com o #56, a #20 e a #26. Antes de publicar a #16, confirmar a base real em `develop` e a presença dessas dependências.
- A revisão integrou a consulta com os PRs #72 e #73 e confirmou o percurso a 390 e 1280 px sem sessão, Ticketing ou Notification. Nessa base, passaram lint, build, 77 testes da WebApp e os testes do Core com deteção de corridas. O CI após publicação e a validação dos valores de demonstração pela equipa continuam por registar.

## Critérios de conclusão

O utilizador consegue consultar a rede e os horários planeados sem sessão. Os testes cobrem a ordenação, o calendário, a mudança de dia e a recuperação de falhas. A evidência identifica a origem dos horários de demonstração e o estado das dependências.

## Revisão de fecho (2026-12-10, issue #94)

- T6 concluída: o [PR #75](https://github.com/metroisjustabus/ProjectMetroASD/pull/75) foi merged na `develop` a 2026-12-08 (`51ca0cf`) e fechou a [issue #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16). CI verde no merge commit (`quality-go`, `quality-web`, `tests`, `integration-broker`, `build-and-verify`, `deploy-dev`). Registo de IA LOG-056.
- **Tarefa restante (T3):** validar os valores de demonstração com a equipa antes da apresentação.
- O estado fica em `implementation:in-progress` até essa validação. Dono: Rafael.

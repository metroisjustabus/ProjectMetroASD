# Tasks — Gestão da rede e horários por Staff

Design aprovado por Rafael em 2026-12-09, incluindo a tabela de versões e a integração de capacidade no Ticketing. NM-01–NM-08. Issue #86; branch feature/M3-staff-network-management.

## Ordem e checklist

- [x] **T1 — Migração do modelo Core e documentação** (NM-02–NM-06)
  - Criar migração próxima livre com flags de atividade, versões de composição, minutos de percurso, tabela trip_template_versions, FK da versão na instância e exceções.
  - Reconstrução controlada de trip_templates/line_stops com IDs preservados, verificação FK antes do commit, retorno garantido a foreign_keys=ON, sem editar migrações anteriores. Atualizar Dados_Seed e documentar modelo aprovado.
  - Testes: base existente com instâncias, stop_schedules e perturbações; integridade/IDs/dados preservados, backfill de versões, rollback e FKs após erro.
- [x] **T2 — Catálogo e versões de percurso no Core** (NM-02, NM-03, NM-06)
  - Implementar listagens administrativas/create/update linhas e paragens, inativação segura, validação de códigos, cores, coordenadas, FK e estado.
  - Implementar composição ordenada com minutos, versões e primeira data elegível. Fechar/superseder intervalos sem eliminar registos, aceitar posição repetida do mesmo stop; transação e geração sem conflito.
  - Testes: CRUD sem hard delete, colisões e concorrência, rota inválida, vigência antes/depois da última instância, histórico, reexecução.
- [x] **T3 — Templates, exceções, seed e consultas** (NM-03–NM-06)
  - Implementar listagem/criação/edição/desativação de templates com snapshot de horário e identidade lógica estável. Validar conflitos temporais, referências, intervalos, datas de serviço e capacidade.
  - Implementar exceções de calendário, preservação de datas já materializadas e inatividade.
  - Adaptar seed/geração compartilhada (D-1/D+7, fuso, calendário/version/direção, IDs estáveis) ao estado administrativo, incluindo ocorrência com paragem repetida, geração atómica de novos horários e refresh de janela. Impedir que seed/restart reverta mudanças.
  - Ajustar leituras de rede, histórico, trip projection, timetable, desvios e demo, usando snapshots para atributos de viagem; não alterar instâncias/horários já publicados.
  - Testes: destino/partida de novo horário visível, exceção futura, colisão/deativação, geração após efetividade, DST, viagem com desvio/atraso preservado, restart, regressões das specs 009/011/012/013/018.
- [x] **T4 — API administrativa Staff** (NM-01–NM-07)
  - Registar rotas propostas de listagens e mutações em /api/staff/network, validação sessão/papel, CSRF e respostas, error codes e primeira data elegível. Documentar no Core OpenAPI.
  - Testes 401/403/CSRF inválido, entradas e conflitos, 404, criação/edição e persistência após retorno; garantir consultas públicas.
- [x] **T5 — Capacidade da instância no Core** (NM-08)
  - Expor max_capacity positiva proveniente do snapshot no GET /api/trips/{id}, mantendo o contrato histórico e IDs. Confirmar integração futura de eventos com identidade lógica.
  - Testes: criar horário com capacidade diferente do default, materializar, alterar versão futura e confirmar valor anterior e atual correto; validar contrato.
- [x] **T6 — Capacidade efetiva no Ticketing** (NM-08, NFR3)
  - Migração do cache known_trips.max_capacity; cliente REST existente confirma trip/capacidade com timeout, retry e fallback. Manter compatibilidade com Core antigo sem campo.
  - Usar cache/capacidade confirmada na transação de validação/ocupação e ajustes, sem alterar o payload idempotente nem efeito do replay. Atualizar cálculo e upsert; manter estado/data da observação ao corrigir metadata.
  - Resolução limitada de leituras ocupação single/batch antes de haver validações, preservando ordem, fallback e sem dependência de arranque. Não sobrepor valor confirmado com null.
  - Testes: migração, Core 200/404/timeout, cache e default, capacidade pré/pós-validação (incluindo ajustes), batch, replay/duplicação concorrente, preservar max historicamente.
- [x] **T7 — WebApp gestão Staff** (NM-01–NM-07)
  - Área #/staff/network com navegação StaffAccess, formulário/listagem Lines, Stops, Route, Schedules, Calendar exceptions; reagir a mudanças de seleção, mostrar loading/erro, conflito, primeira data elegível e versões.
  - Integrar APIs reais com CSRF, campos e ações explícitas, seguir design #48. Adaptar apresentação pública dos metadados de linha, preservando nomenclatura seed e mapa esquemático.
  - Testes de autorização/menu, cria/edita/retira, seleção de paragens/ordem/minutos/partidas/capacidade, calendário, dados públicos e resposta de conflito.
- [x] **T8 — Validação integrada e evidências** (NM-01–NM-08)
  - Go vet e go test -race do Core e Ticketing; fmt; validação OpenAPI; npm lint, tests e build.
  - Em compose local HTTPS, operação Staff: criar/editar linha e paragens, percurso, partida e exceção elegível; consultar horários como passageiro, conferir capacidade antes/depois da validação, histórico e retry sem efeitos duplicados; simular avanço de data em testes para versão futura e reiniciar para verificar persistência.
  - Registar testes, screenshots/evidências reprodutíveis e log IA; atualizar tarefas/estado após conclusão. Commit/PR/CI quando autorizado.

## Critério de conclusão

Operações aprovadas reais exercitadas com papel Staff, tabela/versões e capacidade consistentes entre os serviços por REST, sem alteração de instâncias publicadas nem regressões na consulta pública. Testes de migração, concorrência e NFR1–NFR3 passam. Documentação/contratos refletem o modelo aprovado e log IA.

## Evidências — 2026-12-09
- Migrações: testes Go sobre base anterior a 0005 com instância, ocorrência e perturbação referenciada; capacidade/backfill e IDs intactos, FK reativada, erro de integridade reverte a migração. Ticketing 0004 é aditiva.
- Core: testes de autorização 401/403/CSRF/missing fields, 404 e 409; colisão concorrente de código, sequência com paragem repetida, vigência futura, edição e retirada de partidas, exceção futura, histórico e estimativas preservados após edição/seed/restart. Testes anteriores de verão Lisboa e desvios continuam verdes.
- Ticketing: teste capacidade 40 antes da observação, contagem ACCEPTED/replay/DUPLICATE, ajuste manual, correção de capacidade com timestamp de observação preservado, valor positivo em cache, fallback DEFAULT_MAX_CAPACITY, batch na ordem pedida e cliente Core antigo sem campo. Teste overflow para capacidade extrema.
- WebApp: lint, 114 testes Vitest (incluindo gestão Staff, confirmação, 409, rota repetida, horários/capacidade e dados públicos) e build verdes. Contrato Core validado com openapi-spec-validator. Imagens Docker de ambos os serviços construídas.
- Cenário Chromium em HTTPS usando Docker isolado: Staff criou duas paragens e uma linha inativa, programou percurso com 7 min de intervalo, ativou linha, criou uma partida às 08:13 com capacidade 40 e exceção futura. Passageiro sem sessão consultou a linha e viagem real (0/40), depois comprou bilhete num novo login. Dois POST concorrentes idempotentes ao Ticketing retornaram 201/200 (mesmo ID); nova chave DUPLICATE; viagem e ocupação 1/40 (39 lugares) confirmadas na API e página da viagem. Reiniciar os dois serviços preservou a viagem e a ocupação. Ticketing continuou a devolver 1/40 com Core parado, e viagem desconhecida devolveu o fallback 80. A mudança temporal foi verificada com relógio injetado nos testes Go.
- Ensaio de integração separado dos quatro ramos: 142 testes Vitest, lint e build verdes na cópia temporária com as duas rotas Staff, navegação de login, QR e administração juntas. Não foi feito merge dos ramos de trabalho.
- Verificação final: `go vet ./...`, `go test ./...` e `go test -race ./...` Core e Ticketing passaram. O teste race de store Core demorou 459,5 s no computador local (sem corridas indicadas); a suíte completa terminou com código 0. O ensaio HTTPS combinado dos quatro ramos confirmou também a navegação de sign in, compra e QR na carteira, menu Staff de gestão + validação e ocupação 1/80 após validação.

- **Integração 2026-12-10 com develop e93093d**: Mantidas as rotas e eventos de perturbações do João, os contratos Notification, e o cliente CSRF generalizado. Novo teste confirma EventFacts sobre a vista real instance_templates e preserva hora/linha histórica após alteração. Go vet/test Core, Ticketing e Notification passaram, assim como Core na composição conjunta. Lint, 154 testes Vitest e build passaram. As 24 ordens de merge dos quatro ramos produziram a mesma árvore, sem conflitos. Na composição conjunta: npm ci, lint, 184 testes Vitest, build, OpenAPI e gofmt/vet/test Core passaram. Os PRs mantêm-se separados e não foram integrados em develop.

## Ajuste visual (2026-12-11)

- A pedido do membro, as cinco tabs de texto da administração têm espaçamento simétrico e texto centrado (NM-07). As tabs públicas com símbolos de linha não mudam. Verificado por Playwright e no preview local.

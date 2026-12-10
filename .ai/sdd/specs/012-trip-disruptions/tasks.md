# Tarefas — Cancelamentos e desvios de viagens

- [Issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22) · Task 21 · Core Backend · FR7, FR8
- Branch proposta: `feature/M3-trip-disruptions`.

## Base e ordem

Preparar um checkout de implementação que reúna a rede do #56, a autenticação da #20 e os horários da #26. Confirmar a aplicação das migrações em conjunto e integrar as alterações de OpenAPI dos três trabalhos. Se as branches ainda estiverem em revisão, ensaiar esta combinação num checkout separado.

`T1 → T2 → T3 → T4 → T5 → T6 → T7`. O primeiro fluxo demonstrável é um cancelamento registado por staff a partir da terceira de quatro paragens, com consulta pública do efeito. A resolução e a retoma são exercitadas como duas ações na mesma viagem.

## Checklist

- [x] **T1 — Preparar a base de integração e documentar o contrato** (OC-01 a OC-05)
  - Confirmar que as migrações da rede, da autenticação e dos horários se aplicam em conjunto.
  - Acrescentar ao OpenAPI as operações de registo, resolução, retoma e consulta. Documentar o efeito adicional na rota de horários da #26 e as respostas de erro.
- [x] **T2 — Persistir a ocorrência e a ligação operacional à viagem** (OC-01, OC-04, OC-05)
  - Acrescentar a migração de `disruptions` e a referência operacional em `trip_instances`. Guardar a primeira ocorrência de paragem afetada, os dados do desvio, o desfecho da resolução e a hora de retoma quando aplicável.
  - Validar as chaves estrangeiras e verificar que uma base com contas, viagens e horários existentes mantém os dados após a migração.
- [x] **T3 — Implementar o registo de cancelamento e desvio** (OC-01, OC-02, OC-03, OC-05)
  - Validar a instância, o segmento afetado, a linha de destino e a lista de omissões. Criar a ocorrência e atualizar o estado operacional da viagem na mesma transação.
  - Testar paragem repetida, omissão anterior à primeira afetada, outra viagem da mesma linha, ocorrências concorrentes e rollback em caso de falha.
- [x] **T4 — Implementar resolução e retoma** (OC-04, OC-05)
  - Guardar a resolução com `AWAITING_RESUME` ou `KEEP_OUTCOME`. Preservar o estado operacional até a retoma permitida ser confirmada. Reutilizar o recálculo da #26 na transação de retoma.
  - Testar uma viagem que continua suprimida, retoma com atraso, retoma sem atraso, repetição e ações sobre uma ocorrência que já deixou de governar a viagem.
- [x] **T5 — Expor as operações autorizadas e a consulta pública** (OC-01 a OC-05)
  - Expor as escritas com sessão `STAFF` e proteção CSRF da #20. Ligar o histórico à consulta pública e devolver o efeito nas paragens a partir da mesma leitura do estado da viagem.
  - Testar sessão ausente, papel de passageiro, CSRF inválido, recursos inexistentes e conflitos. Confirmar que a consulta por ID do #56 e os horários planeados e estimados da #26 continuam disponíveis.
- [x] **T6 — Verificar o percurso completo e a integração com a WebApp** (OC-02 a OC-05)
  - Com dados de teste, registar a partir da terceira paragem, consultar o efeito, resolver e retomar. Testar também um desvio com omissões indicadas pelo staff. Confirmar que as horas planeadas e os registos históricos se mantêm.
  - Alinhar a leitura com a #21 e validar a apresentação no live tracking quando a vista estiver disponível. Coordenar os contratos de eventos com #31 e #28.
- [x] **T7 — Registar configuração e evidência** (OC-05)
  - Executar lint Go, testes, verificação do OpenAPI e build do Core. Registar o ensaio local, as dependências de integração e o resultado do CI quando publicado.
  - Atualizar o log e o índice de IA e associar o futuro PR à #22.

## Evidência local

- A branch parte do #56 e contém cópias locais do backend da #20 e da #26 para o ensaio de integração. As branches originais ficaram separadas. A migração `0004_disruptions.sql` preservou uma conta, uma viagem e quatro horários já existentes após as migrações 0001–0003. A verificação de chaves estrangeiras do SQLite passou.
- Num ensaio HTTPS com o Core compilado, o staff iniciou sessão e cancelou uma viagem a partir da terceira paragem. A API marcou só as duas últimas como canceladas. Depois de resolver a ocorrência, o estado continuou `CANCELLED`. A retoma confirmada passou a `DELAYED`, devolveu 08:26/08:36 para as duas últimas e preservou o histórico.
- Os testes Go cobrem o desvio e as omissões explícitas, retoma sem atraso, desfecho definitivo, pedidos concorrentes, rollback, sessão de passageiro, sessão ausente e CSRF. As consultas existentes do #56 e da #26 foram exercitadas. Para reproduzir o principal ensaio automatizado, correr `go test -run TestStaffDisruptionLifecycleAndPublicSchedule -v ./internal/api` em `services/core`.
- O contrato OpenAPI passou a verificação de chaves duplicadas, referências locais e as três escritas com proteção de sessão e CSRF. Passaram `gofmt`, `go vet`, os testes Go, incluindo `go test -race -count=1 ./...`, e o build do Core com `CGO_ENABLED=0`.
- T6 aguarda validação visual com a #21 e alinhamento dos eventos com #31 e #28. T7 aguarda publicação da branch, associação à issue e execução do CI. A evidência local e a entrada no índice de IA já estão documentadas.
- Sobre as branches publicadas do #72 e do #73, o ensaio confirmou em Chromium o efeito no Live Trip Tracking sem recarregar e com o passageiro sem sessão. Foram aferidos cancelamento parcial, resolução, retoma com atraso, desvio, omissão da ocorrência escolhida e histórico. A publicação dos eventos de notificação continua pendente de alinhamento.

## Critérios de conclusão

- O staff consegue registar e resolver um cancelamento ou desvio de uma viagem. Uma retoma permitida é confirmada numa ação própria. Uma viagem suprimida continua cancelada.
- A consulta mostra o efeito nas paragens, a linha de desvio quando aplicável e o histórico da ocorrência. As consultas existentes são preservadas.
- Os testes cobrem autorização, transações e compatibilidade. A evidência local e a evidência de integração e CI ficam identificadas na spec.

## Revisão de fecho (2026-12-10, issue #94)

- T6 concluída: o efeito no Live Trip Tracking foi verificado em Chromium (evidência acima) e a [issue #21](https://github.com/metroisjustabus/ProjectMetroASD/issues/21) está fechada. Os eventos `TripCancelled`, `TripDiverted` e `DisruptionResolved` são publicados pelo Core desde a spec 027 (`implementation:done`), segundo os contratos da spec 011.
- T7 concluída: o [PR #74](https://github.com/metroisjustabus/ProjectMetroASD/pull/74) foi merged na `develop` a 2026-12-08 (`88bbd4c`) e fechou a [issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22). CI verde no merge commit (`quality-go`, `quality-web`, `tests`, `integration-broker`, `build-and-verify`, `deploy-dev`). Registo de IA LOG-057.
- Todas as tarefas assinaladas. O estado passa a `implementation:done`; `review:done` fica para uma revisão humana independente.

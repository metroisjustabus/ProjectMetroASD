# Tarefas — Login e registo na WebApp

- [Issue #20](https://github.com/metroisjustabus/ProjectMetroASD/issues/20) · Core e WebApp · FR1 e NFR6
- Branch proposta: `feature/M3-authentication`.

## Base e ordem de implementação

Usar uma branch de trabalho que inclua as migrações e o arranque SQLite do [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56). Se o #56 ainda estiver em revisão, o respetivo commit permite iniciar a implementação local. Verificar a integração da WebApp com o cliente do [PR #53](https://github.com/metroisjustabus/ProjectMetroASD/pull/53) numa cópia de teste enquanto este estiver em revisão.

`T1 → T2 → T3 → T4 → T5 → T6 → T7 → T8`. A primeira entrega verificável termina em T4, quando um passageiro consegue registar-se e iniciar sessão com proteção CSRF e o Core consegue invalidar a sessão no logout.

## Checklist

- [x] **T1 — Documentar o contrato OpenAPI** (AU-01 a AU-06)
  - Documentar a obtenção do token CSRF, o registo, o login, a consulta de sessão, o logout e as três rotas da loja e da carteira encaminhadas pelo Core.
  - Validar as referências do OpenAPI e confirmar que os pedidos documentados usam a cookie e o cabeçalho CSRF quando aplicável.
- [x] **T2 — Persistir contas, sessões e a conta de teste de staff** (AU-01, AU-02)
  - Aplicar uma migração versionada para `users` e `auth_sessions` sobre a base do #56. Garantir emails únicos, papéis controlados e índices para a eliminação de sessões expiradas.
  - Verificar a migração sobre uma base com viagens da #24. Testar registos simultâneos com o mesmo email e confirmar que o seed de staff preserva o papel de uma conta já existente.
- [x] **T3 — Implementar pré-sessão, cookie e verificação CSRF** (AU-02, AU-03)
  - Gerar e associar o token CSRF à pré-sessão ou sessão ativa. Validar `Origin` e `X-CSRF-Token` antes de alterações de conta, sessão ou chamadas de compra ao Ticketing.
  - Testar `403` com origem em falta ou não autorizada e com token em falta, inválido ou de outra sessão. Confirmar que os pedidos rejeitados não alteram dados nem prolongam a sessão.
- [x] **T4 — Implementar registo, login, expiração e logout** (AU-01, AU-02, AU-06)
  - Validar os campos, guardar o hash BCrypt e criar apenas contas de passageiro no registo público. No login, emitir a cookie com um ID novo e invalidar a pré-sessão. Aplicar os limites de expiração e tentativas do desenho.
  - Testar login dos dois papéis, erro genérico de credenciais, limites da palavra-passe, `429`, renovação da sessão e rejeição de uma sessão expirada ou terminada. Verificar os atributos da cookie em HTTPS e `Cache-Control: no-store`.
- [x] **T5 — Encaminhar as operações do Ticketing através do Core** (AU-03, AU-04)
  - Ligar o catálogo, a carteira e a compra às rotas previstas. Validar a sessão, o papel e, para compras, CSRF. Emitir o JWT de serviço e preservar `Idempotency-Key`.
  - Testar os códigos `401` e `403`, a validade e o papel do JWT, a indisponibilidade do Ticketing e a preservação da chave de compra. Confirmar que a cookie, o token CSRF e o JWT ficam nas fronteiras previstas.
- [x] **T6 — Ligar os formulários e a sessão da WebApp** (AU-05)
  - Implementar registo, login, logout e consulta de sessão na mesma origem. Adaptar o helper e o cliente da loja e da carteira à sessão do Core.
  - Testar envio, erros de formulário, consulta depois de recarregar e recuperação após `401`. Confirmar que a interface usa a sessão sem depender de um JWT guardado no navegador.
- [x] **T7 — Validar Core, WebApp e Ticketing juntos** (AU-01 a AU-06)
  - Correr os testes do Core e da WebApp, fazer o build e verificar que `/health` e as consultas públicas da #24 continuam a responder.
  - Em HTTPS, testar a sequência registo → login → carteira → compra → logout. Confirmar que um pedido de compra rejeitado por CSRF não chega ao Ticketing e que o Ticketing continua a aplicar os papéis.
- [x] **T8 — Registar configuração e evidência** (AU-06)
  - Documentar as variáveis de configuração e o perfil HTTPS de desenvolvimento e deploy. Registar o resultado dos testes, a evidência de integração e o CI quando disponível.
  - Atualizar `docs/AI_LOGS.md` e o log da sessão e associar o PR à issue #20.

## Evidência local

- T1–T5 — OpenAPI com 14 rotas e referências locais verificadas. A migração aplicada a uma base do #56 preservou a consulta de uma viagem da #24. Passaram `go vet ./...`, `go test -race ./...` e o build do Core com `CGO_ENABLED=0`.
- T6 — Na base que inclui o #53, passaram os 28 testes da WebApp, o lint e o build com Node 20. Os testes cobrem conta, CSRF, manutenção da chave de compra ao voltar à loja, troca de passageiro, resposta não JSON e timeout durante a leitura do corpo.
- T7 — O ensaio HTTPS no Chromium com Core e Ticketing reais verificou registo, credenciais inválidas, login, sessão após recarregar, compra, carteira, logout e login de staff. O ensaio anterior cobriu a repetição idempotente, rejeições CSRF e o catálogo em `503` com o Ticketing parado. Passaram o vet, os testes com deteção de corridas e as compilações do Core e do Ticketing na base de integração local.
- T8 — A configuração e a evidência local estão documentadas. As alterações da #20 foram separadas sobre uma combinação local da `develop` e do #56. A autenticação foi reaplicada sobre a `develop` com o #56 e o #71. A associação do PR e o CI ficam pendentes.
- Revisão do frontend — A versão inglesa do guia visual entrou na `develop` no [PR #65](https://github.com/metroisjustabus/ProjectMetroASD/pull/65). A navegação, os formulários, a loja e a carteira seguem a referência. O ensaio HTTPS voltou a passar a 1280 px e a 390 px, incluindo compra e recuperação da sessão após recarregar.

- Integração na base `0f0a2ef` — A inspeção de bilhetes mantém a autorização de Staff através da sessão do Core e o Live Trip Tracking continua público. O ensaio HTTPS em Chromium a 390 px verificou registo, compra, carteira, logout, login de Staff e consulta do histórico no Ticketing.

## Critérios de conclusão

- Os fluxos de registo, login e logout funcionam na WebApp. A compra e a carteira usam a sessão do Core.
- Os controlos de CSRF, expiração, limitação de pedidos e papéis estão cobertos por testes.
- Os testes e a evidência estão registados. O estado passa a `implementation:done` depois de concluídas e verificadas as tarefas.

## Revisão de fecho (2026-12-10, issue #94)

- T8 concluída: o [PR #73](https://github.com/metroisjustabus/ProjectMetroASD/pull/73) foi merged na `develop` a 2026-12-08 (`622b79c`) e fechou a [issue #20](https://github.com/metroisjustabus/ProjectMetroASD/issues/20). CI verde no merge commit (`quality-go`, `quality-web`, `tests`, `integration-broker`, `build-and-verify`, `deploy-dev`). Configuração em `docs/authentication.md`; registo de IA LOG-055.
- Todas as tarefas assinaladas. O estado passa a `implementation:done`; `review:done` fica para uma revisão humana independente.

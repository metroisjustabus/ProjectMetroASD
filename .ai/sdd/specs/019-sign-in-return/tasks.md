# Tasks — Sign in com retorno à ação pretendida

Design aprovado por Rafael em 2026-12-09. SR-01–SR-06, issue #85. Branch feature/M3-sign-in-return.

- [x] **T1 — Navegação e intenção validada** (SR-01, SR-03, SR-04)
  - Implementar os helpers de caminhos e parse de /sign-in, /tickets, /wallet e /account; permitir apenas destinos internos previstos e preservar a seleção durante refresh/Back.
  - Integrar App e sessão/restauro. Manter as rotas existentes de viagens, rede e Staff; tratar visitante, passageiro, Staff e saída da sessão.
  - Testes de paths/parse, retorno da navegação e acesso protegido.
- [x] **T2 — Ações e autenticação** (SR-01, SR-02, SR-03, SR-04)
  - Encaminhar Buy ticket, Sign in to buy e My tickets com a intenção correta, incluindo ID do tipo; expor CTAs necessários ao visitante.
  - Reutilizar AuthPanel e login/registro; após login redirecionar ao destino permitido. Preservar intenção quando login/registro falha e evitar compra automática.
  - Testes CTA, sessão existente/restaurada, credenciais inválidas, registo e My tickets → Wallet, Staff a partir de compra.
- [x] **T3 — Tipo de bilhete selecionado** (SR-02, SR-05, SR-06)
  - Selecionar/destacar o cartão do tipo real na loja; tratar ID não encontrado e indisponibilidade do catálogo.
  - Manter compra por ação explícita, fluxo da chave e confirmação existentes; seguir design visual e acessibilidade.
  - Testar seleção e asserção de zero pedidos de compra até clicar, retry sem duplicação.
- [x] **T4 — Verificação e registo** (SR-01–SR-06)
  - npm run lint, npm test, npm run build; validar em Chromium contra Core/Ticketing HTTPS local, incluindo login visitante, retorno a Tickets e Wallet, e ausência de compra automática.
  - Registar evidências/log IA, atualizar tarefas/estado apenas após verificar conclusão. Commit/PR/CI quando autorizado.

## Critérios de conclusão

Todas as tarefas verificadas e testes verdes, estados/error/roles corretos, testes existentes preservados, log IA completado. Não promover aprovação humana em nome do membro.

## Evidências — 2026-12-09
- `npm run lint`, `npm test` (116 testes, incluindo regressões da navegação e do papel), `npm run build`: passaram.
- Build Docker Core/WebApp; Chromium real em HTTPS com Core e Ticketing: selecionou tarifa como visitante; preservou o tipo após refresh e criação de conta/login; carteira vazia antes da ação explícita; compra real, retorno à carteira; acesso direto Wallet sem sessão encaminhou ao sign in e regressou à carteira após login.

- **Integração 2026-12-10 com develop e93093d**: Rotas URL do sign in preservadas com Staff Disruptions, Alerts e Notifications, sem alargar a allowlist de retorno de compra. Testes de compatibilidade de rotas acrescentados. Lint, 158 testes Vitest e build passaram. As 24 ordens de merge dos quatro ramos produziram a mesma árvore, sem conflitos. Na composição conjunta: npm ci, lint, 184 testes Vitest, build, OpenAPI e gofmt/vet/test Core passaram. Os PRs mantêm-se separados e não foram integrados em develop.

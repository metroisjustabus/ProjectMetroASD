# Tasks — Validação de bilhetes por QR Code na área Staff

Design aprovado por Rafael em 2026-12-09. SV-01–SV-06, issue #88; branch feature/M3-staff-ticket-validation. QR da #87 contém UUID de bilhete.

- [x] **T1 — API same-origin e autorização** (SV-01, SV-03, SV-04)
  - Adicionar POST /api/ticketing/validations ao Core, sessão Staff, CSRF, validação de chave e body; encaminhar à API Ticketing com token interno.
  - Reutilizar cliente/forward/retry e timeout ajustado apenas para validação, documentar OpenAPI/response; não alterar domínio Ticketing.
  - Testes Go de 401/403/CSRF, chave/payload/role no JWT, 200/201/400/404/409/422/503, retry com chave preservada e falha.
- [x] **T2 — Cliente, intenção e idempotência na WebApp** (SV-03, SV-04)
  - Adicionar validateTicket com protectedWrite/timeout e tratamento de sessão.
  - Estado de tentativa pendente por payload e Staff, armazenado antes do envio; retry mesma chave, limpar quando resultado definitivo, nova confirmação nova chave; guard de duplo clique.
  - Testes de timeout/5xx, refresh/troca de conta e payload, double click, sucesso e conflito.
- [x] **T3 — Seleção real da viagem e QR/manual** (SV-01, SV-02, SV-06)
  - Criar rota/menu StaffValidation via StaffAccess, preservar inspeção e consulta pública.
  - Listar linhas, data de serviço e viagens reais com hora/sentido; controlar carregamento/abort/retry e seleção dependente.
  - Instalar qr-scanner@1.4.2 (lockfile e justificação); integração consentida de câmara, ID válido, limpeza de stream/worker e fallback manual, sem submissão automática.
  - Testes de papel, seleção, respostas antigas, QR válido/inválido, permissão e cleanup.
- [x] **T4 — Resultado, histórico e ocupação** (SV-04, SV-05, SV-06)
  - Mostrar status/resposta/reason, remaining, trip_full e erros reais; permitir confirmação explícita e manter a informação durante falha de leitura de ocupação/histórico.
  - Consultar StaffOccupancy e histórico para a mesma trip_id; atualizar após confirmação e preservar navegação de inspeção existente.
  - Testes de todos os resultados, 404/422/409/401/403, erro isolado, atualização da viagem correta.
- [x] **T5 — Integração e efeito único** (SV-01–SV-06)
  - Go fmt/vet/test -race Core e Ticketing; lint, test, build WebApp; validação OpenAPI.
  - Stack HTTPS local: login passageiro e compra com QR #87, Staff leitura real (incl. vídeo/câmara de teste) e manual, escolha viagem, validar, repetir simultaneamente a mesma chave/payload e nova tentativa, confirmar uma validação/desconto/ocupação para a chave e DUPLICATE para nova confirmação.
  - Confirmar histórico e isolamento com Ticketing em baixo; evidências e log IA. Atualizar tarefas/estado; commit/PR/CI quando autorizado.

## Critério de conclusão

A ação Staff usa API real e segura, QR/manual funciona, estados de erro e resultado textuais, câmara limpa ao sair. Validação aceite altera ocupação uma única vez e o retry concorrente não cria efeito duplicado. Testes e evidências confirmados.

## Evidências — 2026-12-09
- Core `go vet ./...`, `go test ./...` e `go test -race ./...`: passaram, incluindo sessão Staff/CSRF e o encaminhamento com chave igual em retry.
- Ticketing `go test -race ./...`: passou, incluindo concorrência e idempotência existentes. OpenAPI Core validado com openapi-spec-validator.
- WebApp lint, 127 testes Vitest e build: passaram. Casos reais de resultado, erros, chaves pendentes por conta/payload, retenção em retry, dupla confirmação, câmara e cleanup.
- Dependência `qr-scanner@1.4.2` (MIT): descodifica localmente, usa câmara após ação explícita e worker/software se necessário. Importação lazy, sem serviços externos. Justificar no PR.
- Stack Docker isolado HTTPS: dois bilhetes comprados e QR capturados pela #87. Chromium com vídeo Y4M do QR real como câmara de teste leu o UUID corretamente; a leitura não validou até ao botão, cuja primeira ação foi ACCEPTED e a confirmação seguinte DUPLICATE. Com o outro bilhete, dois POST concorrentes com a mesma chave retornaram 201 e 200 com o mesmo ID, só uma ACCEPTED e dois incrementos no total da viagem. A introdução manual do UUID também retornou DUPLICATE. Histórico e leitura real da ocupação confirmados. Ticketing temporariamente parado: falha explícita no formulário e Lines continua disponível. Serviços de teste isolados do ambiente da equipa.

- **Integração 2026-12-10 com develop e93093d**: Mantidos os endpoints e o cliente partilhado do Core→Notification e Ticketing, e os menus Staff de perturbações. Corrigido teste com data fixa que coincidia com o dia atual. Go vet/test Core passaram. Lint, 167 testes Vitest e build passaram. As 24 ordens de merge dos quatro ramos produziram a mesma árvore, sem conflitos. Na composição conjunta: npm ci, lint, 184 testes Vitest, build, OpenAPI e gofmt/vet/test Core passaram. Os PRs mantêm-se separados e não foram integrados em develop.

## Ajuste visual (2026-12-11)

- SV-02: a escolha da viagem passa a usar a lista pesquisável do design, com hora, sentido, estado e uma referência para partidas coincidentes. O ID completo da instância escolhida continua consultável, a linha/data invalidam a seleção e o payload/fluxo de confirmação não mudam. Testes unitários e E2E com validação e ocupação +1 passaram na stack local.

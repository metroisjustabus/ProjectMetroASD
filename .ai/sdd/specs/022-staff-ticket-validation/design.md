# Design — Validação por QR na área Staff

Requisitos aprovados por Rafael em 2026-12-09. SV-01–SV-06.

## Contrato e autorização

- Adicionar `POST /api/ticketing/validations` à Auth.Register no Core, ao lado do GET de histórico existente. BrowserSession + CSRF, Staff obrigatório, `Idempotency-Key` exatamente um header não vazio (máx. 128) e body JSON `{ticket_id,trip_instance_id,stop_id?}`. Validar UUID do ticket e identificador de viagem não vazio, limite de body e tipos, ignorar/recusar dados fora do contrato conforme decodeAuthRequest. O utilizador/papel vem exclusivamente da sessão.
- Usar `forwardSession` e `serviceToken` existentes para encaminhar o POST à rota Ticketing `/api/validations`. O token interno inclui identidade e role STAFF; o header e payload semântico são preservados em retries (stop_id ausente/null equivalem a nil). Não abrir SQLite do Ticketing. Propagar 200/201 Validation, 400/401/403/404/409/422 e 503 JSON conforme contrato. Acrescentar ao `contracts/openapi/core.yaml` schema/refs para o payload e Validation de `ticketing.yaml`.
- O cliente Core→Ticketing reutiliza retry único/backoff de 100 ms com chave original, dentro de deadline total. Para validação propor 9 s (o lookup de viagem pelo Ticketing pode usar até 3×2 s e backoff); compra e GET mantêm 4 s. O browser usa timeout 11 s para esta operação, dentro do WriteTimeout 12 s do Core. Com falha devolver indisponibilidade, sem tocar na rede pública.

## Navegação e componentes React

- `#/staff/validation` é a rota da página Staff, acessível pelo menu Staff; App e routes.js reconhecem rotas Staff por caminho e preservam `#/staff/inspection` e as rotas públicas. Reutilizar `StaffAccess` com a sessão atual e desmontar conteúdo ao perder acesso.
- Formulário de `StaffValidation`: selecionar linha de `listLines`, data de serviço por omissão Lisboa hoje, depois viagem de `listLineTrips(line,date)`. Opções mostram hora local, sentido e ID determinável. Ao mudar linha/data, limpar seleção de viagem, abortar fetch anterior e ignorar respostas antigas. Mensagens de carregamento/lista vazia/erro e retry.
- Campo Ticket ID (UUID textual) e botão Scan QR. Só a confirmação explícita `Validate ticket` dispara pedido; desativar enquanto em curso. Validar formato e não interpretar QR como URL/token. Um QR inválido apresenta mensagem e permite nova leitura ou manual.
- `qr-scanner@1.4.2` (MIT; biblioteca para scan local com fallback de software, https://github.com/nimiq/qr-scanner) é a dependência proposta. Criar scanner a partir do elemento video visível e consentimento do Staff (preferência de câmara traseira); usar API descrita com returnDetailedScanResult e `destroy()` para terminar stream/worker. Lazy import para não pesar na consulta pública. Proteger contra resolução tardia de start/decode após fechar; parar após leitura válida, na ação Stop, ao desmontar ou perder acesso. Sem acesso disponível/HTTPS/câmara, mostrar aviso, campo manual sempre disponível; não capturar imagens fora da memória de leitura. Justificar dependência e formato no PR.

## Tentativa idempotente

- Adicionar helper/hook de validação seguindo o padrão existente `usePurchase`, mas com tentativas por utilizador e payload (ticket_id, trip_instance_id, stop_id normalizado). Armazenar apenas pendentes numa chave própria de sessionStorage, com fallback em memória. Uma tentativa começa na confirmação e usa crypto.randomUUID; chave única por payload pendente. Se outra seleção for tentada após uma falha ambígua, o registo anterior permanece até resolução para que voltar ao mesmo payload reexecute a mesma tentativa.
- Guardar antes de enviar. Bloquear calls concorrentes na mesma UI com ref síncrona e botão disabled. Retry técnico por timeout, perda de comunicação, 5xx ou nova visita no mesmo separador/sessão reutiliza a chave e o payload. 200/201 e erros de pedido definitivos terminam a tentativa, sem simular sucesso. Perda de sessão não permite prosseguir nem reutilizar chaves de outro utilizador. Uma confirmação posterior intencional recebe nova chave e o backend decide se DUPLICATE. O store Ticketing mantém UNIQUE e transação (NFR3/AM-05).
- No `api/ticketing.js`, adicionar `validateTicket(ticketId, tripId, idempotencyKey, options)` que reutiliza withSession, protectedWrite e timeout acima; sem token no browser.

## Resultado e ocupação

- Interpretar exclusivamente o JSON Validation. Status ACCEPTED → Valid; DUPLICATE → Already validated; REJECTED + EXPIRED → Expired; REJECTED + NO_JOURNEYS_LEFT → No journeys left; erro de contrato/resposta → indisponibilidade. Mostrar status textual, dados relevantes/ticket/viagem, remaining_journeys e indicação trip_full segundo a resposta. Tratar 404, 422, 409, 401/403 e retry sem confundir resultados com sucesso.
- Após resultado confirmado, apresentar `StaffOccupancy` da viagem (readTripOccupancy, atualiza imediatamente/5 s) e leitura de histórico da viagem com `listValidations`, reutilizando renderização da área de inspeção. Link para o back-office existente. Atualizar apenas dados do pedido atual; ação de rede indisponível não esconde o resultado confirmado. Não incrementar contador localmente.

## Testes e evidências

- Go: proxy exige sessão/Staff/CSRF/chave e valida body, garante role no JWT interno, preserva header e payload em retry e propaga todos os estados, timeout e fallback. Testar chamadas repetidas e concorrentes com mesma chave contra Ticketing real (reutilizar também a suíte de regressão do Ticketing da spec 004/005); garantir efeito único no contador e carteira.
- Vitest: ligação rota/navegação Staff, manual/QR mockado, câmara negada/cleanup/read não valida automaticamente, seleção de linha/data/viagem e abortos, double click/retry após falha/reload/conta diferente, todos os status e erros, ocupação/histórico e falha isolada. Lint/build.
- Cenário HTTPS real: criar bilhete no passageiro com QR #87, descodificar/lê-lo através da câmara (incl. ecrã ou vídeo de teste), Staff selecionar viagem, executar primeira válida, repetir a mesma operação técnica e confirmar nova tentativa DUPLICATE; verificar histórico, desconto e subida única da ocupação. Comparar com API.

## Ficheiros

`services/core/internal/api/{auth,ticketing}.go` e testes, `contracts/openapi/core.yaml`, `web/package.json`/lockfile, `web/src/api/ticketing.js`, navegação App/routes/SiteChrome, nova página StaffValidation e scanner/hook locais, estilos/testes e reutilização do painel de ocupação/inspeção. Não alterar a lógica de domínio do Ticketing nem criar tabelas novas.

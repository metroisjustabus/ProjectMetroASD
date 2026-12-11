# Plano — Validação de bilhetes por QR Code na área Staff

## Objetivo

Resolver #88 em `feature/M3-staff-ticket-validation`, integrando a API de validação real, reutilizando as specs 004, 005, 010 e 016.

## Decisões propostas para aprovação

1. Criar página Staff validation (navegação Staff), reutilizando StaffAccess. Selecionar linha, data de serviço e viagem através das rotas públicas do Core e confirmar a validação explicitamente.
2. Ler o QR com a câmara somente após pedido do utilizador. Adicionar `qr-scanner@1.4.2` (MIT) para descodificar QR no browser, com fallback próprio se BarcodeDetector não estiver disponível; libertar stream e worker ao terminar/saír. [Documentação oficial](https://github.com/nimiq/qr-scanner). Justificar a dependência no PR. A introdução manual permanece sempre disponível, inclusive sem HTTPS/câmara.
3. O valor lido é somente o UUID textual do bilhete (#87); nenhuma leitura dispara automaticamente uma validação.
4. Expor no Core a operação same-origin `POST /api/ticketing/validations` (a documentar no OpenAPI). Aplicar sessão Staff, CSRF e Idempotency-Key obrigatória, usar o cliente Core→Ticketing e token interno existentes, encaminhar para `POST /api/validations`. O Ticketing mantém a sua transação e autorização; nenhuma base de outro serviço é escrita.
5. Cada confirmação intencional tem uma chave por tentativa, preservada para repetir um pedido de resultado desconhecido com o mesmo payload, inclusive após erro de rede/recarregamento. Um duplo clique/chamada em curso é ignorado; uma confirmação posterior após resultado conhecido gera nova tentativa e recebe DUPLICATE se o ticket já foi aceite nessa viagem (AM-05). Chaves pertencem à sessão Staff e não são tokens.
6. Mostrar ACCEPTED (valid), DUPLICATE e REJECTED com reason EXPIRED/NO_JOURNEYS_LEFT, além dos conflitos e indisponibilidade. Reutilizar a leitura de ocupação/painel existente, verificar que o histórico contém a validação. Não inferir nem aumentar a lotação localmente.
7. Manter a consulta pública quando o Ticketing está indisponível. Os testes verificam o efeito único real no Ticketing e a atualização na WebApp.

## Sequência

1. Aprovar requisitos e desenho do proxy, navegação, câmara e tentativa idempotente.
2. Implementar e testar o encaminhamento Staff no Core, incluindo JWT, CSRF, payload, chave e propagação de respostas/timeout.
3. Implementar seleção de viagem, leitura/manual, confirmação e estados, com testes de cancelamento/limpeza da câmara.
4. Integrar a ocupação e ligação ao histórico existente; validar propagação da resposta correta.
5. Ensaiar a stack local: compra, QR, primeira validação, repetição técnica, segunda tentativa e ocupação (sem desconto duplicado).

## Validação

Go vet/test -race no Core, regressões no Ticketing, Vitest/Testing Library, lint/build, testes de autorização (guest/PASSENGER/STAFF), retry e concorrência com a mesma chave e payload. Validação local de QR real (#87), câmara/manual, histórico e ocupação. Validar o contrato OpenAPI e o cenário indisponível.

## Evidência

Comandos e resultados de testes, prova do efeito único/lotação, tela Staff, justificação das dependências, log de IA, PR/CI quando autorizados.

## Critério de conclusão

Uma confirmação Staff autorizada produz o resultado real da API; repetir a tentativa não consome outra viagem nem aumenta ocupação, e a UI trata todos os resultados aprovados.

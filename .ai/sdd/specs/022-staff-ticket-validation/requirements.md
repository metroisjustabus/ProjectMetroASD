# Requisitos — Validação de bilhetes por QR Code na área Staff

Plano aprovado por Rafael em 2026-12-09. Proposta de requisitos para a issue #88.

## Rastreabilidade

| ID | Requisito do projeto |
|---|---|
| SV-01 | FR1, FR13, MI-05, NFR6 |
| SV-02 | FR13, AM-04, AM-02 |
| SV-03 | FR13, NFR3, NFR2 |
| SV-04 | FR13, FR14, FR12, AM-05 |
| SV-05 | FR15, FR17, NFR3 |
| SV-06 | NFR1, NFR2, NFR8, design #48 |

## Requisitos funcionais

### SV-01 — Área e encaminhamento Staff

- Staff autenticado acede à página de validação, através do menu Staff ou da sua rota própria. A proteção da interface e do Core não permite visitante nem PASSENGER.
- A operação de browser é encaminhada no Core, na mesma origem, por `POST /api/ticketing/validations`. Exige sessão Staff, CSRF e Idempotency-Key; o Core gera o token de serviço interno e chama `POST /api/validations` do Ticketing conforme os contratos. O token não é exposto ao browser.
- **Aceitação:** testar ausência de sessão, sessão PASSENGER, CSRF inválido e sessão STAFF real; apenas Staff com pedido válido chega ao Ticketing. Confirmar que o papel é validado nos dois serviços.

### SV-02 — Identificar bilhete e viagem

- Staff escolhe linha, data de serviço e instância de viagem reais, com hora e sentido. A seleção anterior é invalidada quando os dados que a determinam mudam; resultado de listagem antigo não pode substituir o atual.
- O bilhete pode ser lido por QR com câmara consentida ou introduzido manualmente. Validar UUID textual conforme formato aprovado na #87; nunca disparar autenticação, navegação externa ou validação automática ao ler um código.
- A câmara inicia mediante ação do Staff e é libertada após leitura confirmada/fecho/página desmontada ou perda de acesso; sem câmara, permissão ou HTTPS, apresentar aviso e permitir entrada manual.
- **Aceitação:** ler QR real (#87), confirmar ID e escolher viagem; repetir com código manual, QR inválido e permissão recusada. Validar apenas após confirmação explícita.

### SV-03 — Idempotência da confirmação

- Uma confirmação intencional cria uma Idempotency-Key única para o payload de bilhete e viagem (`stop_id` opcional conforme contrato). Uma tentativa técnica de resultado desconhecido reutiliza a mesma chave/payload, incluindo após sair/recarregar a página na mesma sessão Staff. O estado pertence ao utilizador autenticado; não armazena credenciais.
- Duplo clique e chamadas durante pedido em curso não criam novas tentativas. Após resposta definitiva, uma nova confirmação intencional é uma nova tentativa. Trocar dados não reutiliza a chave de outro payload.
- O Core encaminha exatamente a chave e o payload da tentativa e aplica timeout, retry limitado e fallback conforme NFR2. O Ticketing é o único responsável pelo efeito transacional e deduplicação NFR3.
- **Aceitação:** falha simulada após efeito e retry devolvem o mesmo resultado; pedidos repetidos e concorrentes com mesma chave produzem uma só validação/desconto/efeito na ocupação. Reutilização da chave com outro payload é conflito, sem efeito adicional.

### SV-04 — Resultado real

- Mostrar em texto o resultado da API: ACCEPTED (valid), DUPLICATE, REJECTED com motivos EXPIRED ou NO_JOURNEYS_LEFT. Quando o bilhete ou viagem não existe ou há conflito, indisponibilidade ou acesso perdido, mostrar erro adequado e permitir recuperar quando aplicável.
- Não apresentar validação aceite antes de receber o resultado real. Uma segunda confirmação independente para um bilhete já aceite na mesma viagem apresenta DUPLICATE sem desconto.
- **Aceitação:** exercitar resultados distintos, perda de sessão, 404/422, 409 e timeout, verificando texto e possibilidade de retentar.

### SV-05 — Ocupação e histórico

- Após resposta confirmada, consultar a ocupação da mesma viagem e disponibilizar o histórico existente referente a essa viagem. A leitura usa a API pública e o resultado persistido, sem incrementar contadores localmente.
- Apenas uma validação ACCEPTED altera a ocupação e, quando aplicável, as viagens restantes. DUPLICATE, REJECTED e retry não aumentam a ocupação.
- **Aceitação:** num cenário real de compra e validação, a primeira aceite aumenta a ocupação em um (quando abaixo da capacidade), a repetição não, e o histórico Staff permite confirmar os resultados.

### SV-06 — Interface, segurança e falhas

- Usar design #48, rótulos em inglês, estados textuais, loading/erro e fallback manual. A dependência `qr-scanner@1.4.2` é usada somente para leitura local e justificada no PR. Não guardar imagens da câmara.
- Quando Ticketing ou a leitura da ocupação falham, mostrar indisponibilidade e preservar a consulta pública da rede e viagens. Os testes cobrem componentes, chamadas da API, autorização, câmara e retries.
- **Aceitação:** Core e WebApp mantêm consultas públicas com Ticketing indisponível; o scanner é desligado ao abandonar a área; passam testes Core/Ticketing e WebApp.

## Limites

Não alterar a política de validação, estados/razões ou cálculo do Ticketing. Não criar tabelas de validação no Core, não expor o JWT ou segredo ao browser e não usar uma leitura de QR como prova de validade.

## Evidência

OpenAPI, testes Go e Vitest, lint/build, execução real com QR, ocupação e histórico, log IA e PR/CI quando autorizados.

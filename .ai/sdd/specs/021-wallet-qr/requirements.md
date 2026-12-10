# Requisitos — QR Code na carteira de bilhetes

Plano aprovado por Rafael em 2026-12-09. Proposta de requisitos para a issue #87.

## Rastreabilidade

| ID | Requisito do projeto |
|---|---|
| WQ-01 | FR11, FR12, IN-02 |
| WQ-02 | FR13, AM-04 |
| WQ-03 | FR11, MI-09, design #48 |
| WQ-04 | NFR1, NFR8 |

## Requisitos funcionais

### WQ-01 — Carteira pessoal e estado

- Cada bilhete real devolvido pela API da carteira da sessão PASSENGER mostra um QR, incluindo bilhetes ativos e expirados. Os grupos Active/Expired, datas, validade e viagens restantes continuam visíveis.
- Apenas são mostrados dados da carteira do próprio passageiro. Manter o comportamento de saída/expiração da sessão e de serviço indisponível.
- **Aceitação:** consultar carteira com dois bilhetes diferentes e um expirado; cada um mostra o seu QR e os estados corretos. Um visitante/Staff não consulta o conteúdo.

### WQ-02 — Conteúdo e leitura

- O conteúdo do QR é exatamente o UUID `ticket.id` recebido do Ticketing, em texto simples. Nenhum dado de utilizador, credencial, JWT, preço ou informação de sessão é codificado.
- O ID também aparece em texto copiável para introdução manual. Se não existe ID válido na resposta, apresentar erro/indisponibilidade para esse QR, sem inventar um valor.
- **Aceitação:** descodificar um QR criado para um bilhete real e comparar o texto com o ID utilizado na API de validação; verificar que códigos de bilhetes diferentes são distintos.

### WQ-03 — Interface

- Aplicar o design #48, QR de alto contraste com margem/escala adequadas a leitura e nome acessível. O QR não substitui os dados textuais nem a indicação de estado.
- **Aceitação:** observar a carteira em computador e ecrã pequeno e confirmar leitura, legibilidade do ID e estado.

### WQ-04 — Dependência, testes e isolamento

- Usar `qrcode.react@4.2.0` conforme plano aprovado, com atualização do lockfile e justificação no PR. O QR é gerado localmente, sem chamadas externas.
- Testes de apresentação, conteúdo e estados da carteira; lint/build e descodificação local.
- **Aceitação:** representar os IDs reais sem dados suplementares, manter tratamento de Ticketing indisponível e passar os testes existentes da carteira.

## Limites

FR13 é executado pelo Ticketing e pela UI da #88; mostrar o QR não valida um bilhete e não altera o seu estado. Sem alterações ao backend ou modelo.

## Evidência

Testes, comparação do QR descodificado ao ID, screenshot da carteira, log IA e PR/CI quando autorizados.

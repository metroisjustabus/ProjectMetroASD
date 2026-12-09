# Plano — QR Code na carteira de bilhetes

## Objetivo

Resolver a #87 em `feature/M3-wallet-qr`, aproveitando a carteira da spec 006 e o catálogo do PR #53.

## Decisões propostas para aprovação

1. O QR contém apenas o identificador canónico `ticket.id`; disponibilizá-lo também em texto copiável, tanto para bilhetes ativos como expirados.
2. Adicionar `qrcode.react@4.2.0` (ISC, compatível com React 18, sem dependências de runtime adicionais) para gerar QR localmente como SVG nítido, com contraste, margem apropriada e título acessível. [Documentação oficial](https://github.com/zpao/qrcode.react). Justificar a dependência no PR.
3. Reutilizar os dados de `GET /api/ticketing/tickets/me`, a sessão existente e o design #48. A API da carteira continua a restringir os bilhetes ao passageiro.
4. Não introduzir novos endpoints, colunas ou serviços. O QR não contém JWT, dados pessoais, ligações externas nem dados de preço/validade que o Staff pudesse interpretar como autorização.
5. A #88 usará o mesmo formato do ID e verificará a leitura do QR.

## Sequência

1. Aprovar requisitos/desenho e checklist.
2. Instalar a dependência com lockfile, implementar QR e identificador textual na carteira existente.
3. Adicionar testes de conteúdo, estados da carteira, autorização e múltiplos bilhetes.
4. Validar a carteira numa sessão real e a leitura do QR; analisar o impacto da dependência no build.

## Validação

Vitest e Testing Library, lint e build, verificação visual com QR de um bilhete adquirido e descodificação do conteúdo. Confirmar que o valor coincide com o ID enviado à API e que os estados Active/Expired se mantêm.

## Evidência

Testes, screenshot e leitura, lockfile e justificação de dependência, log de IA, PR/CI quando autorizados.

## Critério de conclusão

O QR é legível e representa exclusivamente o identificador do bilhete da carteira pessoal.

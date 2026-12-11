# Design — QR Code na carteira

Requisitos aprovados por Rafael em 2026-12-09. WQ-01–WQ-04.

## Componente e dados

- Adicionar `qrcode.react@4.2.0` ao web/`package.json`/lockfile. Licença ISC, peer dependency React compatível com 18, sem dependências adicionais de runtime. A biblioteca gera SVG localmente a partir do texto (documentação: https://github.com/zpao/qrcode.react). Justificar no PR.
- Em `TicketWallet.jsx`, para cada cartão de Active/Expired, apresentar `QRCodeSVG` com `value={ticket.id}`, dimensão inicial 160 px, margem de quatro módulos, fundo branco, alto contraste e título acessível. A dimensão pode adaptar-se ao cartão/telemóvel. Ao lado ou abaixo, mostrar o rótulo Ticket ID e o ID em texto selecionável, com quebra de linha para UUID longo. Usar estilos/tokens existentes.
- Verificar que `id` é UUID textual no formato canónico (8-4-4-4-12 hex), sem alterar o valor efetivamente recebido. Quando inválido/ausente, mostrar Ticket ID unavailable e preservar os outros dados do bilhete. QR de bilhete expirado permanece visível com o estado explícito, pois a decisão de validade é do Ticketing.
- Reutilizar `listMyTickets`, sessão da carteira e grupos existentes. Não codificar os restantes campos do cartão, QR dinâmico remoto ou credenciais. Sem endpoint novo, permissão de câmara ou esquema de base.

## Validação

- Vitest: mock do componente QR ou asserções ao valor fornecido para confirmar que é exatamente o ID real; testes com IDs UUID distintos, expirado, ID inválido, ausência de sessão e Ticketing indisponível. Manter os testes da carteira.
- Verificar o SVG renderizado em Chromium; capturar o QR de um bilhete real e descodificar independentemente com a ferramenta local `zbarimg` (disponível no host). Comparar com o ID textual/retornado pela API, inclusive dois bilhetes distintos. Após a integração #88, leitura da câmara usa o mesmo valor.
- `npm run lint`, `npm test`, `npm run build`, visual em viewport desktop e móvel.

## Ficheiros

`web/package.json`, lockfile, `pages/passenger/TicketWallet.jsx`, estilos da carteira e `TicketWallet.test.jsx`; log IA e SDD. Nenhuma mudança no Core/Ticketing/Notification.

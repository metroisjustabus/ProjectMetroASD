# Tasks — QR Code na carteira de bilhetes

Design aprovado por Rafael em 2026-12-09. WQ-01–WQ-04, issue #87; branch feature/M3-wallet-qr.

- [x] **T1 — Dependência e componente** (WQ-02, WQ-03, WQ-04)
  - Instalar qrcode.react@4.2.0 no web, atualizar lockfile, documentar justificação/licença.
  - Incluir QR SVG de alto contraste e quatro módulos de margem por ID UUID válido, título acessível e Ticket ID textual no cartão existente. Tratar ID inválido.
  - Ajustar estilo e legibilidade responsive com os tokens existentes.
- [x] **T2 — Garantir carteira pessoal e testes** (WQ-01–WQ-04)
  - Manter infos Active/Expired, sessão e fallback. Testes com IDs reais distintos, bilhete expirado, ausência/sessão Staff, ID inválido e falha.
  - Confirmar payload codificado é exclusivamente ID do bilhete.
- [x] **T3 — Validação real e evidência** (WQ-02–WQ-04)
  - npm run lint, npm test, npm run build.
  - Executar carteira HTTPS sobre Core/Ticketing real com bilhetes comprados; capturar QR dos diferentes IDs e descodificar com zbarimg, comparar com o ID em texto/API e verificar ecrã pequeno.
  - Registar resultados e dependência; log IA. Atualizar tarefas e estado; commit/PR/CI quando autorizado.

## Critérios de conclusão

QR em cada bilhete válido da carteira pessoal, descodificação confirmada, dados/estados preservados, testes verdes e evidências.

## Evidências — 2026-12-09
- `qrcode.react@4.2.0` (ISC, React 18, sem novas dependências de runtime) permite SVG local com margem e título acessível, sem serviços externos. Necessária para FR11/FR13; justificação a incluir no PR.
- Lint, 112 testes Vitest (incluindo Active/Expired, IDs distintos, Staff e ID inválido), build e imagem Docker passaram.
- Chromium sobre HTTPS Core/Ticketing real: compra de dois bilhetes, captura dos SVG e descodificação independente de ambos por `zbarimg` igual ao UUID textual. Viewport 360 px sem overflow horizontal.

- **Integração 2026-12-10 com develop e93093d**: Mantida a dependência QR aprovada e combinadas as folhas de estilos. A posição das entradas de dependência no JSON foi ajustada sem alterar valores, evitando colisão com o scanner da #88; npm ci passou no ramo e na composição conjunta. Lint, 152 testes Vitest e build passaram. As 24 ordens de merge dos quatro ramos produziram a mesma árvore, sem conflitos. Na composição conjunta: npm ci, lint, 184 testes Vitest, build, OpenAPI e gofmt/vet/test Core passaram. Os PRs mantêm-se separados e não foram integrados em develop.

# LOG-036 — correções da revisão dos PRs #58 e #60

- **Data:** 2026-12-08
- **Membro:** Sofia Saraiva
- **Ferramenta:** Claude Code (Opus 5.5)

Os prompts e a revisão completa estão em `convo_log_files/2026-12-08/LOG-034-review-fixes.md`
(mesma conversa). Aqui fica só a parte do Notification (issue #28, PR #60).

## Prompts relevantes (texto integral)

1. > fix point 1 on #31 and #28
2. > commit and push

## Comentário lido (ponto 1 da revisão de J0aoCanais)

`normalise()` e `checkExtras()` rejeitam `stop_ids: null` («stop_ids is required») e, no
`TripDiverted`, `skipped_stop_ids: null` («requires skipped_stop_ids»). As duas rejeições são
`ErrInvalid`: o evento vai logo para a DLQ e nenhum passageiro é notificado. Sugestão opcional:
aceitar `null` como lista vazia, para um produtor errado não fazer perder notificações.

## Resposta / o que foi feito

- `ParseDisruptionEvent` lê uma lista presente a `null` como vazia (`acceptNullLists`); um campo em
  falta continua a ser rejeitado, como o contrato exige (os testes de rejeição existentes ficam).
- Sem paragens saltadas, a mensagem do desvio não menciona paragens.
- Teste novo (`TestParseDisruptionEventAcceptsNullLists`, 4 eventos com `stop_ids` a `null` e
  `TripDiverted` com `skipped_stop_ids` a `null`); falha sem a correção. `gofmt`, `go vet` e
  `go test -race` do Notification verdes (Docker, `golang:1.23`). Commit `ce83ec8`.
- A correção do produtor (Core envia `[]`) está no PR #58, commit `45b70ee`.

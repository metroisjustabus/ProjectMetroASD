# LOG-024 — correções da revisão do PR #50

- **Data:** 2026-12-05
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompt (texto integral)

> todos os pr's ja receberam os comentarios para dar fix, le os comentarios e corrige por favor!

## Comentários lidos (revisão de Rafasta236)

1. `store_test.go` (TestPurchaseUnknownType): verificar também que `passenger_tickets` ficou vazio, para cobrir o fluxo todo.

## Resposta / o que foi feito

Acrescentada a verificação de `passenger_tickets` vazio ao teste do tipo de bilhete desconhecido. `gofmt`, `go vet` e `go test -race` verdes em Docker (`golang:1.23`). Commit `118d16b`.

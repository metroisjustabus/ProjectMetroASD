# LOG-026 — correções da revisão do PR #52

- **Data:** 2026-12-05
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompt (redação revista)

> Todos os PRs já receberam comentários de revisão. Lê os comentários e faz as correções, por favor.

## Comentários lidos (revisão de Rafasta236)

1. `store/validations.go:78` (ligado ao PR #51): se a ocupação mudar depois da validação, repetir a mesma chave pode devolver `trip_full: true` quando a resposta original tinha `false`. Este campo deve manter o valor da resposta original?

## Resposta / o que foi feito

Sim, pela TV-03 (resposta original). `0003_trip_occupancy.sql` acrescenta `ticket_validations.trip_full` (0/1); a transação guarda o valor depois de recalcular a ocupação (ordem da TO-03 mantida). Repetições e histórico leem o valor guardado. Teste novo `TestReplayKeepsOriginalTripFull` (não cheia → cheia e cheia → vazia). Junta também as correções do PR #51; o conflito em `store/validations.go` foi resolvido à mão. `go test -race` verde. Commit `d2bd0da`.

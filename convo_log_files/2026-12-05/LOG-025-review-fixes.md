# LOG-025 — correções da revisão do PR #51

- **Data:** 2026-12-05
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompt (redação revista)

> Todos os PRs já receberam comentários de revisão. Lê os comentários e faz as correções, por favor.

## Comentários lidos (revisão de Rafasta236)

1. `api/validations.go:69`: verificar a Idempotency-Key antes de consultar o Core. Um 404 do Core fazia uma repetição devolver 422 em vez de 200; a mesma chave com outra viagem desconhecida devolvia 422 em vez de 409 (TV-03).
2. `store/validations.go:175`: a repetição deve devolver o resultado original. Validar na viagem A (9 restantes), depois na B, e repetir A devolvia 8.
3. `api/validations.go:67`: a validade usava a hora de chegada do pedido; um bilhete que expirou enquanto se esperava pelo Core foi aceite. Qual a regra? Acrescentar um teste.

## Resposta / o que foi feito

1. O handler procura a chave antes do Core (`store.FindValidation`): repetição → 200 sem perguntar ao Core; chave com outro pedido → 409.
2. Nova coluna de implementação `ticket_validations.remaining_journeys_after` (em `0002`, ainda não aplicada fora do ramo); repetições e histórico leem-na.
3. Proposta D25: a validade é verificada na hora da decisão, depois de o Core responder; `validation_timestamp` guarda essa hora. A decisão fica para aprovação humana no design da spec 004.
Testes novos (3 na API, 1 no store). Os testes da chave e da hora falham com o handler anterior. `go test -race` verde. Erro meu: chamei primeiro à decisão D13, que já existe na spec 005; renomeada para D25 antes do push. Commit `5c36b3f`.

# LOG-082 — A Ticketing publica TicketPurchased e TicketExpired (spec 024, #31)

- **Data:** 2026-12-09
- **Membro:** João Canais (tarefa da issue #31, atribuída a sofiass17, feita a pedido do membro)
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompts (redação revista)

1. "Já está. Abre também PRs para as tarefas da Sofia que indicaste como em falta, tal como fizeste com as outras."
2. "Aprovado; abre os PRs." (specs 024 e 025)

## Resultado

- Compra publica `TicketPurchased` depois do commit (nunca num replay); job de expiração publica `TicketExpired` por bilhete; sem broker o serviço funciona e regista o aviso.
- Testes unitários, `-race` e verificação na stack local com a Notification a consumir os dois eventos.
- Lacuna encontrada: o bilhete que gasta a última viagem é marcado EXPIRED pela validação e não gera `TicketExpired`; proposta de seguimento à espera de decisão.

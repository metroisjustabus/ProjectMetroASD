# LOG-070 — Fecho da issue #27: loja e carteira de bilhetes (spec 006)

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompt (redação revista)

> Realiza as tarefas seguintes, à semelhança das anteriores: um ramo e um PR para cada uma, a partir da develop, com tudo documentado.
>
> [Task 17][FR10][FR11] Criar loja e carteira de bilhetes #27
> [Task 22][FR10][FR12] Implementar compra e expiração de bilhetes #23
> [Task 23][FR13][NFR3] Implementar API de validação idempotente #29
> [Task 24][FR15][FR17] Calcular ocupação dinamicamente #33
> [Task 32][AGENTIC] Analisar métricas de utilização de IA #38
> [Core][FR6][NFR6] Registar atrasos por Staff e publicar TripDelayed #81
> [WebApp][FR6][FR7][FR8] Criar interface Staff de gestão de perturbações #82
> [WebApp][FR18][FR19] Criar UI de subscrições e preferências de notificações #83
> [WebApp][FR16] Mostrar o nível de ocupação no planeador de viagens #84
>
> Consulta todos os detalhes no projeto do GitHub e, se tiveres alguma dúvida, pergunta.

## Decisões do membro (respostas às perguntas do agente)

- Eventos do Core: "Os 4 (Recommended)" — TripDelayed, TripCancelled, TripDiverted e DisruptionResolved.
- Broker em baixo: "Melhor esforço (Recommended)" — publicar depois do commit, sem outbox.
- WebApp → Notification: "Via Core (Recommended)" — o Core encaminha com token de serviço.
- AI_LOGS: "Estimativa marcada" — autonomia e tempo humano estimados pelo agente, a confirmar pelo membro.
- Specs 027–030: "Aprovo as 4 (Recommended)".

## Resultado

- O código foi entregue no PR #53 (já na `develop`); faltava o T7 (capturas de ecrã) e a issue continuava aberta.
- Verificado no Chrome com o passageiro de demo: loja, compra com confirmação, carteira com secções Active e Expired, contagens iguais às de `GET /api/ticketing/tickets/me`, e a Ticketing parada mostra o aviso com "Try again".
- Nenhuma alteração de código. Nota: a verificação comprou um bilhete simples na conta de demo local.

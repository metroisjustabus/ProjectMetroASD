# LOG-080 — Subscrições e preferências de notificação na WebApp (spec 029, #83)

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

- Core: `/api/notification/subscriptions` (GET, POST), `/subscriptions/{id}` (DELETE) e `/preferences` (GET, PUT), só para passageiros, com CSRF nas escritas; reencaminha para a Notification com token de serviço e corpo recodificado (o id do utilizador vem sempre da sessão).
- WebApp: página Alerts (seguir linha/paragem, deixar de seguir, preferências), botões Follow em Lines e no acompanhamento da viagem.
- Verificado no Chrome: seguir a L1, guardar preferências, recarregar, parar a Notification.
- Achados: o cliente de serviço do Core respondia "indisponível" a um 204 (corpo vazio não é JSON) e enviava `Idempotency-Key` vazio sem chave; corrigidos. O `protectedWrite` só fazia POST; acrescentado `protectedRequest`.

## Revisão do PR #102 (2026-12-10)

Prompt (redação revista):

> Consulta os comentários dos PRs e corrige os pontos assinalados.

Comentário de Rafasta236. O que foi feito:

- O mapa de linhas usava o UUID; passou a usar o código, como no `core.yaml`. Os dados do teste tinham um UUID nesse campo e escondiam o erro; foram corrigidos.
- `unfollow` aceita o `404 not_found` de uma repetição, tanto na página Alerts como no botão Follow. Dois testes novos.
- Lint, 116 testes e build da WebApp sem falhas.
- Specs e registos renumerados (LOG-065 → LOG-080, spec 021 → 029), como pedido na revisão do PR #108.

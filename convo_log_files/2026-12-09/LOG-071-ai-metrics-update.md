# LOG-071 — Atualização da análise de métricas de IA (spec 007, #38)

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

- `bash docs/report/ai_metrics.sh` corrido de novo na `develop`: 62 registos com o LOG-071, 3 não verificáveis, 35 com campos por preencher; CI 96 %, CD 72 %.
- `docs/report/ai-metrics.md` atualizado; secções novas sobre apoio/decisão/validação e sobre prompts (resumo normalizado vs redação revista).
- LOG-059 e LOG-060 preenchidos com estimativas marcadas (decisão do membro). Os registos de outros membros não foram tocados: ficam para os autores (T1).

## Revisão do PR #108 (2026-12-10)

Prompt (redação revista):

> Consulta os comentários dos PRs e corrige os pontos assinalados.

Comentário de Rafasta236. O que foi feito:

- Referências atualizadas nos ramos dos PRs #100 a #103, #111 e #112 (specs, código, contratos, registos e nomes de ficheiros). O LOG-074 do PR #111 também colidia com o PR #68 e passou a LOG-082.
- `ai-metrics.md` indica o passo final: correr o script de novo depois da integração. Não foi feito agora, porque os registos ainda estão em PRs abertos.

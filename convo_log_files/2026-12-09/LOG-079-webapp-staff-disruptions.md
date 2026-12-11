# LOG-079 — Interface do staff para gerir perturbações (spec 028, #82)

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

- Página Staff → Disruptions (`#/staff/disruptions`): linha, data e viagem; paragens com hora planeada e estimada; histórico; ações conforme o estado (Delay, Cancel, Divert; Resolve; Resume).
- Ramo criado a partir de `feature/M3-core-delay-events` (#81, PR #100), porque usa a rota de atrasos.
- Verificado no Chrome contra a stack local (atraso, cancelamento, resolução, retoma e desvio refletidos no Live Tracking; eventos consumidos pela Notification).
- Erros apanhados pelos testes/lint: setState síncrono num efeito (regra react-hooks), corrigido derivando o estado de carregamento; dados de teste com hora inválida ("08:60") expuseram que a página partia com horas inválidas, passou a mostrar "—".

## Revisão do PR #101 (2026-12-10)

Prompt (redação revista):

> Consulta os comentários dos PRs e corrige os pontos assinalados.

Comentário de Rafasta236. O que foi feito:

- Antes só o botão de gravar ficava desativado. Os restantes voltam a ficar ativos depois do sucesso (já com o novo estado lido) ou do erro.
- Um teste novo com o pedido pendente; lint, 116 testes e build da WebApp sem falhas.
- Specs e registos renumerados (LOG-064 → LOG-079, spec 020 → 028), como pedido na revisão do PR #108.

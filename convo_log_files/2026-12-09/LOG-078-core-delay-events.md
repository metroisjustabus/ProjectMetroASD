# LOG-078 — Atrasos registados pelo staff e eventos do Core (spec 027, #81)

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

## O que o agente encontrou

- `ApplyTripDelay` (spec 011) existia sem rota HTTP; o publisher do Core (`internal/events`) existia sem
  nenhum fluxo a usá-lo, por isso nenhum evento de perturbação chegava à Notification.

## Resultado

- `POST /api/trips/{id}/delays` (staff + CSRF): atraso total, registo `DELAY` no histórico, repetição sem efeito, 0 termina o atraso, 409 numa viagem cancelada/desviada.
- Eventos publicados depois do commit, em segundo plano: TripDelayed, TripCancelled, TripDiverted, DisruptionResolved.
- `main.go` liga o publisher quando há `RABBITMQ_URL`.
- OpenAPI, `seed-demo.py` (atraso L1 08:30 do docs/seed/02), `architecture.md`.
- Verificação na stack local: evento consumido pela Notification; com o RabbitMQ parado o atraso foi aceite em 3 ms e o Core registou o aviso; depois de o reiniciar voltou a publicar.

## Revisão do PR #100 (2026-12-10)

Prompt (redação revista):

> Consulta os comentários dos PRs e corrige os pontos assinalados.

Comentário de Rafasta236. O que foi feito:

- Confirmado: atraso, cancelamento e retoma sem atraso deixavam o registo `DELAY` como `ACTIVE`. `ResumeDisruption` passa a fechá-lo na mesma transação; se a viagem for retomada com atraso, o registo continua ativo.
- `EventFacts` lê a vista `instance_templates` do PR #99 quando existe e o horário base quando não existe, por isso os dois PRs podem ser integrados por qualquer ordem.
- Três testes novos; testes do Core com `-race` sem falhas. Com a leitura da versão desligada, o teste correspondente falha.
- Specs e registos renumerados (LOG-063 → LOG-078, spec 019 → 027), como pedido na revisão do PR #108.

---
id: LOG-037
date: 2026-12-06
member: Sofia Saraiva
phase: Implementação / Backend
task: Issue #32 (Tarefa 29, NFR1, NFR2) - tolerância a falhas nas notificações (spec 014)
tool: Claude Code (Opus 5.5)
autonomy: 75%
human_minutes: 40
pull_requests: []
---

# Tolerância a falhas, retries e reenvio de notificações

## Prompts (texto integral do membro)

1. > commit and start the next issue
2. (respostas às perguntas do agente, por escolha de opções)

   > "#32: When saving an event fails for a temporary reason (e.g. the database is briefly locked), how should Notification retry before giving up and sending it to the dead-letter queue (DLQ)?"="In-process (Recommended)", "#32: To retry failed (simulated) emails and know when to give up, attempts must be stored. That changes the notifications table from Dados_Seed. Which option?"="New columns (Recommended)", "#32: How should permanent failures be made recoverable (events stuck in the DLQ, emails given up)?"="Health + logs + runbook (Recommended)", "#32: How should email failures be simulated?"="EMAIL_FAILURE_RATE (Recommended)"
3. > i read the spec files, you can start

Depois do commit, perguntas de revisão e preparação dos PRs (mesma conversa):

4. > commit and give me the summary of everything, for each issue give me a overview of what the issue asked for and what we did in simple terms, then go more in depth
5. > "Someone else's subscription returns 404, so you can't even tell it exists" how was this achieved?
6. > where and how is the api exposed?
7. > who did the JWT setup?
8. > so what parts are likely to need updating/changing based on the rest of the team commiting their issues/ tasks?
9. > theyll more than likely use claude code to build their things, so will the agent conform to what i did?
10. > i think joao canais already pushed his prs check
11. > i needed to fill in something before pushing the prs
12. > 033 70% 45min, 034 70% 60min, 035 75% 40min, 036 75% 40min, 037 75% 40min. but first make if its similar to what my colleagues put in in similar tasks
13. > add to the convo_log_files

## Decisões humanas

1. Retry em processo: primeira tentativa + 3 repetições (0,5 s, 2 s, 5 s), depois DLQ.
2. Três colunas novas na tabela 17 (`delivery_attempts`, `last_delivery_error`,
   `next_attempt_at`); o enum de estados não muda.
3. Recuperação: contagens no `/health`, logs `ERROR` e procedimento documentado; sem endpoints
   STAFF.
4. Falhas de email simuladas com `EMAIL_FAILURE_RATE`.
5. Valores de autonomia e tempo humano de LOG-033 a LOG-037, depois de comparados com os registos
   semelhantes dos colegas (60–90 %, 15–60 min).

Spec lida e aprovada antes da implementação.

## O que o agente fez

- Consumer: erros permanentes (contrato) vão logo para a DLQ; os outros são repetidos e só depois
  vão para a DLQ com log `ERROR`; ao desligar durante a espera a mensagem volta à fila.
- Migração 0003 e pacote `delivery`: envio por canal (in-app como fallback, email simulado),
  backoff de 30 s a 10 min, desistência após 5 tentativas, reenvio a cada 30 s com reserva atómica
  (`UPDATE ... RETURNING`) e recuperação de notificações deixadas por um crash.
- `/health` com `pending_notifications`, `failed_deliveries` e `dlq_messages`; contrato,
  `architecture.md`, Dados_Seed (tabela 17), compose e `.env.example` atualizados.
- Testes unitários e de integração (incluindo falha depois do commit → retry → uma notificação),
  testes de mutação e simulação com o compose dos 5 cenários em `docs/failure-simulation.md`.
- Depois: resumo de todas as issues; explicou a privacidade das subscrições, a exposição da API e a
  origem do formato JWT (decisão D3 do João Canais); listou o que pode mudar com o trabalho dos
  colegas; verificou os PRs abertos no GitHub (#49, #53, #54, #56) e os conflitos esperados;
  comparou os valores de autonomia/tempo com os dos colegas e preencheu LOG-033 a LOG-037 em cada
  ramo, levando as alterações para os ramos seguintes com merges.

## Erros / problemas encontrados

- Uma substituição automática alterou o `Scan` errado na store (corrigido; detetado pelos testes).
- A imagem `rabbitmq:4.1` sem management falha no arranque nesta máquina (`.erlang.cookie:
  eacces`), o que parecia um erro de DNS; os testes de integração locais passaram a usar o RabbitMQ
  do compose.
- O plano dizia que um retry ocupava só um slot do prefetch; na verdade as mensagens são tratadas
  uma a uma e um retry pausa a fila até 7,5 s (corrigido no código e na documentação).
- Na revisão, o agente detetou que o browser ainda não consegue chamar o Notification (sem CORS e
  com o proxy do Vite a enviar `/api` para o Core); o PR #53 do João Canais resolve o mesmo
  problema para o Ticketing com um proxy `/ticketing`. Fica para decisão da equipa.
- O agente afirmou numa resposta que a Sofia tinha corrigido a redação de AGENTS.md na #30; ao
  rever a conversa, confirmou que foi o próprio agente.

## Evidência

- Commits `ab13016` e `a90ec77` no ramo `feature/M3-notification-fault-tolerance` (local, ainda sem
  push nem PR)
- Spec `.ai/sdd/specs/014-m3-notification-fault-tolerance/`, `docs/failure-simulation.md`

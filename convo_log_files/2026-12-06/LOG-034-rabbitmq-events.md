---
id: LOG-034
date: 2026-12-06
member: Sofia Saraiva
phase: Implementação / Mensageria
task: Issue #31 (Tarefa 26, NFR6) - RabbitMQ, contratos dos eventos, publishers e consumer (spec 011)
tool: Claude Code (Opus 5.5)
autonomy: 70%
human_minutes: 60
pull_requests: []
---

# RabbitMQ, contratos dos eventos, publishers e consumer

## Prompts (texto integral do membro)

1. > dont push right now, commit and lets start working on the next issue
2. > for the compose file i need to test it and cant wait around for it, note that we changed it. 2 yes, 3 i think the designs in design.md are confirmed. 4 accecpt it and note it. i read the spec files you can start
3. > commit and start the next issue

## Decisões humanas

Respostas às 4 questões abertas da spec 011:

1. O `deploy/docker-compose.local.yml` é reescrito agora (para testar a issue) e os Dockerfiles do
   Ticketing e do Notification são preenchidos; avisar o Rodrigo (tarefas 5 e 6).
2. Publisher do Ticketing: sim, criado mas não ligado à compra/expiração (avisar o João Canais).
3. Payloads dos eventos: os campos do `design.md` ficam confirmados.
4. Sem outbox: limitação aceite e documentada (um evento publicado com o broker em baixo perde-se;
   a alteração de negócio fica gravada).

Spec lida e aprovada antes da implementação.

## O que o agente fez

- `contracts/events/`: JSON Schema do envelope, da base das perturbações e dos 6 eventos
  (`TripDelayed`, `TripCancelled`, `TripDiverted`, `DisruptionResolved`, `TicketPurchased`,
  `TicketExpired`), com um exemplo válido de cada em `examples/`.
- Topologia: exchange topic `metro.events` (routing key = tipo do evento), fila
  `notification.events`, DLX `metro.events.dlx` → `notification.events.dlq`.
- Publishers no Core e no Ticketing (`internal/events`): confirmação do broker, timeout de 2 s,
  mensagens persistentes, tipos de payload testados contra os exemplos do contrato.
- Consumer no Notification: ack manual, prefetch 10, mensagens inválidas para a DLQ, reconexão com
  backoff (1 s a dobrar até 30 s); `/health` mostra o estado do broker e continua 200 (NFR1).
- Compose local com RabbitMQ 4.1 (management), Core, Ticketing e Notification; Dockerfiles do
  Ticketing e do Notification; `.env.example`.
- CI: job `integration-broker` com RabbitMQ real; testes de integração com a tag `integration`.
- Secção "Messaging" em `docs/architecture.md`, incluindo a limitação sem outbox.
- Teste manual com o compose: evento consumido, mensagem inválida na DLQ, reconexão cerca de 8 s
  depois de reiniciar o broker.

## Erros / problemas encontrados

- `rabbitmq:3.13-management` falha no arranque nesta máquina (`.erlang.cookie: eacces`); passou a
  `rabbitmq:4.1-management` (desvio registado na spec).
- O utilizador `guest` só aceita ligações de localhost; o CI usa uma conta `ci/ci`.
- Uma mensagem de teste na DLQ desapareceu após reiniciar o broker: tinha sido enviada sem a flag
  persistente. Confirmado que uma mensagem persistente sobrevive; documentado.
- Aspas da shell partiram um publish pela API de gestão (`not_json`); o corpo passou a ser escrito
  num ficheiro.
- A geração de testes do publisher deixou um marcador `_OTHER` (corrigido); um teste do consumer
  falhou porque a cópia no contentor não tinha `contracts/` (passou a copiar o repositório todo);
  ficheiros precisaram de `gofmt`.

## Evidência

- Commits `1ee3426` e `7568a8d` no ramo `feature/M3-rabbitmq-events` (local, ainda sem push nem PR)
- Spec `.ai/sdd/specs/011-m3-rabbitmq-events/`

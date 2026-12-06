---
id: LOG-036
date: 2026-12-06
member: Sofia Saraiva
phase: Implementação / Backend
task: Issue #28 (Tarefa 28, FR20, AM-12, AM-15) - match e deduplicação de notificações (spec 013)
tool: Claude Code (Opus 5.5)
autonomy: 75%
human_minutes: 40
pull_requests: []
---

# Match de eventos com passageiros e deduplicação

## Prompts (texto integral do membro)

1. > commit and start the next issue.
2. (respostas às perguntas do agente, por escolha de opções)

   > "#28: to ignore repeated events (same event_id delivered twice), Notification needs a new `processed_events` table that isn't in the 17-table model. Approve it?"="Approve the table (Recommended)", "#28: when a DisruptionResolved event arrives, who gets the 'resolved' notification?"="Same people, same preference (Recommended)", "#28: which language should the notification title and message use?"="English (Recommended)", "#28: FR9 (notify ticket holders) depends on IN-01, still open. Also, should this spec add GET /api/notifications so passengers (and the demo) can read their notifications?"="FR9 out, add read API (Recommended)"
3. > i read the spec files, you can start
4. > commit and start the next issue

## Decisões humanas

1. Nova tabela `processed_events` (fora do modelo de 17 tabelas) aprovada.
2. `DisruptionResolved`: notifica as mesmas pessoas, filtrado pela preferência do tipo original.
3. Textos das notificações em inglês (MI-09).
4. FR9 fica de fora até a equipa decidir IN-01; `GET /api/notifications` entra nesta spec.

Spec lida e aprovada antes da implementação.

## O que o agente fez

- Migração 0002: `notifications` (`deduplication_key` UNIQUE, CHECKs de canal e estado) e
  `processed_events` (`event_id` como chave primária).
- Matcher ligado ao consumer: valida o payload, encontra subscritores ativos da linha, paragens,
  viagem-modelo ou instância (um passageiro conta uma vez), aplica as preferências e grava o
  `event_id` e as notificações numa só transação com `ON CONFLICT DO NOTHING`; entrega in-app ou
  email simulado (log) e marca `SENT`. Eventos de bilhetes só ficam registados.
- `GET /api/notifications` (só PASSENGER, só as próprias) e contrato atualizado.
- Testes: mesmo evento 3 vezes e 20 vezes em concorrência → uma notificação; dois eventos da mesma
  perturbação → uma; payload inválido → nada gravado; preferências e canal respeitados; teste de
  integração com RabbitMQ real (evento publicado duas vezes → uma notificação). Testes de mutação
  (retirar o UNIQUE ou ignorar preferências fazem os testes falhar). Execução manual no compose.

## Erros / problemas encontrados

- Um teste antigo assumia uma só migração (passou a contar os ficheiros).
- Os testes de integração de pacotes diferentes consumiam a mesma fila em paralelo; o job de CI
  passou a usar `go test -p 1`.
- O script do teste manual lia o exemplo em cp1252 e estragou os acentos de uma notificação;
  corrigido o script e confirmado que o serviço guarda UTF-8 corretamente.
- Os testes de integração pareciam falhar por DNS; a causa real (descoberta na #32) era o broker de
  teste `rabbitmq:4.1` sem management a falhar no arranque.
- Dois ficheiros precisaram de `gofmt`.

## Evidência

- Commits `cb428c9` e `0068f70` no ramo `feature/M3-notification-matching` (local, ainda sem push
  nem PR)
- Spec `.ai/sdd/specs/013-m3-notification-matching/`

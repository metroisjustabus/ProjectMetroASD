---
id: LOG-035
date: 2026-12-06
member: Sofia Saraiva
phase: Implementação / Backend
task: Issue #30 (Tarefa 27, FR18, FR19) - subscrições e preferências no Notification (spec 012)
tool: Claude Code (Opus 5.5)
autonomy: 75%
human_minutes: 40
pull_requests: []
---

# Subscrições e preferências de notificação

## Prompts (texto integral do membro)

1. > commit and start the next issue
2. (respostas às perguntas do agente, por escolha de opções)

   > "#30: Dados_Seed's `subscriptions` table has no status column, but MI-07 forbids hard-deleting business records. How should a passenger 'remove' a subscription?"="Add is_active + removed_at (Recommended)", "#30's criteria say passengers can 'alterar' (change) subscriptions. How should changing work?"="PUT replaces the target (Recommended)", "#30: what should happen when a passenger subscribes to something they're already subscribed to?"="Return existing, 200 (Recommended)", "#30: confirm two points: (a) the Web App calls Notification's REST API directly (AGENTS.md 3.2 only names Core/Ticketing), and (b) Notification does not ask Core whether a line/stop/trip id exists, only checks it's a UUID."="Yes to both (Recommended)"
3. > why two separate databases?
4. > i read the spec files, you can start
5. > commit

## Decisões humanas

1. Remover uma subscrição: colunas `is_active` + `removed_at` (sem apagar, MI-07).
2. Alterar: `PUT /api/subscriptions/{id}` substitui o alvo.
3. Subscrever de novo o mesmo alvo devolve a subscrição existente com 200 (idempotente).
4. A Web App chama o Notification diretamente por REST (AGENTS.md §3.2 atualizado como decisão da
   Sofia); o Notification só valida o formato UUID dos ids, sem consultar o Core.

Spec lida e aprovada antes da implementação.

## O que o agente fez

- Explicou porque cada serviço tem a sua base de dados (AGENTS.md §3.1, isolamento de falhas).
- Contrato `contracts/openapi/notification.yaml`.
- Base de dados SQLite própria, migração 0001: `subscriptions` (com `is_active`/`removed_at` e
  índice único parcial para uma subscrição ativa por alvo) e `notification_preferences`.
- API `GET/POST /api/subscriptions`, `PUT/DELETE /api/subscriptions/{id}`,
  `GET/PUT /api/preferences`: só PASSENGER; o user id vem sempre do JWT (formato D3 do Ticketing);
  subscrições de outro passageiro respondem 404 (a verificação do dono está no próprio `UPDATE`).
- `/health` verifica a base de dados; `Preferences.Wants` preparado para a #28.
- Testes de domínio, store e API (401/403, ciclo completo, privacidade, 15 inputs inválidos, 409,
  20 pedidos concorrentes → uma linha) e testes de mutação (retirar o filtro de dono ou o índice
  único faz os testes falhar). Execução manual no compose com tokens gerados.

## Erros / problemas encontrados

- O agente escreveu primeiro em AGENTS.md §3.2 que a decisão tinha sido confirmada pela equipa; o
  próprio agente corrigiu para "decided by Sofia" (só a Sofia decidiu; a equipa tem de ser avisada).
- Um teste de token expirado dependia do relógio real (passou a usar o relógio do teste).
- Uma edição automática do compose pôs o volume dentro de `ports` (corrigido).
- Dois ficheiros precisaram de `gofmt`. A chave HS256 deve ter ≥ 32 caracteres fora de testes
  locais (nota no `.env.example`).

## Evidência

- Commits `9e312da` e `eaf91ab` no ramo `feature/M3-notification-subscriptions` (local, ainda sem
  push nem PR)
- Spec `.ai/sdd/specs/012-m3-notification-subscriptions/`

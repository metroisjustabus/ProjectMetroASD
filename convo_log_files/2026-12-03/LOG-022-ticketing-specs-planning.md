---
id: LOG-022
date: 2026-12-03
member: João Canais
phase: Planeamento / SDD
task: 18, 23, 24, 25, 33 (issues #27, #23, #29, #33, #38)
specs: [003-ticketing-purchase-expiry, 004-ticketing-validation, 005-ticketing-occupancy, 006-webapp-ticket-store-wallet, 007-ai-metrics-analysis]
tool: Claude Code (Opus 5.5)
autonomy: POR COMPLETAR
human_minutes: POR COMPLETAR
---

# Specs SDD das tarefas do João Canais

## Prompts (texto integral do membro)

1. > quero que faças entao as tasks do joao canais, o que acontece tens de cumprir com o que ficou decido a nivel de AI documentation e de git hub, cumprir com tudo o que esta do cumentado, onde tens de registar todos os prompts, tudo

## Contexto dado ao agente

`AGENTS.md`, `docs/GITHUB_GUIDELINES.md`, `docs/requirements.md` (FR10–FR17, NFR1–NFR3,
AM-03..AM-07), `docs/planning/Dados_Seed.md`, `docs/planning/Plano_Tarefas.md`,
`docs/seed/03-tarifario.md`, `docs/seed/04-ocupacao.md`, `docs/architecture.md`,
`.ai/steering/*`, template `.ai/sdd/specs/000-feature-example/`.

## O que o agente fez

- Leu as regras: `AGENTS.md` §7 proíbe código de produção antes de `tasks:approved`, e só um
  humano promove uma fase a `*:approved`.
- Criou 5 specs com `idea.md` e `plan.md`, `.status` = `plan:draft`:
  003 compra/carteira/expiração (#23), 004 validação idempotente (#29), 005 ocupação (#33),
  006 loja e carteira na web app (#27), 007 análise de métricas de IA (#38).
- Listou 19 decisões em aberto (D1–D19) com recomendação, sem as decidir (`AGENTS.md` §9.1).
- Parou à espera de aprovação humana.

## Erros / problemas encontrados

- Inconsistências na documentação que bloqueiam a implementação: `price` DECIMAL vs
  `price_cents`; `ticket_types` sem `code`; ausência de coluna de idempotência em
  `passenger_tickets`; posse de `trip_occupancy` (Ticketing vs Core); formato do JWT.
- Dependências de outros membros ainda não feitas: login/JWT (tarefa 15, Rafa), API da rede /
  trip instances (tarefa 20, Rafa), RabbitMQ (tarefa 26, Sofia), utilizadores seed (tarefa 10).

## Evidência

- Ramo `feature/M3-ticketing-specs`; commit e PR a acrescentar quando existirem.

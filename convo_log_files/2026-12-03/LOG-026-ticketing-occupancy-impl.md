---
id: LOG-026
date: 2026-12-03
member: João Canais
phase: Implementação / Backend
task: 24 — Calcular ocupação dinamicamente (issue #33)
spec: 005-ticketing-occupancy
tool: Claude Code (Opus 5.5)
autonomy: POR COMPLETAR
human_minutes: POR COMPLETAR
---

# Implementação da spec 005 (ocupação dinâmica)

## Prompts (texto integral do membro)

1. > agora faz as 5 tasks documentando fazendo tudo em 5 branchs tudo bem
2. Respostas às perguntas do agente: `Aprovo as 5` (tasks), `Todos da develop` (branches),
   `Docker (Recomendado)` (testes Go).
3. > feature/M3-ticketing-specs este branch é suposto anexares as informações de cada branch em cada branch e eliminares este branch feature/M3-ticketing-specs

## O que o agente fez

- Ramo `feature/M3-ticketing-occupancy` criado da `develop`; a ocupação é atualizada dentro
  da transação da validação, por isso o ramo da tarefa 23 (PR #51) foi integrado por merge.
  A spec 005 vem só neste ramo.
- T1–T6: migração `0003` (`trip_occupancy`), `domain.Occupancy` (limites 50 % / 90 %,
  aritmética inteira, limitado a 0..max), recálculo a partir do `COUNT` das validações
  `ACCEPTED` na mesma transação (sem contador que se desvie), ajuste manual STAFF,
  `GET /api/occupancy` (1 a 100 ids) e `GET /api/occupancy/{id}` públicos, `trip_full` na
  resposta da validação (também nas repetições), variáveis `DEFAULT_MAX_CAPACITY`,
  `OCCUPANCY_MEDIUM_PCT`, `OCCUPANCY_FULL_PCT` validadas no arranque, contrato atualizado.
- Testes (`go test -race ./...` em `golang:1.23`, 6 pacotes verdes): limites 39/40/71/72/80,
  limitação abaixo de 0 e acima do máximo; ACCEPTED conta uma vez, DUPLICATE, REJECTED e
  repetição não contam; 72/80 fica FULL e a validação é aceite com `trip_full: true`;
  PASSENGER no ajuste → 403; 101 ids → 400.

## Erros / correções

- Erro do agente apanhado pelos testes: a primeira versão recalculava a ocupação **antes** de
  gravar a validação, por isso a validação nova não contava (3 testes falharam). Corrigido
  passando o recálculo para depois do `INSERT`, ainda dentro da mesma transação.
- Os testes HTTP da validação passaram a usar um logger silencioso (ruído no output).

## Fora do âmbito

As linhas de `docs/seed/04-ocupacao.md` precisam dos ids das viagens do Core; ficam para o
seed do Core (tarefas 12/20), como previsto no design.

## Evidência

Ramo `feature/M3-ticketing-occupancy`; commit `fa4ff9c`; PR #52 para `develop` (sem merge).

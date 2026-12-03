---
id: LOG-025
date: 2026-12-03
member: João Canais
phase: Implementação / Backend
task: 23 — API de validação idempotente (issue #29)
spec: 004-ticketing-validation
tool: Claude Code (Opus 5.5)
autonomy: POR COMPLETAR
human_minutes: POR COMPLETAR
---

# Implementação da spec 004 (validação idempotente)

## Prompts (texto integral do membro)

1. > agora faz as 5 tasks documentando fazendo tudo em 5 branchs tudo bem
2. Respostas às perguntas do agente: `Aprovo as 5` (tasks), `Todos da develop` (branches),
   `Docker (Recomendado)` (testes Go).
3. > feature/M3-ticketing-specs este branch é suposto anexares as informações de cada branch em cada branch e eliminares este branch feature/M3-ticketing-specs

## O que o agente fez

- Ramo `feature/M3-ticketing-validation` criado da `develop`. A validação usa as tabelas e o
  código da compra, por isso o ramo da tarefa 22 (PR #50) foi integrado por merge; a spec 004
  vem só neste ramo (antes estava no ramo das specs, que foi apagado).
- T1–T7: migração `0002` (`ticket_validations` com `idempotency_key UNIQUE` e `request_hash`,
  `known_trips`), regra `domain.Validate`, cliente do Core (`GET /api/trips/{id}`, 2 s por
  tentativa, 3 tentativas, espera 100 ms → 200 ms, cache `known_trips`), `store.ValidateTicket`
  numa só transação `BEGIN IMMEDIATE`, `POST`/`GET /api/validations` (STAFF), contratos
  `ticketing.yaml` e `core.yaml` (proposta a confirmar com a tarefa 20).
- Testes (`go test -race ./...` em `golang:1.23`, 6 pacotes verdes): mesmo pedido 2 vezes e 20
  concorrentes → 1 linha e 1 desconto; mesma chave com outro pedido → 409; corrida pela última
  viagem com chaves diferentes → 1 ACCEPTED, 1 REJECTED(NO_JOURNEYS_LEFT), bilhete a 0 e
  EXPIRED; DUPLICATE na mesma viagem sem desconto; REJECTED(EXPIRED); Core falso com 200, 404
  (sem nova tentativa), 5xx (com nova tentativa) e lento (3 tentativas e falha); Core em baixo
  aceita só viagens já confirmadas, senão 503 sem guardar nada.

## Falha deliberada (T7) — resultado real

O desconto da viagem foi passado para fora da transação (depois do `COMMIT`). Em 10 execuções
do teste da corrida pela última viagem: 8 deram `accepted=2 rejected=0` e 2 deram
`remaining=0 status=ACTIVE` — o teste falhou sempre. Código reposto; testes verdes.

## Decisões / limitações a rever

- `reason` não é guardado (D9); numa repetição é recalculado a partir do bilhete.
  `remaining_journeys` na repetição é o valor atual do bilhete, não o do momento original.
- `trip_full` fica `false` até à spec 005 (ocupação), que preenche este campo.
- Sem `CORE_URL` o serviço arranca (NFR1) e só aceita viagens que já estejam na cache.

## Evidência

Ramo `feature/M3-ticketing-validation`; commit `3aa4f78`; PR #51 para `develop` (sem merge).

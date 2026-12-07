---
id: LOG-024
date: 2026-12-03
member: João Canais
phase: Implementação / Backend
task: 22 — Compra e expiração de bilhetes (issue #23)
spec: 003-ticketing-purchase-expiry
tool: Claude Code (Opus 5.5)
autonomy: POR COMPLETAR
human_minutes: POR COMPLETAR
---

# Implementação da spec 003 (compra, carteira e expiração)

## Prompts (texto integral do membro)

1. > agora faz as 5 tasks documentando fazendo tudo em 5 branchs tudo bem
2. Respostas às perguntas do agente:
   - aprovação dos `tasks.md`: `Aprovo as 5`
   - branches: `Todos da develop`
   - testes Go: `Docker (Recomendado)`

3. Pedido a meio da implementação (texto integral):
   > feature/M3-ticketing-specs este branch é suposto anexares as informações de cada branch em cada branch e eliminares este branch feature/M3-ticketing-specs

   → Este ramo fica só com a spec 003 e com os registos LOG-020 a LOG-022 (que estavam no ramo
   das specs). O agente tentou refazer o histórico do ramo com `git push --force`, mas a
   ferramenta bloqueou a ação; em vez disso, um commit novo retira as specs 004–007 (o
   histórico antigo mantém-se). Cada uma das specs 004–007 vai no ramo da sua tarefa.

## O que o agente fez

- Registou a aprovação nas specs 003–007 (`tasks:approved`, commit `e81d08a`).
- Ramo `feature/M3-ticketing-purchase` criado da `develop`, com o ramo das specs integrado por merge (`da56d88`); depois, a pedido do membro, as specs 004–007 foram retiradas deste ramo e cada uma vai no ramo da sua tarefa.
- Implementou T1–T9: `go.mod` (gin v1.10.0, modernc.org/sqlite v1.34.5, golang-jwt/jwt/v5 v5.2.1,
  google/uuid v1.6.0, todas compatíveis com Go 1.23), migração `0001`, executor de migrações,
  regras de domínio, seed T1–T4 idempotente (ids UUID v5 estáveis), compra idempotente,
  carteira, job de expiração, JWT HS256 + papel, `/health`, logs JSON, `main.go`, contrato
  `contracts/openapi/ticketing.yaml`, passos de CI e `Dados_Seed.md` (`price_cents`, `code`).
- Testes corridos em Docker (`golang:1.23`, Go não está instalado no Mac):
  `gofmt -l` vazio, `go vet` limpo, `go test -race ./...` verde em 5 pacotes. Inclui o mesmo
  pedido duas vezes e 20 pedidos concorrentes com a mesma chave → 1 bilhete.
- Arranque real: `/health` → `{"status":"ok"}`, `/api/ticket-types` → 4 tipos, `POST /api/tickets` sem token → 401.

## Falha deliberada (T9) — resultado real

1. Sem a chave `PRIMARY KEY` em `purchase_requests.idempotency_key` (a pesquisa da chave
   mantém-se): os testes **continuam a passar**. Com `BEGIN IMMEDIATE` e uma só ligação de
   escrita, as transações já são serializadas e a pesquisa encontra sempre a chave.
2. Sem a chave e sem a pesquisa: o teste concorrente e o de pedido duplicado **falham**
   (bilhetes diferentes para a mesma chave).
3. Com a chave e sem a pesquisa: os testes **falham** com `UNIQUE constraint failed`, ou seja,
   a restrição na base de dados impede sozinha o segundo bilhete.
Ficheiros restaurados; testes verdes outra vez. Conclusão: a spec previa que (1) fizesse o
teste falhar; não faz. A proteção é dupla (restrição + pesquisa na mesma transação), como pede
o `AGENTS.md` §4.2.

## Erros / correções

- `go mod tidy` tentou subir gin para v1.12.0 e jwt para v5.4.0, que exigem Go ≥ 1.25;
  versões fixadas à mão nas compatíveis com Go 1.23.
- Decisão não prevista na spec: sem `JWT_SECRET` o serviço arranca (NFR1) e os endpoints
  protegidos respondem 401, com aviso no log.
- Acrescentado `*.db` ao `.gitignore` (bases SQLite locais não vão para o git).

## Evidência

Ramo `feature/M3-ticketing-purchase`; commit `161bc13`; PR #50 para `develop` (sem merge).

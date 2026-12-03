---
id: LOG-027
date: 2026-12-03
member: João Canais
phase: Implementação / Frontend
task: 17 — Loja e carteira de bilhetes (issue #27)
spec: 006-webapp-ticket-store-wallet
tool: Claude Code (Opus 5.5)
autonomy: POR COMPLETAR
human_minutes: POR COMPLETAR
---

# Implementação da spec 006 (loja e carteira na web app)

## Prompts (texto integral do membro)

1. > agora faz as 5 tasks documentando fazendo tudo em 5 branchs tudo bem
2. Respostas às perguntas do agente: `Aprovo as 5` (tasks), `Todos da develop` (branches),
   `Docker (Recomendado)` (testes Go).
3. > feature/M3-ticketing-specs este branch é suposto anexares as informações de cada branch em cada branch e eliminares este branch feature/M3-ticketing-specs

## O que o agente fez

- Ramo `feature/M3-webapp-ticket-store` criado da `develop` só com a spec 006 (o frontend não
  precisa do código Go; fala com o Ticketing pelo contrato).
- T1–T6: Vitest 2.1, Testing Library (React 15.0.7, jest-dom) e jsdom como dependências de
  desenvolvimento (D17); `npm test`; `src/auth.js` (lê o JWT; a tarefa 14 trata do login);
  cliente `src/api/ticketing.js` (5 s, `ServiceUnavailableError`, `ApiError`); loja com preços
  em euros, validade e "Ilimitado"; `usePurchase` com uma `Idempotency-Key` por tentativa,
  reutilizada nas repetições e limpa após sucesso, botão bloqueado durante o pedido;
  carteira Ativos/Expirados com horas de `Europe/Lisbon`; mensagem "Bilhetes temporariamente
  indisponíveis" sem afetar o resto da app; navegação simples em `App.jsx`; proxy
  `/ticketing` no Vite; `npm test` no CI.
- Testes: 19 verdes em Node 25 (local) e Node 20 (Docker, igual ao CI); lint limpo; build OK.
- T7 sem browser: serviço Ticketing (ramo da tarefa 22) + servidor Vite; compra pelo proxy
  `/ticketing` duas vezes com a mesma chave → 201 e 200; carteira com 1 bilhete.
  **Faltam as capturas de ecrã**, que o agente não consegue tirar; por isso a spec fica em
  `implementation:in-progress`.

## Erros / correções

- Node 25 local tem um `localStorage` global experimental que estraga o do jsdom; os testes
  locais correm com `NODE_OPTIONS=--no-experimental-webstorage` (o CI usa Node 20, sem o
  problema).
- Erro do agente nos testes: `beforeEach(() => fn.mockClear())` devolve o próprio mock e o
  Vitest chama a função devolvida no fim de cada teste, o que lançava o erro do mock e fazia
  falhar 2 testes. O agente perdeu tempo a suspeitar do Node e do Vitest antes de encontrar a
  causa; corrigido com chavetas no `beforeEach`.
- O lint (`react-hooks/set-state-in-effect`) recusou `setState` síncrono no efeito; o
  carregamento passou para os callbacks do pedido, com um contador para "Tentar de novo".
- Testing Library React 16 exige `@testing-library/dom` à parte; usada a 15.0.7 para não
  acrescentar uma dependência fora da spec.
- O primeiro commit do registo falhou porque a pasta `convo_log_files/2026-12-03/` não existia
  neste ramo; refeito.

## Nota para produção

A imagem atual (Core a servir a web app) não encaminha `/ticketing`; até as imagens serem
separadas (tarefa 05), as páginas de bilhetes mostram "indisponível" em produção, ou é preciso
compilar com `VITE_TICKETING_URL`.

## Evidência

Ramo `feature/M3-webapp-ticket-store`; commit `ff5d905`; PR #53 para `develop` (sem merge).

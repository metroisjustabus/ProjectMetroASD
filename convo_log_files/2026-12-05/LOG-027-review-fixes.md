# LOG-027 — correções da revisão do PR #53

- **Data:** 2026-12-05
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompt (redação revista)

> Todos os PRs já receberam comentários de revisão. Lê os comentários e faz as correções, por favor.

## Comentários lidos (revisão de Rafasta236)

Revisão com pedido de alterações:
1. `usePurchase.js`: a tentativa pendente perde a Idempotency-Key ao sair da loja; ao voltar depois de um erro, a segunda tentativa envia uma chave nova e pode criar outro bilhete.
2. `ticketing.js`: no deploy atual o Core devolve 200 com HTML para `/ticketing/api/ticket-types`; a falha a ler o JSON vira `null` e a loja fica presa em «A carregar bilhetes…». Mostrar «Bilhetes temporariamente indisponíveis».
3. `ticketing.js`: o temporizador é limpo quando chegam os cabeçalhos; se o corpo demorar, o pedido passa dos 5 s.

## Resposta / o que foi feito

1. A tentativa pendente fica em `sessionStorage` (`metro.pendingPurchase`, por utilizador) e é apagada após sucesso.
2. Resposta 2xx que não é JSON → `ServiceUnavailableError` → mensagem de indisponível.
3. O temporizador só é limpo depois de ler o corpo.
4 testes novos; os 4 falham com o código anterior. 24 testes verdes localmente e em Node 20 (Docker, `npm ci`); `eslint` sem erros. Commit `3e505a1`.

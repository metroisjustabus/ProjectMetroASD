# LOG-123 — Tentativas de login e contagem do bloqueio (spec 038)

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

> Redação revista; não é uma transcrição literal (ver LOG-083).

## Pedido

"faz um pr logo no develop sobre uma coisa, mete quantas tentativas faltam para bloquear, e se bloquear mete o timer de 15 min visivel"

## O que o agente fez

1. Leu o limitador do Core: 5 tentativas por email e 30 por IP, numa janela fixa de 15 min.
2. Escreveu a spec 038 e pediu aprovação. João Canais aprovou-a e manteve a janela fixa.
3. Implementou o Core, o contrato e a WebApp, com testes.
4. Confirmou o comportamento no browser, na stack local.

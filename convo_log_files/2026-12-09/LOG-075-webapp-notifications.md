# LOG-075 — Notificações do passageiro na WebApp (spec 025, #62)

- **Data:** 2026-12-09
- **Membro:** João Canais (tarefa da issue #62, atribuída a sofiass17, feita a pedido do membro)
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompts (texto integral)

1. "ja esta, da pr das tasks da sofia tambem que dizes que falta fazer como fizeste com as outras"
2. "aprovo da pr" (specs 024 e 025)

## Resultado

- Core: `GET /api/notification/notifications` (sessão do passageiro → Notification com token de serviço).
- WebApp: secção "Your notices" na página Alerts, com estados de carregamento, vazio e erro com "Try again".
- Verificação no Chrome com a stack local (#100 + esta branch): o atraso registado pelo staff aparece como aviso. Capturas: `LOG-075-notices.png`, `LOG-075-notices-down.png`.
- Achado: #100 e #102 têm conflitos entre si (auth.go, core.yaml, AI_LOGS.md); a resolução mantém os dois lados.

# LOG-075 — Notificações do passageiro na WebApp (spec 025, #62)

- **Data:** 2026-12-09
- **Membro:** João Canais (tarefa da issue #62, atribuída a sofiass17, feita a pedido do membro)
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompts (redação revista)

1. "Já está. Abre também PRs para as tarefas da Sofia que indicaste como em falta, tal como fizeste com as outras."
2. "Aprovado; abre os PRs." (specs 024 e 025)

## Resultado

- Core: `GET /api/notification/notifications` (sessão do passageiro → Notification com token de serviço).
- WebApp: secção "Your notices" na página Alerts, com estados de carregamento, vazio e erro com "Try again".
- Verificação no Chrome com a stack local (#100 + esta branch): o atraso registado pelo staff aparece como aviso. Capturas: `LOG-075-notices.png`, `LOG-075-notices-down.png`.
- Achado: #100 e #102 têm conflitos entre si (auth.go, core.yaml, AI_LOGS.md); a resolução mantém os dois lados.

## Continuação: integrar o trabalho da Sofia

3. Pergunta do agente: a Sofia já tinha o #62 no ramo `feature/M3-webapp-notifications` (spec 015, sem PR). Resposta do membro: "Parte do trabalho da Sofia, integra as alterações dela e acrescenta o que for necessário para ficar completo."

- Ramo novo `feature/M3-webapp-notifications-complete` = este trabalho + merge do ramo da Sofia (o ramo dela não foi alterado).
- A página Notifications dela fica; passa a pedir via Core com a sessão; sai o proxy do Vite e a secção duplicada em Alerts.
- A entrada de log dela (LOG-038, número já usado) passa a LOG-076.
- Captura: `LOG-075-notifications-page.png`.

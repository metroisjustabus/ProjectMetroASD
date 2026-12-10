# LOG-023 — design na develop e regra no AGENTS.md

- **Data:** 2026-12-07
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompt (redação revista)

> Faz merge do PR do design para a main e acrescenta ao AGENTS.md que todas as tarefas de frontend devem seguir o design aí descrito.

## Resposta / o que foi feito

- O PR #49 apontava para a `develop` e o ramo vinha de uma `develop` antiga: fazer merge dele na
  `main` levava 13 commits antigos da `develop`. Criado o ramo `feature/M3-design-to-main` a partir
  da `main`, com os 3 commits do design aplicados sem conflitos (`5ec14af`, `62f97d9`, `d06711e`).
- `AGENTS.md`: `design/` acrescentado às fontes de verdade, nota na stack do frontend e regra 9.6
  (toda a tarefa de frontend segue `design/README.md` e `design/index.html`; desvios precisam de
  aprovação humana).
- Aberto o PR #64 para a `main`; a meio, o membro pediu: «Integra antes na develop, por favor.». O PR passou a
  apontar para a `develop`, a `develop` foi integrada no ramo (conflito só em `docs/AI_LOGS.md`,
  resolvido com o LOG-023 na ordem certa) e o merge foi feito na `develop` a pedido do membro.
  O PR #49 fica substituído pelo #64.

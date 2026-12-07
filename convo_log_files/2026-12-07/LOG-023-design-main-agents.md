# LOG-023 — design na main e regra no AGENTS.md

- **Data:** 2026-12-07
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompt (texto integral)

> da merge do pr do design para a main e mete no agents.md que sempre que for uma task de frontend usar o design aí descrito

## Resposta / o que foi feito

- O PR #49 apontava para a `develop` e o ramo vinha de uma `develop` antiga: fazer merge dele na
  `main` levava 13 commits antigos da `develop`. Criado o ramo `feature/M3-design-to-main` a partir
  da `main`, com os 3 commits do design aplicados sem conflitos (`5ec14af`, `62f97d9`, `d06711e`).
- `AGENTS.md`: `design/` acrescentado às fontes de verdade, nota na stack do frontend e regra 9.6
  (toda a tarefa de frontend segue `design/README.md` e `design/index.html`; desvios precisam de
  aprovação humana).
- PR para a `main` e merge feitos a pedido explícito do membro.

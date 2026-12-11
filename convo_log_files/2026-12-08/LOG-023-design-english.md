# LOG-023 — design traduzido para inglês

- **Data:** 2026-12-08
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompt (redação revista)

> Traduz todo o design para inglês e faz de seguida o merge para a develop, por favor.

## Resposta / o que foi feito

- `design/index.html`: todos os textos visíveis e `aria-label` em inglês (navegação, planeador,
  estado das linhas, diagramas, mapa, painel de partidas, bilhetes, rodapé); nomes das linhas em
  inglês (Blue, Red, Green, Hospital Line); `lang="en"`; preços com `Intl.NumberFormat('en-IE')`.
  Os nomes das paragens ficam como no seed. Script verificado com `node --check`.
- `design/README.md`: traduzido, com os mesmos tokens.
- PR para a `develop` e merge feitos a pedido explícito do membro.

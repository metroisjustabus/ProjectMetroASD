# LOG-077 — Seletores próprios e paragem por linha (spec 026, #113)

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompts (redação revista)

1. "Cria também componentes próprios de lista de seleção, hora e calendário, em vez dos nativos. Na escolha da paragem, o utilizador seleciona primeiro a linha e só depois vê as paragens dessa linha; a linha em construção não deve estar disponível. Abre um novo PR com este trabalho quando terminares as tarefas em curso."
2. Âmbito escolhido: "Todos no develop (Recommended)"
3. "Aprovado; podes avançar. Cria também a issue."

## Resultado

- Componentes `Select`, `DatePicker`, `TimePicker` e `StopPicker` (linha → paragem; L4 "Under construction" não escolhível), sem dependências novas.
- Trip finder, Network e Staff inspection sem seletores nativos.
- Erros encontrados na verificação no Chrome e corrigidos: regras CSS genéricas de botões (`.app-main :where(button)`, `.app .card button`) sobrepunham-se aos dias do calendário; linha e paragem lado a lado não cabiam no cartão escuro (passaram a empilhar).
- Capturas: `LOG-077-*.png`.

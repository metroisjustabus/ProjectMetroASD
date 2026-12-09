# LOG-077 — Seletores próprios e paragem por linha (spec 026, #113)

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompts (texto integral)

1. "quero tambem que faças um componente de dropdown e tambem o de horas e caendario, nao gosto do nativo, assim na escolhe de paragens escolhe primeiro a linha e depois abre as paragens da linha, a linha em construção nao metas disponivel, abre um novo pr com isto depois de acabares estas"
2. Âmbito escolhido: "Todos no develop (Recommended)"
3. "aprovo avança, cria issue"

## Resultado

- Componentes `Select`, `DatePicker`, `TimePicker` e `StopPicker` (linha → paragem; L4 "Under construction" não escolhível), sem dependências novas.
- Trip finder, Network e Staff inspection sem seletores nativos.
- Erros encontrados na verificação no Chrome e corrigidos: regras CSS genéricas de botões (`.app-main :where(button)`, `.app .card button`) sobrepunham-se aos dias do calendário; linha e paragem lado a lado não cabiam no cartão escuro (passaram a empilhar).
- Capturas: `LOG-077-*.png`.

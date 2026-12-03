---
id: LOG-023
date: 2026-12-03
member: João Canais
phase: Design / WebApp
task: Guia de design visual comum da web app (issue #48)
spec: 008-webapp-design-system
tool: Claude Code (Opus 5.5)
autonomy: POR COMPLETAR
human_minutes: POR COMPLETAR
---

# Design system da web app

## Prompts (texto integral do membro)

1. > alguma das minhas tasks têm frontend?
2. > entao faz tambem um design a ser cumprido com os outros nao???
3. Resposta à pergunta do agente sobre o tipo de design: `Design visual da web app`
4. > agora nao quero que des commit do design, nem metas no git, nao quero nada assim, quero algo que nao pareça AI, algo com uma navbar, cores aplativas com um design e imagens do metrobus, tipo de letra bom, cores aplativas das linhas algo bem feito!
5. > penso que compactaste demasiado os gasto. esta muito mau, parece super AI, quero usar o amarelo, logo do metrobus de coimbra, linhas bem montadas, bonito sem tipo de letra de ai, capricha no design
6. > volta atualizar o link que fiz rewind
7. > [imagem do hero] mete este fundo a branco com um tipo de letr tipo open sans, para ser mais serio
8. > https://gocoimbra.pt/ ainda acho que o tipo de letra e as cores estao muito carregadas, mantendo o conteudo que gostei e mudando so cores tipo de letra , grossura e tamanho de letra baseia te no site
9. > [imagem da barra de topo] retira isto, mete o metro is just a bus a branco e bem feito no autocarro que esta a andqar!
10. > da para partilhar este link para sempre certo?
11. > mete o design numa pasta chamada design
12. > mete dentro do projeto e faz um commit e push num branch que digas que é o design, da pr a todas as tasks com review o rafa
13. > entao fizeste as 5 tasks minhas? deste pr e documentaste tudo bem? tudo em branchs diferentes? um branch extra com uma pasta no root do projectMetroASD com design?
14. > 1. Mover o design para design/ na raiz. faz isto e da um pr com tudo documentado!

## O que o agente fez

- Criou a issue #48 e a spec `008-webapp-design-system` (`idea.md`, `plan.md`, `.status`
  `plan:draft`) com as decisões D20–D24 (CSS próprio sem biblioteca, paleta, semântica de
  estados, fonte do sistema, `react-router-dom`).
- Verificou o contraste WCAG de todos os pares de cores propostos (≥ 4,5:1 em claro e escuro).
  Encontrou que as linhas L3 (verde) e L4 (cinzento) não têm contraste suficiente com texto
  branco (2,58 e 3,36) e definiu texto escuro nesses chips.
- Publicou uma pré-visualização visual privada para a equipa:
  https://claude.ai/artifact/4otfJh6zqSH3mjqLb2aSZs
- Refez a pré-visualização 4 vezes a pedido do membro: (1) versão azul com fontes Outfit/Inter, rejeitada por "parecer AI"; (2) versão amarela com Archivo/Overpass, diagramas de linha com todas as paragens do seed, mapa octilinear, painel de partidas e bilhetes; (3) hero branco com Open Sans; (4) cores, fonte (Parkinsans), pesos e tamanhos retirados do CSS de gocoimbra.pt (`#FAC85A`, `#191428`); barra de topo removida e nome "metro is just a bus" a branco no autocarro.
- Não reproduziu o logótipo oficial do Metrobus de Coimbra (marca de terceiros); criou um logótipo original do projeto e explicou porquê.
- Atualizou D21 (paleta) e D23 (tipografia) da spec 008, que continua em `plan:draft`.
- Copiou a página para `docs/design/index.html` com um `README.md` de tokens (commit `5ec14af`) e abriu o PR #49 para `develop` com o Rafa como revisor.
- A pedido do membro, moveu a pasta para `design/` na raiz (nova pasta de topo, pedida explicitamente, cf. `AGENTS.md` §3.6), acrescentou-a à árvore de `docs/architecture.md` e ao `.dockerignore` (não entra na imagem).
- Nenhum código de produção (a spec está em `plan:draft`).

## Erros / correções

- As duas primeiras versões foram rejeitadas pelo membro (aspeto genérico, "AI").
- A primeira tentativa de ler o CSS de gocoimbra.pt (WebFetch) devolveu só texto; os valores foram lidos dos ficheiros CSS do site com `curl`.
- Na troca de fontes, os atributos SVG `font-family` ficaram sem aspas; corrigido.

## Evidência

Issue #48; ramo `feature/M3-webapp-design-system`; `design/`; commits `5ec14af`, `62f97d9`; PR #49 para `develop` com revisão do Rafa (sem merge).

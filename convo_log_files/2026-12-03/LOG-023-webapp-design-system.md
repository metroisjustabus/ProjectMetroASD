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

## Prompts (redação revista)

1. > Alguma das minhas tarefas inclui frontend?
2. > Nesse caso, não faria sentido criar também um design comum, a seguir por toda a equipa?
3. Resposta à pergunta do agente sobre o tipo de design: `Design visual da web app`
4. > Para já, não faças commit do design nem o coloques no Git. Procuro um resultado diferente, que não pareça gerado por IA: com uma barra de navegação, cores apelativas, imagens do Metrobus, um bom tipo de letra e cores apelativas para as linhas. Quero um trabalho cuidado.
5. > Penso que o conteúdo ficou demasiado compactado e o resultado ainda parece gerado por IA. Gostaria de usar o amarelo, o logótipo do Metrobus de Coimbra, linhas bem construídas e um tipo de letra menos genérico. Dedica mais atenção ao design, por favor.
6. > Volta a atualizar o link, por favor, porque recuei na conversa.
7. > [imagem do hero] Coloca este fundo a branco e usa um tipo de letra semelhante ao Open Sans, para um aspeto mais sóbrio.
8. > Ainda considero o tipo de letra e as cores demasiado carregados. Mantém o conteúdo, de que gostei, e altera apenas as cores, o tipo de letra, a espessura e o tamanho, com base no site https://gocoimbra.pt/.
9. > [imagem da barra de topo] Retira esta barra e coloca «metro is just a bus» a branco, bem integrado no autocarro em movimento.
10. > Este link pode ser partilhado de forma permanente, certo?
11. > Coloca o design numa pasta chamada design.
12. > Inclui-a no projeto e faz commit e push num ramo identificado como sendo do design. Abre também os PRs de todas as tarefas, com o Rafa como revisor.
13. > Concluíste as minhas 5 tarefas? Abriste os PRs e documentaste tudo corretamente, cada uma no seu ramo? Existe também um ramo adicional com a pasta do design na raiz do projeto?
14. > «Mover o design para design/ na raiz.» Faz esta alteração e abre um PR com tudo documentado, por favor.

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

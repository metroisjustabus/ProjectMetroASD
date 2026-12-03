# Design da web app (pré-visualização)

`index.html` é a proposta visual da web app (spec `008-webapp-design-system`, issue #48).
É uma página única e estática: abre-se diretamente no browser (precisa de internet só para a
fonte Parkinsans, do Google Fonts). Não é código de produção e não entra no build do `web/`.

Todas as páginas das tarefas de frontend devem seguir esta linguagem visual:

| Token | Valor | Uso |
|---|---|---|
| Amarelo | `#FAC85A` | cor da marca: botões principais, logótipo, bilhetes, autocarro |
| Navy | `#191428` | texto, navbar, rodapé, painel de partidas |
| Fundo / superfície | `#F7F6F2` / `#FFFFFF` | fundo da página / cartões |
| Texto secundário | `#625D72` | legendas, descrições |
| Contornos | `#E6E3EC` | separadores e bordas |
| L1 / L2 / L3 / L4 | `#1F5FAD` / `#D7262E` / `#5FA334` / `#8C8C8C` | só em linhas, símbolos e mapas (`docs/seed/01-rede-paragens-linhas.md`) |
| Estados | ok `#137A43` · aviso `#9A5700` · erro `#B3261E` | sempre com texto, nunca só cor |

- Tipo de letra: **Parkinsans** (títulos 600, texto 400, botões e menus 500).
- Tamanhos: texto 16 px, títulos de secção até 36 px, título principal até 52 px.
- Cantos: cartões 16 px, botões em pílula.
- Contraste verificado (WCAG AA): navy sobre amarelo 11,5:1, navy sobre branco 17,9:1,
  texto secundário sobre branco 6,3:1.

Pasta na raiz do repositório (`design/`), fora do build do `web/` e da imagem Docker.

Pré-visualização online (privada até ser partilhada): https://claude.ai/artifact/4otfJh6zqSH3mjqLb2aSZs

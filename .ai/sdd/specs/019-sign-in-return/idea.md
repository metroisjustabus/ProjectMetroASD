# Sign in com retorno à ação pretendida

## Fonte

- [Issue #85](https://github.com/metroisjustabus/ProjectMetroASD/issues/85), M3
- FR1, FR10, FR11, IN-02, MI-05, NFR1, NFR2, NFR8
- Responsável: Rafael Gomes
- Prioridade: alta

## Problema

A Home mostra ações de compra e o fluxo de autenticação abre a área Account, sem preservar o tipo de bilhete escolhido. O rodapé só permite abrir My tickets com uma sessão válida. O login e a loja já estão implementados (#20, #27, #77).

## Resultado pretendido

Uma página própria de Sign in reutiliza o login/registo existente. O passageiro recupera a intenção inicial após autenticar-se e, se escolheu um bilhete, vê esse tipo selecionado na loja para confirmar a compra.

## Âmbito

- Navegação a partir de Sign in to buy, Buy ticket e My tickets.
- Retorno para Tickets com o tipo selecionado; My tickets abre Wallet (decisão de Rafael, 2026-12-09).
- Preservar origem do pedido durante login falhado, registo e recarregamento da página de Sign in.
- Respeitar os papéis e manter a consulta pública.

## Fora do âmbito

Alterar os endpoints, o esquema de autenticação, o pagamento ou comprar automaticamente.

## Questões de planeamento

O mecanismo de passagem de intenção e a representação de um tipo escolhido serão definidos no desenho.

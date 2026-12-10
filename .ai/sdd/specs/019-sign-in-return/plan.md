# Plano — Sign in com retorno à ação pretendida

## Objetivo

Resolver a #85 sobre `develop` em `feature/M3-sign-in-return`. Reutilizar a autenticação da spec 010, a loja da spec 006 e o shell da spec 017.

## Decisões propostas para aprovação

1. A página Sign in tem um endereço próprio, aceita apenas os destinos internos conhecidos e um identificador de tipo de bilhete opcional. A intenção pode ser reconstruída ao recarregar a página.
2. Sem sessão, Buy ticket abre Sign in com intenção Tickets; Sign in to buy retém o tipo; My tickets abre Sign in com intenção Wallet. Rafael confirmou Wallet em 2026-12-09.
3. Com sessão PASSENGER, abrir diretamente o destino. Staff autenticado não acede às áreas de passageiro; um login Staff não executa uma ação de compra.
4. Depois do login, a loja apresenta o tipo escolhido de forma identificável e aguarda a ação explícita Buy ticket. Se o tipo deixou de estar disponível, informa o utilizador e apresenta o catálogo.
5. Preservar links públicos, navegação anterior e sessão/CSRF existentes. Sem novos endpoints ou dependências.

## Sequência

1. Aprovar requisitos e desenho da navegação e intenção.
2. Adaptar App, SiteChrome, HomeSections e AuthPanel ao fluxo de Sign in.
3. Adaptar o estado de seleção da TicketStore e tratar o catálogo indisponível.
4. Testar navegação, restauro, login/registo, papéis e compra idempotente existente.
5. Validar no Chromium contra o Core e Ticketing locais e registar evidência.

## Validação

Vitest e Testing Library: visitante, passageiro e Staff; tipo escolhido, login inválido e recarregamento; Wallet, navegação Back e intenção inválida. Confirmar que nenhum login dispara POST de compra; a compra continua a exigir ação explícita e chave idempotente. `npm run lint`, `npm test`, `npm run build`.

## Evidência

Testes, validação visual local, log de IA, PR e CI quando autorizados.

## Critério de conclusão

Os fluxos da #85 funcionam sem alterar a segurança do servidor ou causar regressões na consulta pública.

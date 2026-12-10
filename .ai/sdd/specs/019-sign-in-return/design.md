# Design — Sign in com retorno à ação pretendida

Requisitos aprovados por Rafael em 2026-12-09. SR-01–SR-06. Proposta de design para a #85.

## Navegação

- `/sign-in` é o endereço próprio da página de autenticação, servido pelo fallback SPA já existente no Core. `return=tickets|wallet` e `ticket_type_id=<id>` representam a intenção (o ID só é considerado para Tickets). O código aceita apenas destinos locais conhecidos, nunca um URL arbitrário.
- `routes.js` concentra os caminhos/parse/serialização. App usa a localização real para Sign in, Tickets (`/tickets`), Wallet (`/wallet`) e Account (`/account`); integra os eventos popstate e as rotas de viagem e Staff existentes. Os restantes separadores públicos podem manter a navegação atual.
- As ações da Home, do cabeçalho e rodapé usam o mesmo handler de navegação (destino e opção de tipo), incluindo o retorno Wallet aprovado. Visitantes veem CTAs Buy ticket e My tickets, mas não o conteúdo protegido. Esta alteração da apresentação de CTAs é a decisão da #85 que complementa SH-09 da spec 017.
- Quando a sessão está a ser restaurada, apresentar o estado de carregamento antes de decidir. Com PASSENGER válido, a rota de Sign in com intenção retoma o destino (history.replaceState) e preserva uma seleção no endereço de Tickets. Sem sessão, o formulário permanece. Se o login for STAFF, abrir Account com aviso de que a ação é de passageiro; não abrir áreas protegidas Passenger.
- O logout/expiração na página protegida regressa à Home, conforme SH-09. Ao abandonar o formulário para outro destino, a intenção daquele formulário deixa de ser aplicada. O browser Back e a navegação de Staff/tracking preservam o comportamento existente.

## Componentes e dados

| Componente | Alteração |
|---|---|
| App / routes.js | Orquestração de navegação e intenção validada. |
| SiteChrome / HomeSections | CTAs para Tickets/Wallet e passagem de `t.id` de cada tarifa; visitante é encaminhado para Sign in. |
| AuthPanel | Reutilizar `signIn/signUp`, receber callback de login concluído e mensagem contextual da ação. Erro/registo mantêm a intenção. |
| TicketStore | Receber ID selecionado, procurar correspondência no catálogo, destacar o cartão e apresentar indicação textual/foco acessível. Se não existir, informar e listar o restante catálogo. |
| auth.js / usePurchase | Reutilizar sessão, CSRF e compra existentes; nenhuma alteração ao protocolo nem criação de pedido durante login. |

Não guardar email, password ou JWT na URL. O identificador de tipo é apenas uma referência ao catálogo público. Em caso de catálogo indisponível, manter a intenção para retry.

## Falhas e autorização

- O Core continua a ser a fonte da sessão. Não criar sessão no cliente nem confiar no URL para autorizar conteúdo.
- Nenhuma chamada `POST /api/ticketing/tickets` decorre do retorno automático. O botão explícito usa a chave idempotente já implementada.
- Destinos não reconhecidos tornam-se Account/Home, nunca redirecionamentos externos. Erro de autenticação mantém o endereço de Sign in.

## Validação

Testes App/AuthPanel/HomeSections/TicketStore: visitante em cada CTA, login passageiro/staff, tipo escolhido, sessão restaurada, refresh/Back, erro e destino inválido, login após registo, catálogo ausente/indisponível, nenhuma compra automática. Regressões de navegação de Staff, tracking e rede. Lint, Vitest, build e execução Chromium com autenticação HTTPS e Ticketing reais.

## Ficheiros

`web/src/App.jsx`, `routes.js`, `components/SiteChrome.jsx`, `components/HomeSections.jsx`, `pages/auth/AuthPanel.jsx`, `pages/passenger/TicketStore.jsx`, estilos existentes e testes correspondentes. Sem dependências, endpoints ou migrações novos.

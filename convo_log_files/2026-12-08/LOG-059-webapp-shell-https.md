# LOG-059 — HTTPS para o login e estrutura da WebApp segundo o design

- **Data:** 2026-12-08
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompts (redação revista)

> 1. O login só funciona em HTTPS. O AUTH_WEB_ORIGIN tem de começar por https:// e as cookies são Secure. Na VM de dev e na demo, com http://…:5000, não dá para fazer login sem pôr HTTPS à frente (um certificado local ou um proxy). Isto tem de ficar resolvido antes do vídeo.
>
> Cria um ramo novo onde resolvas este ponto e implementes o frontend previsto no design que ainda falta. Não avances com nada que pertença a tarefas de outros membros. No fim, coloca a aplicação a correr para vermos o resultado.

> (aprovação da spec 017) Aprovar e implementar

## Resposta / o que foi feito

- Ramo `feature/M3-webapp-shell-https` a partir da `develop` (`622b79c`).
- Comparação do design com a WebApp e com as issues atribuídas: linhas, mapa e painel de partidas
  ficam para o #16 (Rafa, PR #75), a faixa de estado para o #22 (Rafa, PR #74), as notificações
  para o #62 (Sofia). O planeador de viagens do hero não tem requisito e não foi feito.
- Spec `017-webapp-shell-https` escrita até `tasks:draft`; o membro aprovou (`tasks:approved`).
- HTTPS: proxy Caddy com certificado da CA interna (`deploy/Caddyfile`) nas stacks local e dev;
  variáveis de autenticação do Core nos compose; `cd.yml` lê `PUBLIC_HOST` e os segredos do
  ambiente `development`; `secrets: inherit` na chamada do CD.
- Frontend: barra de navegação, hero com o autocarro animado e o Live Trip Tracking no cartão
  escuro, rodapé e cartões de bilhete com o estilo do design. Removido o texto de exemplo do M1.
- Erros encontrados e corrigidos durante a execução: regra CSS genérica antiga a pintar de branco
  os botões da barra; botão "Menu" visível no desktop por ordem das regras; links do rodapé azuis;
  botão dos cartões com a regra antiga `.card button`. Os testes de integração por `curl` falharam
  primeiro por expansão de chavetas no bash e depois pelo limite de registos por IP (5), e não por
  erro da aplicação.
- Verificação: lint, 75 testes e build da WebApp; stack a correr com fluxo completo em HTTPS
  (registo, login, compra idempotente, carteira, login de Staff); capturas no Chrome a 1280 e 390 px.

## Seguimento

> The form's security token has expired. Please try again. A aplicação mostra esta mensagem; corrige o problema, por favor.

- Causa: a app estava aberta em `http://localhost:5050`; o Core recusa a origem `http://` com
  `invalid_csrf`. Reproduzido no Chrome. A página de login passa a avisar que é preciso HTTPS, com
  link para `https://<host>:8443`, e o erro mostra essa mensagem em vez de "token expirado".

## Seguimento 2

> O que falta ao Rafa fazer?
>
> Integra na develop os PRs abertos do Rafa, mesmo os que estão em draft, e depois atualiza a develop e fecha-os.
>
> Depois deste merge, mostra-me o resultado em https://localhost:8443/.
>
> Acrescenta [imagem do diagrama das linhas] e [imagem do mapa da rede], com código cuidado e coerente com as restantes páginas. Melhora também a experiência de utilização: as páginas exclusivas de passageiros só devem aparecer depois de iniciada a sessão, e o mesmo se aplica às do staff. Faz ainda o merge do PR #76.

> (aprovação) Aprovar, sem minutos

- Merge dos PRs #75, #74 e #76 na `develop` (`51ca0cf`, `88bbd4c`, `c2d5bf0`).
- Ramo reposto sobre a `develop`; conflitos em `App.jsx` (página Network e pesquisa do #76) e em
  `AI_LOGS.md` (o #76 também usava LOG-058; este registo passou a LOG-059).
- Páginas Lines e Map com dados da API, menu conforme o papel, hero com a pesquisa do #76.
- Lint, 90 testes e build; capturas no Chrome em `https://localhost:8443`.

## Seguimento 3

> A página inicial ainda tem pouco conteúdo; acrescenta-lhe mais secções. No primeiro componente, inclui o botão de trocar origem e destino e coloca a pesquisa ao lado da data. Não incluas a hora de partida, apenas o dia.

> (escolha) Estado das linhas, Linhas num relance, Como funciona, Tarifas

- Pesquisa no formato do planeador; secções novas na Home; 95 testes; captura da Home completa.

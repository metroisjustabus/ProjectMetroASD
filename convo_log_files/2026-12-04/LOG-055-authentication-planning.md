# LOG-055 — Login e registo na WebApp

- **Data** — 2026-12-04
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento, implementação e testes
- **Tarefa** — Issue #20, Task 14 no GitHub, spec 010
- **Ferramenta de IA** — ChatGPT Work / Codex
- **Autonomia** — 85% (estimativa de Rafael)
- **Tempo humano** — 60 min (estimativa de Rafael)

## Contexto

Iniciar o login e o registo na WebApp com emissão de JWT pelo Core e compatibilidade com Ticketing.

## Resultado

- Confirmados os critérios da issue #20, a regra MI-05 para staff, o formato de JWT do #51 e a interface de sessão proposta no #53.
- A spec 010 foi iniciada em `plan:draft`. O plano propõe registo público de passageiros, login para os dois papéis e um teste de integração com os tokens emitidos pelo Core.
- A pedido do Rafael, o plano foi revisto com as referências da OWASP. Passou a propor sessão de navegador no Core, token CSRF nas operações de alteração e JWT restrito à comunicação Core–Ticketing. A adaptação de `web/src/auth.js` e do cliente do #53 ficou identificada como ponto de integração.
- Foram acrescentados critérios de teste para origem, token CSRF, expiração, logout, limitação de tentativas e autorização por papel.
- A base SQLite do Core vem da #24, atualmente no PR #56. Rafael aprovou o plano revisto em 2026-12-04.
- A spec passou por `plan:approved` e avançou para `requirements:draft`. Rafael aprovou os requisitos em 2026-12-04.
- A spec passou por `requirements:approved` e avançou para `design:draft`. O desenho propõe sessões no SQLite do Core, proteção CSRF por sessão, rotas explícitas para o Ticketing e valores iniciais para a expiração e limitação de tentativas. Rafael aprovou o desenho em 2026-12-04.
- A spec passou por `design:approved` e avançou para `tasks:draft`. O checklist define oito tarefas e a primeira entrega verificável cobre registo, login com CSRF e logout.

## Implementação e validação

- Rafael aprovou as tarefas e autorizou o início em 2026-12-04. A spec passou por `tasks:approved` e está em `implementation:in-progress`.
- A branch local `feature/M3-authentication` parte do PR #56 para usar o Core com SQLite. Foram implementados os formulários de registo, login e logout, a migração de contas e sessões e o encaminhamento autenticado para o Ticketing.
- O Core usa BCrypt, sessão com expiração, limitação de pedidos e validação de origem e token CSRF. O JWT de curta duração circula do Core para o Ticketing. O navegador recebe uma cookie de sessão.
- Os testes do Core revelaram que pedidos rejeitados pelo CSRF consumiam o limite de registos. A validação passou a preceder o limite nos formulários. A repetição da compra no ensaio HTTPS confirmou que a chave é preservada e que o Ticketing devolve o mesmo bilhete.
- Passaram `go vet`, `go test -race`, build do Core, lint, três testes WebApp e build do Vite. A migração preservou uma viagem existente da #24. O ensaio com serviços reais e DOM simulado validou a interface do #53 numa cópia de teste. Um cliente HTTPS separado confirmou os atributos da cookie, o logout no servidor e a rejeição de compra sem CSRF. O Ticketing também recusou a carteira a staff. Com o Ticketing parado, o Core devolveu `503` no catálogo e continuou a servir a viagem da #24.
- Na primeira execução, o Chromium do sistema não iniciou. A integração dos ficheiros comuns ao #53 e a evidência do PR e do CI continuam pendentes.

- Em 2026-12-06, a interface de autenticação foi aberta num Chromium headless com Core e Ticketing locais. Passaram o registo, a rejeição de credenciais erradas, o login de passageiro e de staff, a sessão após recarregar e o logout. A cookie tinha `Secure`, `HttpOnly` e `SameSite=Lax`. Também passaram o lint, os três testes da WebApp e o build com Node 20. A integração HTTP confirmou uma compra, a repetição da chave sem duplicado, a consulta da carteira e a rejeição de uma compra sem CSRF.

Na preparação de 8 de dezembro, Rafael pediu que se adiantasse a issue mais urgente enquanto o #56 aguardava revisão. Foi escolhida a #20, que já tinha implementação local e liga a autenticação às operações de bilhetes. Na cópia de integração com a loja e carteira do #53, a página de conta passou a estar na navegação. O cliente preserva o identificador do passageiro usado para retomar compras pendentes e mantém o timeout ativo durante a leitura da resposta. O ensaio em telemóvel detetou que a quarta opção ultrapassava a largura da navegação. Os botões passaram a mudar de linha quando necessário.

Passaram vet, testes com deteção de corridas e build do Core e Ticketing, bem como 28 testes, lint e build da WebApp. Em Chromium com HTTPS local e os serviços reais, passaram registo, erro de credenciais, login, recuperação da sessão após recarregar, compra, consulta da carteira, logout e acesso de staff com restrição da carteira. A publicação depende da integração do #56 em `develop`.

Rafael pediu para alinhar a #20 com o novo design em inglês da `develop` (`b560503`, #65). Após o fetch, a cópia de integração passou a usar o guia atualizado. A navegação e os formulários reutilizam a marca, cores e tipografia da referência. A interface da loja e da carteira também passou para inglês, usando os nomes aprovados para os tarifários iniciais e mantendo a tradução na camada de apresentação. Passaram lint, build e os 28 testes, além do percurso HTTPS em Chromium a 1280 e 390 px com o Core e o Ticketing reais.

## Referências

- [Issue #20](https://github.com/metroisjustabus/ProjectMetroASD/issues/20)
- [Plano da spec 010](../../.ai/sdd/specs/010-authentication/plan.md)
- [Requisitos da spec 010](../../.ai/sdd/specs/010-authentication/requirements.md)
- [Desenho da spec 010](../../.ai/sdd/specs/010-authentication/design.md)
- [Tarefas da spec 010](../../.ai/sdd/specs/010-authentication/tasks.md)
- [Configuração de autenticação](../../docs/authentication.md)

## Integração para revisão

- A integração sobre `0f0a2ef` preservou o Live Trip Tracking e passou a usar a sessão do Core no back office de Staff do #71.
- O ensaio HTTPS no Chromium a 390 px confirmou login dos dois papéis, compra e carteira de passageiro, logout e pesquisa de validações no Ticketing por Staff. Os testes verificam que o Core impede o acesso de uma sessão de passageiro ao histórico de validações.

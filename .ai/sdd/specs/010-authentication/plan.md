# Plano — Login e registo na WebApp

## Objetivo

Entregar a [issue #20](https://github.com/metroisjustabus/ProjectMetroASD/issues/20) do formulário ao Core. A primeira entrega verificável é registar um passageiro, iniciar sessão com proteção CSRF e usar essa sessão para consultar a carteira de bilhetes. O navegador fala com o Core na mesma origem. O Core usa o JWT que o Ticketing já espera.

## Decisões propostas

| Decisão | Proposta |
|---|---|
| Sessão da WebApp | Criar a sessão no Core no login. O navegador recebe um cookie `__Host-` com um ID opaco e aleatório, `HttpOnly`, `Secure`, `SameSite=Lax` e `Path=/`, servido por HTTPS no deploy. A sessão tem limites de inatividade e duração total e é invalidada no servidor no logout. |
| Login e registo | Propor `POST /api/auth/signup`, `POST /api/auth/login` e `POST /api/auth/logout`. O papel é atribuído pelo servidor e o registo público cria apenas `PASSENGER`. As contas `STAFF` são provisionadas de acordo com MI-05. Usar BCrypt com custo mínimo 10, conforme o projeto. |
| Proteção CSRF | Propor um token CSRF aleatório gerado pelo Core e associado à sessão no servidor. A WebApp envia-o em `X-CSRF-Token` e o Core confere também a origem nas rotas do navegador que alteram estado. O processo inclui uma pré-sessão para o login e o registo, renovada no login bem-sucedido. |
| Contrato com Ticketing | O Core valida a sessão e encaminha apenas as rotas explícitas de que a WebApp precisa. O Core envia JWT `HS256` de curta duração com `sub`, `role` e `exp` no cabeçalho `Authorization`, usando `JWT_SECRET` de configuração. O navegador recebe só os dados públicos da sessão e o token CSRF. |
| Integração com o #53 | Adaptar `web/src/auth.js` para consultar a sessão do Core e o cliente da loja e carteira para usar as rotas da mesma origem. A implementação atual do #53 lê `metro.token` de `localStorage`, por isso o modo de obter a sessão exige uma alteração coordenada no cliente. |
| Base da implementação | Aproveitar o arranque SQLite e as migrações do Core introduzidos na #24. A spec pode avançar enquanto o #56 está em revisão. Na implementação, validar sobre uma base que já inclua essa alteração. |

## Sequência de trabalho

1. Definir os contratos de registo, login, logout e consulta de sessão, incluindo a obtenção do token CSRF e as respostas de erro.
2. Acrescentar a migração de `users` e definir no desenho onde ficam as sessões do Core. Preparar contas de teste com configuração própria de desenvolvimento e testes.
3. Implementar registo, login, expiração e logout, proteção CSRF e limitação de tentativas. Confirmar a renovação da sessão após login.
4. Ligar a WebApp ao Core. Integrar o helper de sessão e as chamadas da loja e carteira. Manter a autorização do Ticketing para cada operação encaminhada.
5. Testar o fluxo e os controlos de segurança com um passageiro e uma conta de staff, incluindo uma compra protegida por CSRF. Guardar a evidência na issue #20 e nos logs de IA.

## Controlos de segurança propostos

- **CSRF.** Obter o token numa resposta JSON de mesma origem e enviá-lo apenas nas chamadas que precisam dele. O servidor rejeita pedidos de alteração com token em falta, inválido ou de outra sessão, ou com origem fora da configuração autorizada. A rejeição acontece antes de alterar dados ou chamar o Ticketing. `SameSite` é uma camada adicional. Os endpoints GET de consulta não alteram dados da conta ou de negócio.
- **Credenciais.** Validar tipos, tamanhos e campos no servidor. Usar BCrypt com o custo do projeto e tratar explicitamente o limite de entrada do BCrypt, de 72 bytes. Responder da mesma forma a email inexistente e palavra-passe incorreta no login. Aplicar limites temporários às tentativas de login, registo e criação de pré-sessões.
- **Sessão.** Renovar o identificador após o login, eliminar a pré-sessão e invalidar a sessão no logout. Definir tempos de inatividade e validade absoluta. O armazenamento de sessão fica no servidor e o browser guarda apenas a cookie de sessão e o token CSRF em memória para os pedidos do formulário.
- **Autorização.** O Core tira a identidade e o papel da sessão e o Ticketing verifica assinatura, validade, papel e acesso ao recurso. O encaminhamento usa uma lista explícita de operações e envia apenas os cabeçalhos necessários, incluindo o JWT emitido pelo Core e a `Idempotency-Key` na compra. A cookie e o token CSRF permanecem na comunicação entre WebApp e Core.
- **Configuração e registos.** Manter as chaves e palavras-passe de fixtures fora do repositório. Exigir configuração de origem, TLS e segredo no perfil de deploy. Usar `Cache-Control: no-store` nas respostas de autenticação e sessão. Registar eventos de autenticação com dados mínimos, sem palavras-passe, cookies, CSRF ou tokens JWT nos logs.

## Plano de validação

- **CSRF:** login, registo, logout e compra com token válido. Rejeição com token em falta, inválido ou de outra sessão, ou origem não autorizada. Confirmar que o pedido rejeitado não cria conta, não muda a sessão e não cria compra.
- **Credenciais e papéis:** login de passageiro e staff, campos inválidos, email duplicado, entrada acima do limite BCrypt, erro de login uniforme e limitação de tentativas. Confirmar que um registo público só pode criar um passageiro e que a base guarda o hash da palavra-passe.
- **Sessões:** verificar os atributos da cookie em HTTPS, renovação após login, expiração e invalidação no logout. Confirmar que o cliente não recebe o JWT do Ticketing.
- **Integração:** confirmar uma consulta à carteira e uma compra com sessão válida. Validar `401` para credenciais de sessão inválidas e `403` quando a sessão pede uma operação reservada a outro papel. Confirmar que o Ticketing rejeita um JWT inválido ou expirado.

## Questões para os requisitos e o desenho

- Definir o tempo de vida do JWT entre serviços, os limites da sessão no Core e o comportamento da WebApp quando a sessão expira.
- Definir onde persistem as sessões e como encaminhar os pedidos da mesma origem no ambiente local e no deploy. Alinhar a adaptação do helper com o #53.
- Definir o formato das credenciais de teste de staff, em articulação com o seed de utilizadores da tarefa 10.
- Verificação da posse do email, recuperação de conta e MFA ficam como decisões separadas de âmbito. O registo da #20 estabelece uma conta de teste da aplicação.

## Evidência e conclusão

- Contrato OpenAPI, testes automatizados, evidência de integração e resultado do CI.
- PR associado à issue #20, registo da sessão e entrada no índice de IA.

## Referências

- [Requisitos FR1 e MI-05](https://github.com/metroisjustabus/ProjectMetroASD/blob/b589f71/docs/requirements.md)
- [Validação de JWT no Ticketing](https://github.com/metroisjustabus/ProjectMetroASD/blob/7a29768/services/ticketing/internal/api/auth.go)
- [Helper de sessão proposto no #53](https://github.com/metroisjustabus/ProjectMetroASD/blob/aa94ccd/web/src/auth.js)
- [OWASP — Prevenção de CSRF](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)
- [OWASP — Gestão de sessões](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)
- [OWASP — Autenticação](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [OWASP — Armazenamento de palavras-passe](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)

# Requisitos — Login e registo na WebApp

## Rastreabilidade

| Requisito da spec | Origem |
|---|---|
| AU-01 — Registo e credenciais | Issue #20, FR1, MI-05, `AGENTS.md` |
| AU-02 — Login, sessão e logout | FR1, plano aprovado |
| AU-03 — Proteção CSRF | Plano aprovado, recomendações OWASP |
| AU-04 — Identidade e papéis no Ticketing | MI-05, NFR6, PR #51 |
| AU-05 — Formulários e sessão da WebApp | Issue #20, FR1, PR #53 |
| AU-06 — Configuração e proteção contra abuso | Plano aprovado, `AGENTS.md` |

## AU-01 — Registo e credenciais

- `POST /api/auth/signup` recebe email e palavra-passe. O Core determina o papel `PASSENGER` para o registo público. Contas `STAFF` são provisionadas fora deste fluxo, através do seed de desenvolvimento ou administração prevista no projeto.
- O Core normaliza o email e garante a sua unicidade na tabela `users`. Um email duplicado não cria outra conta, mesmo com pedidos concorrentes. Erros de campos inválidos são apresentados de forma compreensível.
- As palavras-passe são guardadas como hashes BCrypt com custo de pelo menos 10. Para novas contas, o rascunho propõe pelo menos 15 caracteres e um máximo de 72 bytes em UTF-8. O servidor rejeita entradas acima do limite sem as truncar.
- **Aceitação** — Testar registo válido, duplicado, campos inválidos, os limites da palavra-passe e um pedido que tente escolher outro papel. Confirmar que os dados da conta incluem apenas o hash da palavra-passe.

## AU-02 — Login, sessão e logout

- `POST /api/auth/login` verifica as credenciais de passageiros e staff. Credenciais incorretas e email desconhecido têm o mesmo código `401` e a mesma mensagem genérica.
- Num login bem-sucedido, o Core destrói a pré-sessão e cria uma sessão autenticada com um identificador opaco e aleatório. Em HTTPS o navegador recebe o ID numa cookie com prefixo `__Host-` e atributos `Secure`, `HttpOnly`, `SameSite=Lax` e `Path=/`, sem atributo `Domain`.
- `GET /api/auth/session` devolve a identidade básica e o papel da conta autenticada. Uma sessão ausente, expirada ou invalidada recebe `401`. A resposta ao navegador não contém um JWT de serviço.
- `POST /api/auth/logout` invalida a sessão no servidor e expira a cookie. A expiração por inatividade e a expiração absoluta são verificadas no Core. Os valores iniciais propostos para os testes são 30 minutos de inatividade e 8 horas de duração máxima.
- **Aceitação** — Testar login dos dois papéis, renovação do ID após login, atributos da cookie, expiração pelos dois limites e a rejeição de um pedido posterior ao logout.

## AU-03 — Proteção CSRF

- Uma consulta de mesma origem obtém do Core um token CSRF aleatório ligado à pré-sessão ou sessão atual. A pré-sessão serve para proteger login e registo. O login bem-sucedido invalida o token anterior e a WebApp obtém o token da nova sessão.
- A WebApp envia `X-CSRF-Token` em pedidos que alteram estado, incluindo registo, login, logout e compra. O Core valida o token e a origem configurada antes de fazer alterações ou encaminhar o pedido. O token fica fora de URLs e logs.
- Um pedido com origem ausente ou não autorizada, ou com token em falta, inválido ou associado a outra sessão, é rejeitado com `403`. As consultas GET de dados de negócio são de leitura.
- **Aceitação** — Testar o fluxo válido e os casos de rejeição. Confirmar que um pedido rejeitado não cria conta ou compra, não muda a sessão e não é encaminhado para o Ticketing.

## AU-04 — Identidade e papéis no Ticketing

- O Core encaminha as operações previstas da loja e da carteira a partir de rotas de mesma origem. Valida a sessão e obtém a identidade e o papel no servidor. O JWT `HS256` enviado ao Ticketing contém `sub`, `role` e `exp` e não é entregue ao navegador.
- O JWT tem duração curta e não excede a validade da sessão que o originou. A compra mantém o cabeçalho `Idempotency-Key`. O Ticketing valida o JWT e aplica as regras de papel e propriedade dos bilhetes.
- **Aceitação** — Usar sessões reais de passageiro e staff na integração. Confirmar uma consulta à carteira e uma compra com uma conta de passageiro, `401` com uma sessão inválida e `403` numa operação reservada ao outro papel.

## AU-05 — Formulários e sessão da WebApp

- A WebApp disponibiliza formulários de registo público e login. Mostra o envio em curso, os erros de validação e o sucesso. A aplicação consulta a sessão no Core para saber que conta e papel estão ativos.
- A loja e a carteira usam o mecanismo de sessão do Core. A autorização é aplicada no servidor. Em caso de sessão expirada, a WebApp atualiza o estado da sessão e apresenta o acesso ao login.
- **Aceitação** — Testar formulários, apresentação de erros, consulta da sessão após recarregar e comportamento após receber `401`. Confirmar que a loja e carteira funcionam com a sessão do Core e o token de serviço permanece entre servidores.

## AU-06 — Configuração e proteção contra abuso

- O Core aplica limites temporários a login, registo e criação de pré-sessões. Quando o limite é atingido, responde `429`. Os limites e a política atrás do proxy serão definidos no desenho.
- O deploy configura HTTPS para a WebApp, a origem autorizada e o segredo partilhado com Ticketing. O servidor responde às operações de autenticação e sessão com `Cache-Control: no-store`. Os logs podem registar o resultado e o motivo genérico, excluindo palavras-passe, cookies, tokens e segredos.
- **Aceitação** — Testar a limitação de pedidos, verificar a configuração da cookie em HTTPS e confirmar que os logs e respostas não expõem credenciais, hashes ou JWT de serviço.

## Âmbito e evidência

- O desenho define onde ficam as sessões, os limites de tentativas, o tempo de vida do JWT e o encaminhamento no ambiente local e no deploy. Verificação da posse do email, recuperação de conta e MFA ficam para decisões separadas.
- Guardar o contrato OpenAPI, os resultados dos testes do Core e da WebApp, a evidência de integração com Ticketing e o resultado do CI. Associar o PR à [issue #20](https://github.com/metroisjustabus/ProjectMetroASD/issues/20).

## Referências

- [Plano aprovado](plan.md)
- [OWASP — Autenticação](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [OWASP — Armazenamento de palavras-passe](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)
- [OWASP — Prevenção de CSRF](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)
- [OWASP — Gestão de sessões](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)

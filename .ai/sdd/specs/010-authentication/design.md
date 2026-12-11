# Desenho — Login e registo na WebApp

## Rastreabilidade

| Requisito | Elemento do desenho |
|---|---|
| AU-01 | API de registo, validação de credenciais e tabela `users` |
| AU-02 | Login, cookie de sessão, expiração e logout no Core |
| AU-03 | Pré-sessão, token CSRF e validação da origem |
| AU-04 | Encaminhamento restrito e emissão de JWT de serviço |
| AU-05 | Formulários e consulta da sessão no cliente React |
| AU-06 | Configuração HTTPS, limites de pedidos e registos |

## Componentes e fronteiras

- A WebApp usa a mesma origem que o Core. O Core autentica a cookie de sessão, valida a proteção CSRF e determina a identidade e o papel da conta.
- O Core emite JWT de curta duração para chamar operações do Ticketing. O Ticketing valida as declarações e aplica as regras do papel e da propriedade dos bilhetes. Cada serviço mantém a sua base de dados.
- A implementação parte do Core com as migrações da #24. A integração da loja e da carteira usa o cliente do #53 e substitui a leitura de `metro.token` por chamadas ao Core autenticadas por cookie.

## Contrato HTTP

| Rota no Core | Resposta e comportamento |
|---|---|
| `GET /api/auth/csrf` | `200` com `csrf_token`. Reutiliza a sessão válida ou emite uma pré-sessão limitada no tempo. A criação está sujeita a `429`. |
| `POST /api/auth/signup` | Recebe apenas `email` e `password`. `200` com mensagem genérica para um pedido bem formado, incluindo email duplicado. `400` para campos inválidos, incluindo tentativa de enviar `role`. O registo cria `PASSENGER` e a conta fica disponível para login. |
| `POST /api/auth/login` | Recebe `email` e `password`. `200` com `user_id` e `role`, e define a cookie da sessão nova. `401` com erro genérico para credenciais inválidas ou email desconhecido. |
| `GET /api/auth/session` | `200` com `user_id` e `role` da conta autenticada. `401` se a sessão estiver ausente, expirada ou invalidada. |
| `POST /api/auth/logout` | `204` depois de invalidar a sessão e expirar a cookie. `401` se não houver uma sessão válida. |

Os `POST` verificam a proteção CSRF. Uma falha de origem ou de token devolve `403`. Os endpoints com corpo JSON limitam o tamanho do pedido e validam um único objeto. As respostas de autenticação devolvem `Cache-Control: no-store`. Os erros mantêm o schema `error` e `message` do Core.

## Dados e sessão

- Acrescentar uma migração após a #24 para `users`, com `id` UUID, `email` normalizado e único, `password_hash`, `role` limitado a `PASSENGER` ou `STAFF`, e `created_at` em UTC. Usar BCrypt com custo 10, validar os 15 caracteres mínimos para registo e o máximo de 72 bytes no registo e no login. Verificar um hash de custo equivalente quando o email não existe.
- Propor uma tabela técnica `auth_sessions` no SQLite do Core, com `id_hash`, `user_id` opcional para pré-sessões, `csrf_token`, `created_at`, `last_seen_at` e `expires_at`. O Core gera 32 bytes aleatórios para o ID de sessão e outros 32 para o token CSRF. Guarda o hash SHA-256 do ID e envia apenas o ID opaco na cookie `__Host-metro_session`, com `Secure`, `HttpOnly`, `SameSite=Lax` e `Path=/`.
- Uma pré-sessão dura 10 minutos. Depois de confirmar as credenciais, uma transação consome a pré-sessão e cria a sessão autenticada e o token CSRF novo. A sessão expira após 30 minutos de inatividade ou oito horas de duração total. O Core rejeita sessões expiradas em cada pedido e elimina as entradas expiradas em limpeza periódica.
- O logout elimina a sessão no servidor e expira a cookie com os mesmos atributos. A consulta de sessão obtém o papel do registo de utilizador. O seed de staff só corre num perfil explícito de desenvolvimento ou teste com credenciais fornecidas por configuração. Uma conta existente com o mesmo email mantém o seu papel.

## Proteção CSRF

1. A WebApp consulta `GET /api/auth/csrf` antes do primeiro `POST` do formulário. O token vem no JSON e fica em memória.
2. Nos pedidos de registo, login, logout e compra, o Core confere o cabeçalho `Origin` contra a origem HTTPS configurada, incluindo esquema, host e porta. Um cabeçalho ausente ou fora da origem é rejeitado.
3. O Core recupera a sessão ou pré-sessão válida pela cookie e compara `X-CSRF-Token` com o token associado, em tempo constante. A rejeição acontece antes de alterar dados de negócio, renovar a sessão ou encaminhar o pedido.
4. Após login ou recarregamento, a WebApp obtém o token da sessão ativa. Um logout bem-sucedido limpa o estado local da sessão e do token. Uma compra rejeitada por CSRF não é reenviada automaticamente.

## Ligação ao Ticketing

| Rota de mesma origem | Operação no Ticketing | Proteção |
|---|---|---|
| `GET /api/ticketing/ticket-types` | `GET /api/ticket-types` | Pública. |
| `GET /api/ticketing/tickets/me` | `GET /api/tickets/me` | Sessão válida com papel `PASSENGER`. |
| `POST /api/ticketing/tickets` | `POST /api/tickets` | Sessão válida com papel `PASSENGER`, CSRF válido e `Idempotency-Key`. |

- O encaminhamento usa estas rotas fixas e um endereço `TICKETING_URL` configurado no Core. Para operações autenticadas o Core emite um JWT `HS256` com `sub`, `role` e `exp`, válido por até dois minutos e limitado pela expiração da sessão. O Core envia apenas os cabeçalhos necessários, entre eles a `Idempotency-Key` na compra. A cookie e o token CSRF ficam na ligação WebApp–Core.
- O Core usa um tempo limite no acesso ao Ticketing. Perante indisponibilidade, as rotas que dependem do Ticketing devolvem um erro de serviço e as consultas da rede continuam disponíveis. O cliente preserva a chave se o utilizador repetir uma compra pendente.
- Os formulários e a loja consultam a sessão através de `web/src/auth.js`. A WebApp apresenta carregamento antes de decidir o acesso e mostra o login quando o Core devolve `401`. O papel apresentado na interface também é verificado no servidor.

## Configuração e proteção contra abuso

- Em desenvolvimento, usar uma origem local HTTPS para a WebApp e encaminhar `/api` para o Core. Em deploy, a WebApp e o Core ficam expostos na mesma origem HTTPS através do proxy do ambiente. A proteção CSRF usa a origem configurada e dispensa CORS com credenciais.
- Configurar `AUTH_WEB_ORIGIN`, `TICKETING_URL` e `JWT_SECRET` no servidor. As rotas autenticadas falham de forma controlada se a configuração necessária estiver indisponível. A rede e `/health` continuam servidos pelo Core.
- Propor um limitador por instância do Core, com janela de 15 minutos, expiração e número limitado de entradas. Valores iniciais para o desenho: cinco tentativas de login por conta e 30 por endereço, cinco registos por endereço e 30 criações de pré-sessão por endereço. O servidor usa o endereço da ligação ou o endereço indicado por um proxy explicitamente confiado. Ao atingir o limite devolve `429` com `Retry-After`, antes de calcular o BCrypt ou criar uma pré-sessão.
- Registar o tipo e o resultado do evento sem credenciais, hashes de palavra-passe, cookies, tokens CSRF ou JWT.

## Validação

1. Testar registo válido, validação de campos, unicidade em pedidos simultâneos, atribuição do papel e limites do BCrypt.
2. Testar login de passageiro e staff, resposta genérica de erro, rotação da pré-sessão, expiração por ambos os limites e logout. Usar um relógio injetável nos testes de sessão.
3. Testar `403` com origem não autorizada ou token CSRF em falta, inválido ou associado a outra sessão. Confirmar que os pedidos rejeitados não alteram a conta ou a sessão e que uma compra rejeitada não chega ao Ticketing.
4. Testar as rotas autenticadas com sessões dos dois papéis, a consulta à carteira e a compra, o encaminhamento de `Idempotency-Key` e a ausência de tokens de serviço nas respostas ao navegador.
5. Testar as páginas de login e registo, o carregamento da sessão após recarregar e a recuperação da interface após um `401`. Validar a cookie em HTTPS e que o limite de tentativas produz `429`.

## Ficheiros previstos

- `services/core/internal/store/`, `services/core/migrations/`, `services/core/internal/api/` e `services/core/main.go`.
- `contracts/openapi/core.yaml` para a API WebApp–Core.
- `web/src/auth.js`, cliente de autenticação e de bilhetes, formulários e testes correspondentes.

## Referências

- [Requisitos da spec](requirements.md)
- [Cliente Ticketing do #53](https://github.com/metroisjustabus/ProjectMetroASD/blob/aa94ccd/web/src/api/ticketing.js)
- [OWASP — Prevenção de CSRF](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)
- [OWASP — Gestão de sessões](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)
- [OWASP — Autenticação](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)

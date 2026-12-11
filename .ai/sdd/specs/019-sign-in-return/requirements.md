# Requisitos — Sign in com retorno à ação pretendida

Plano aprovado por Rafael em 2026-12-09, incluindo My tickets → Wallet. Proposta de requisitos para a issue #85.

## Rastreabilidade

| ID | Requisito do projeto |
|---|---|
| SR-01 | FR1, IN-02 |
| SR-02 | FR10, FR11 |
| SR-03 | FR1, FR10, FR11 |
| SR-04 | MI-05, FR1, IN-02 |
| SR-05 | NFR3, NFR1, NFR2 |
| SR-06 | NFR8, design #48 |

## Requisitos funcionais

### SR-01 — Página e navegação de Sign in

- O visitante pode abrir uma página de Sign in com endereço próprio. O formulário existente permite login e criação de conta de passageiro.
- Na Home/rodapé, Buy ticket, Sign in to buy (num tipo específico) e My tickets são acessíveis a visitantes. Os dois primeiros levam a Sign in com destino Tickets; My tickets tem destino Wallet.
- **Aceitação:** selecionar cada ação como visitante e confirmar o endereço de Sign in e o destino retido. A consulta pública permanece disponível.

### SR-02 — Retomar a ação do passageiro

- Após autenticar como PASSENGER, a aplicação abre automaticamente a área pretendida: Tickets ou Wallet. Um tipo escolhido na Home é destacado/selecionado na loja, identificável e pronto para confirmação explícita.
- Com sessão de passageiro válida, as ações equivalentes abrem diretamente o destino. Login por si só nunca compra um bilhete.
- Se o tipo selecionado deixou de estar disponível, informar e apresentar o catálogo disponível.
- **Aceitação:** autenticar a partir de uma tarifa determinada e confirmar a seleção sem pedido de compra. Abrir My tickets e confirmar Wallet. Repetir com sessão já iniciada.

### SR-03 — Preservar intenção e recuperação

- A intenção de navegação e o ID do tipo sobrevivem a credenciais inválidas, passagem pelo registo e recarregamento da página de Sign in.
- Destinos recebidos no endereço são limitados às áreas internas previstas; valores inválidos são tratados de forma segura. A navegação Back e a saída para a Home funcionam.
- **Aceitação:** login inválido seguido de válido, registo/login e recarregamento mantêm o destino; um destino externo/inválido não redireciona para fora da WebApp.

### SR-04 — Papéis e sessão

- Apenas PASSENGER abre Tickets/Wallet; um login STAFF a partir de uma ação de passageiro termina numa área permitida, com informação de acesso quando aplicável. O servidor mantém as verificações de sessão/CSRF e papel.
- A expiração/saída numa página protegida preserva o comportamento da spec 017 (regresso a Home); a consulta da rede e das viagens continua pública.
- **Aceitação:** iniciar sessão Staff a partir de um link de compra, confirmar que não é aberto conteúdo de passageiro e que não ocorre compra. Testar logout, sessão restaurada e sessão inválida.

### SR-05 — Compra e falhas

- Reutilizar o fluxo de compra idempotente existente, os estados de indisponibilidade e os erros compreensíveis; nenhum pedido é disparado por renderização ou autenticação.
- **Aceitação:** após retomar a seleção, efetuar compra explicitamente e confirmar o comportamento da chave em retry, uma confirmação ou erro e navegação para Wallet.

### SR-06 — Interface e regressão

- Seguir design #48 e componentes existentes, manter rótulos em inglês, reconhecimento de foco e um estado explícito do tipo escolhido.
- Testar os fluxos com Vitest e Testing Library, lint, build e verificar em Chromium contra serviços locais.

## Limites

A funcionalidade não introduz endpoints, migrações nem dependências. Não altera o protocolo de login, compra ou idempotência.

## Evidência

Testes locais e visual, rastreabilidade à #85, log IA e PR/CI quando autorizados.

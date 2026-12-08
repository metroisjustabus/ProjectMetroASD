# Login e registo na WebApp

## Fonte

- [Issue #20](https://github.com/metroisjustabus/ProjectMetroASD/issues/20) · Task 14 no GitHub · M3 WebApp · Rafael Gomes
- FR1 e NFR6. MI-05 define os papéis `PASSENGER` e `STAFF` e a criação das contas de staff.
- Consumidores e dependências: [Core da #24](https://github.com/metroisjustabus/ProjectMetroASD/pull/56), [Ticketing](https://github.com/metroisjustabus/ProjectMetroASD/pull/51) e [loja e carteira de bilhetes](https://github.com/metroisjustabus/ProjectMetroASD/pull/53).

## Problema

A WebApp precisa de permitir que um passageiro crie uma conta e que passageiros e funcionários iniciem sessão. O Ticketing já espera um JWT emitido pelo Core, e a proposta da loja e da carteira já consulta esse token através de `web/src/auth.js`.

## Resultado pretendido

Um passageiro consegue registar-se e iniciar sessão a partir da WebApp. Uma conta de staff provisionada consegue iniciar sessão. O Core verifica as credenciais e mantém a sessão do navegador. Nas chamadas protegidas ao Ticketing, o Core emite um JWT com a identidade e o papel da conta.

## Âmbito proposto

- Registo público de passageiros e login por email e palavra-passe para os dois papéis.
- Formulários da WebApp, mensagens de erro e ligação da loja e da carteira à sessão do Core.
- Persistência de contas no Core e uma conta de teste de staff provisionada através do seed de desenvolvimento ou do setup de testes.
- Proteção CSRF nos pedidos da WebApp que alteram estado, incluindo o login, o registo, o logout e a compra de bilhetes.
- Verificação dos papéis no servidor, expiração e invalidação de sessões e testes de integração WebApp–Core–Ticketing.

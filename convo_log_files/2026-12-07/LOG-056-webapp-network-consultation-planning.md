# LOG-056 — Planeamento da consulta pública da rede

- **Membro** — Rafael Gomes
- **Fase** — Planeamento, requisitos, desenho, tarefas e implementação SDD
- **Ferramenta** — ChatGPT Work / Codex
- **Autonomia e tempo humano** — 80% de autonomia e 40 min de trabalho humano (estimativas de Rafael).

O Codex comparou os critérios da #16 com FR2–FR4, o catálogo do Core no #56 e os horários por viagem da #26. Verificou a referência visual integrada na `develop` e separou a consulta do catálogo da nova leitura por paragem.

Rafael aprovou o plano, incluindo a escolha de uma data concreta, a consulta dos horários planeados e a proposta de dados de demonstração identificados. A spec passou por `plan:approved` e `requirements:draft`. Rafael aprovou os critérios para FR2–FR4 e para os estados da página, passando a spec a `requirements:approved`.

O Codex preparou `design:draft` com o contrato HTTP, a janela de datas de serviço, a distinção dos horários de demonstração e a integração com a navegação existente. Rafael aprovou o desenho e a spec passou a `design:approved`.

O Codex preparou `tasks:draft` com seis tarefas. Rafael aprovou a checklist e autorizou a implementação. A spec passou por `tasks:approved` e está em `implementation:in-progress`.

A página Rede já consulta horários planeados por paragem e data no Core. Para repetir os ensaios, o perfil `NETWORK_TIMETABLE_DEMO=1` cria uma base SQLite temporária com uma amostra de horários da L1 e identifica esses dados na interface. O ensaio de isolamento confirmou que o modo de demonstração não alterou a base indicada por `DB_PATH`.

Passaram a validação do OpenAPI, formatação, vet, testes com deteção de corridas e build do Core, testes de Ticketing e lint, 27 testes e build da WebApp. A primeira execução dos novos testes da WebApp detetou uma incompatibilidade de `AbortSignal.any` no ambiente de testes. O cliente passou a combinar o cancelamento e o timeout com um controlador único. Os três testes de sessão da #20 passaram com esse cliente numa cópia de teste.

O percurso público foi confirmado a 1440 px e 390 px num Chromium com Core real, sem Ticketing ou Notification a correr. A validação dos valores de demonstração pela equipa, a publicação do PR e o CI ficam pendentes. A base local combina a versão do Core do #56 e a migração de horários da #26.

Ao rever a primeira versão, Rafael observou que o passageiro costuma conhecer a paragem em que está e quer primeiro descobrir para onde pode ir nesse dia. Pediu também que a consulta por linha continuasse acessível e que a apresentação seguisse a referência visual do projeto. Revimos o âmbito da #16 e Rafael autorizou a pesquisa por paragem como entrada principal. A vista Linhas abre o mesmo detalhe, que mostra os sentidos e paragens seguintes no catálogo e os horários planeados para o dia de serviço selecionado.

Depois da alteração, passaram lint, 29 testes e build. Foi confirmada no Chromium a 1440, 390 e 320 px a pesquisa de Coimbra-B com teclado, a abertura de um percurso direto, a mudança de dia e o acesso pela Linha Azul com o Core em modo de demonstração.

Ao consultar Quinta da Ponte, Rafael reparou que o percurso aberto começava em Ceira, o que tornava ambígua a presença da paragem na Linha Azul. Confirmámos no catálogo que Quinta da Ponte é a 17.ª paragem das linhas Azul e Vermelha e Ceira é a seguinte no sentido de ida. O detalhe passou a identificar a origem acima das paragens seguintes e o painel passou a indicar quando a amostra de horários não tem passagens para a paragem e data selecionadas.

Ao consultar Norton de Matos, Rafael observou que «Regresso» sugeria uma viagem de volta, apesar de a origem ser a mesma. Pediu que o ecrã nomeasse os sentidos pelos terminais e mostrasse as correspondências ao lado das paragens na vista Linhas. O painel e os percursos passaram a indicar, por exemplo, «Sentido Serpins» e «Sentido Coimbra-B». Os símbolos da vista Linhas identificam apenas as outras linhas ativas em cada paragem. Passaram lint, 29 testes e build, e a verificação no Chromium a 900, 390 e 320 px.

Rafael confirmou que estava satisfeito com o resultado visual das correspondências. A validação dos valores de demonstração e a integração das dependências do Core são etapas separadas antes de fechar a #16.

Na preparação para integração, o diff da #16 foi isolado sobre uma cópia com a `develop` (`dd80236`), o #56 (`b99f4a2`) e a #26. Passaram o vet, os testes com deteção de corridas e a compilação do Core, além de lint, 29 testes e build da WebApp. No ensaio HTTP em Coimbra-B, a primeira partida da amostra foi às 06:30 no dia 7 de dezembro e às 08:00 no feriado de dia 8. As correspondências e os sentidos também passaram no Chromium a 900, 390 e 320 px.

Rafael aprovou alinhar a #16 com a WebApp inglesa da #20. A integração manteve o cliente HTTP partilhado e uniu as rotas no OpenAPI. O arranque de demonstração continua a criar uma base independente e disponibiliza a autenticação no mesmo Core. A barra de navegação foi compactada no telemóvel depois de se confirmar que o novo botão Network fazia o botão Sign in passar para uma terceira linha. Passaram 33 testes da WebApp, lint, build e os testes do Core com deteção de corridas. O Chromium confirmou o percurso de consulta pública, conta, compra e carteira a 1280 e 390 px.

Rafael pediu para aproveitar melhor o espaço disponível na página Network e manter o ecrã simples. A pesquisa e a lista passaram para uma coluna lateral. A área principal abre a primeira paragem do catálogo e mostra os primeiros cinco serviços, com acesso ao horário completo. Em telemóvel, a lista é recolhível e o horário aparece antes dos percursos diretos. O novo teste automatizado verifica a seleção inicial e a expansão da tabela. Passaram lint, build e 34 testes da WebApp.

- [Issue #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16)
- [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56)
- [PR #64](https://github.com/metroisjustabus/ProjectMetroASD/pull/64)

## Ensaio de integração para revisão

O ensaio em Chromium a 390 e 1280 px confirmou consulta pública com horários do Core, mudança de dia, dados de demonstração assinalados e correspondências entre linhas, com Ticketing e Notification parados. Passaram o lint, os 73 testes e o build da WebApp, vet e os testes do Core com deteção de corridas. Na base final com os PRs #72 e #73, também passaram os 77 testes da WebApp, o lint, o build, o vet e os testes do Core com deteção de corridas.

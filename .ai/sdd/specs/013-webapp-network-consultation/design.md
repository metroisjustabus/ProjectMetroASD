# Desenho — Consulta pública da rede na WebApp

[Issue #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16), Task 15. Rafael aprovou este desenho, baseado nos [requisitos aprovados](requirements.md).

## Página e integração

| Requisito | Elemento do desenho |
|---|---|
| FR2 | Entrada «Rede» na navegação atual, com pesquisa por paragem. Vista «Linhas» com o percurso ordenado e acesso ao detalhe de cada paragem. |
| FR3 | Detalhe da paragem com as linhas que a servem, incluindo correspondências. Mostra o terminal e permite expandir as paragens seguintes em cada sentido disponível. |
| FR4 | Seletor de data de serviço e painel com chegadas e partidas planeadas. |
| IN-02, NFR1, NFR2 | Consultas públicas ao Core e estados explícitos de carregamento, vazio e erro. |

- Após testar a primeira versão, Rafael pediu a alteração para pesquisa por paragem como entrada principal, com a vista Linhas disponível. A pesquisa tolera diferenças de acentos, espaços e pontuação. Ao abrir uma paragem por qualquer vista, mantém-se o dia selecionado durante a consulta.
- Os percursos e o painel de horários identificam cada sentido pelo terminal. Na vista Linhas, os símbolos compactos ao lado do nome da paragem indicam as outras linhas ativas que a servem, cruzadas pelo ID da paragem no catálogo do Core.
- Usar a navegação existente e seguir `design/` nos cartões, símbolos de linha, tipografia e painel de partidas. No telemóvel, colocar o dia e os sentidos antes da tabela de horários. As ações de escolher linha, paragem e data devem funcionar por teclado.
- Carregar a pesquisa de `GET /api/stops`, as linhas de `GET /api/lines`, as paragens ordenadas de `GET /api/lines/{line_id}/stops` e o detalhe de `GET /api/stops/{stop_id}`. A resposta do detalhe é a fonte das correspondências. A ordem do catálogo é a de ida e a volta inverte a sequência. Os percursos diretos usam este catálogo e o painel de chegadas e partidas indica as ocorrências para o dia selecionado.
- Usar o cliente do Core da WebApp, em `api/core.js`, e integrar com a #20 para partilhar o transporte HTTP. As consultas ficam na mesma origem e funcionam sem sessão. Usar timeout também durante a leitura da resposta. Ao mudar de linha, paragem ou data, cancelar o pedido anterior e ignorar respostas que já não correspondam à seleção atual. Uma falha apresenta a ação de tentar novamente.

## Contrato de horários por paragem

`GET /api/stops/{stop_id}/schedules?date=YYYY-MM-DD` é público. `date` é a data de serviço em `Europe/Lisbon`. O contrato será acrescentado ao OpenAPI do Core. A resposta proposta tem os campos abaixo.

| Campo | Conteúdo |
|---|---|
| `stop_id` | Identificador da paragem conhecida. |
| `service_date` | Data de serviço solicitada. |
| `available_dates` | Datas de serviço geradas na rede para a janela atual, em ordem crescente. |
| `is_demo` | Indicação de que o Core está a servir uma base de demonstração. |
| `schedules[]` | Ocorrências da paragem para a data. Cada ocorrência contém `id`, `line_id`, `line_code`, `direction`, `scheduled_arrival` e `scheduled_departure`. |

`direction` reutiliza os valores `OUTBOUND` e `INBOUND` do catálogo. As horas usam RFC 3339 em UTC. A lista é ordenada em ordem crescente pela partida planeada, com desempate pelo ID da ocorrência. Passagens repetidas na mesma paragem mantêm IDs distintos.

| Resposta | Significado |
|---|---|
| `200` | Paragem conhecida e data válida. `schedules: []` indica ausência de horários para essa combinação. |
| `400 invalid_date` | Data omitida ou inválida. |
| `404 not_found` | Paragem desconhecida. |
| `500 internal_error` | Falha de leitura no Core. |

Os erros seguem o formato `{ "error": "...", "message": "..." }` do catálogo. A interface distingue a paragem desconhecida, a lista vazia e a falha que permite nova tentativa.

## Datas, persistência e demonstração

- O Core lê as ocorrências existentes em `stop_schedules`, associadas a `trip_instances`, `trip_templates` e `lines`. Filtra pelo `stop_id` e por `trip_instances.date`. Assim, uma passagem depois da meia-noite continua ligada ao dia de serviço da viagem. O calendário e as exceções já são aplicados quando o Core gera as instâncias. A leitura preserva a API por viagem da #26.
- O Core apresenta em `available_dates` as datas distintas das instâncias geradas, limitadas à janela de hoje até sete dias depois em Lisboa. A janela segue os dados de serviço gerados pelo seed, incluindo o calendário de feriados. Uma data pode estar disponível na rede e ter lista vazia para a paragem selecionada.
- Na primeira consulta, a WebApp usa a data atual em Lisboa. Usa as datas devolvidas para construir o seletor e mostrar dia da semana e data. Quando a data pedida estiver fora da janela devolvida, seleciona a primeira opção disponível. Quando a janela estiver vazia, apresenta o estado sem horários. Uma passagem cujo dia local difere da data de serviço mostra a mudança de dia.
- O cenário de demonstração usa uma base separada configurada para esse fim, com ocorrências explícitas guardadas pelo Core. O Core devolve `is_demo: true` nesse perfil e a WebApp identifica a origem dos horários. Os valores do cenário e a fonte do horário completo ficam sujeitos à validação da equipa.

## Validação prevista

- No Core, testar a ordem das partidas e o desempate, a separação de paragens e datas, um feriado, uma passagem depois da meia-noite, a data inválida, a paragem desconhecida e a paragem sem horários.
- Na WebApp, testar a pesquisa direta e a abertura de uma paragem pela vista Linhas. Confirmar a ordem das paragens em cada sentido, as correspondências, a troca de data, a conversão para a hora de Lisboa e a identificação dos dados de demonstração. Simular o erro e a nova tentativa. Forçar uma resposta antiga a chegar depois da atual e verificar que o ecrã conserva a seleção atual.
- Validar em computador e telemóvel a consulta pública com WebApp e Core e uma base de demonstração. Guardar a evidência do teste e do CI na #16.

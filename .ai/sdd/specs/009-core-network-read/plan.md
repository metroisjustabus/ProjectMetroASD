# Plano — API de leitura da rede no Core

## Objetivo

Entregar a API pública da [issue #24](https://github.com/metroisjustabus/ProjectMetroASD/issues/24) em `services/core`, a partir de `develop`. A primeira parte confirma a existência de uma instância de viagem. As restantes consultas expõem linhas, paragens e viagens.

## Decisões propostas

| Decisão | Proposta |
|---|---|
| Contrato com Ticketing | Partir da proposta do #51 para `GET /api/trips/{trip_instance_id}`. Uma viagem existente devolve `200` com `id`. Um identificador sem correspondência devolve `404`. O ID no caminho é tratado como uma string opaca, tal como no contrato proposto. O cliente do #51 trata `404` como viagem inexistente e os restantes `4xx` como indisponibilidade, pelo que a proposta anterior de `400` nesta rota fica retirada. |
| Consultas públicas | Propor `GET /api/lines`, `GET /api/lines/{line_id}/stops`, `GET /api/stops`, `GET /api/stops/{stop_id}` e `GET /api/trips`, além da consulta por ID. Para listar viagens, a proposta inicial é `date=YYYY-MM-DD` obrigatório, com `line_id` opcional e `400` para filtros inválidos. A data representa o dia de serviço em `Europe/Lisbon`. |
| Horários da WebApp | Preparar primeiro as consultas da #24. Usar na interface da #16 os campos necessários de `stop_schedules` quando for definido o ecrã de horários. Uma rota de horários pode ser acrescentada ao contrato em função dessa integração. |
| Dados no Core | Usar SQLite do Core e as tabelas documentadas da rede e do calendário. Reutilizar o padrão de migrações e seed do projeto. Preservar os IDs de viagens já gerados quando o seed voltar a correr. Usar datas fixas nos testes e a regra de `Europe/Lisbon` já documentada no seed do projeto. |
| Compatibilidade HTTP | Preservar o comportamento de `/health`, `/api/hello` e das rotas da WebApp. Documentar os erros das rotas da API e devolver respostas JSON para os casos de erro previstos. |

## Sequência de trabalho

1. Usar o contrato proposto pelo Ticketing para a consulta por ID como ponto de partida. Confirmar a compatibilidade num teste de integração mais adiante.
2. Especificar as restantes consultas, as respostas comuns e a ordenação de paragens por `sequence_order`. Registar os filtros e a data de serviço como suposições do rascunho.
3. Após aprovação das tarefas da spec, implementar no Core as migrações e os dados mínimos para consultar uma viagem real. Implementar e testar a rota de viagem por ID primeiro.
4. Completar as consultas de linhas, paragens e viagens. Atualizar o contrato OpenAPI em `contracts/openapi/core.yaml`.
5. Testar a integração de consulta de uma viagem entre Core e Ticketing. O Core responde de forma autónoma e o Ticketing identifica uma viagem conhecida e uma inexistente.

## Plano de validação

- Criar uma base de dados temporária e confirmar que a rota devolve a viagem persistida. Testar um identificador sem correspondência e verificar que o Ticketing o trata como viagem inexistente.
- Confirmar que as paragens aparecem na ordem da linha e que listas vazias e filtros inválidos têm a resposta prevista no contrato.
- Reabrir a base de dados e repetir o seed para verificar que os IDs se mantêm e as linhas não se duplicam.
- Executar a suite do Core, incluindo os testes existentes de `/health` e `/api/hello`. Guardar a evidência do CI e do teste de integração com Ticketing.

## Suposições a validar durante a integração

- Usar `date` e `line_id` na listagem inicial de viagens. Ajustar os filtros se a WebApp tiver um caso de consumo diferente.
- Fechar os campos e a rota dos horários quando se definir a leitura necessária à #16.
- Confirmar no teste entre os dois serviços que o Ticketing reconhece os códigos `200` e `404` do Core. A proposta do #51 já permite preparar os requisitos desta rota.

## Evidência e conclusão

- Contrato OpenAPI documentado, testes de sucesso e erro, evidência de integração e CI.
- PR associado à issue #24, log da sessão e entrada no índice de IA.

## Referências

- [Contrato proposto pelo Ticketing](https://github.com/metroisjustabus/ProjectMetroASD/blob/7a29768/contracts/openapi/core.yaml#L10-L26)
- [Requisitos do projeto](https://github.com/metroisjustabus/ProjectMetroASD/blob/b589f71/docs/requirements.md)
- [Modelo de dados](https://github.com/metroisjustabus/ProjectMetroASD/blob/b589f71/docs/planning/Dados_Seed.md)
- [Seed de linhas e paragens](https://github.com/metroisjustabus/ProjectMetroASD/blob/b589f71/docs/seed/01-rede-paragens-linhas.md)
- [Seed de horários e calendário](https://github.com/metroisjustabus/ProjectMetroASD/blob/b589f71/docs/seed/02-horarios-calendario.md)

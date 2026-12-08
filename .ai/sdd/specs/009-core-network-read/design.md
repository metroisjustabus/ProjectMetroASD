# Desenho — API de leitura da rede no Core

## Rastreabilidade

| Requisito | Elemento do desenho |
|---|---|
| RN-01 | Rota de consulta por ID e consulta a `trip_instances` |
| RN-02 | Rotas de linhas e paragens sobre `lines`, `stops` e `line_stops` |
| RN-03 | Listagem de viagens com filtro de data e linha |
| RN-04 | SQLite do Core, migrações versionadas e seed repetível |
| RN-05 | OpenAPI, testes e preservação do router atual |

## Componentes

- `services/core/main.go` abre a base de dados do Core, aplica as migrações e carrega o seed antes de servir pedidos. A variável `DB_PATH` permite escolher a localização da base, com `core.db` como valor proposto por omissão.
- `services/core/internal/store` usa `database/sql` e o mesmo driver SQLite puro em Go da proposta de Ticketing, `modernc.org/sqlite` `v1.34.5`. As operações leem os dados persistidos através de consultas parametrizadas e usam o contexto do pedido.
- `services/core/internal/api` regista as rotas públicas no router Gin atual. Os handlers validam filtros, chamam o store e devolvem JSON. O Core e o Ticketing comunicam por HTTP e mantêm os seus módulos Go e bases de dados separados.
- `contracts/openapi/core.yaml` documenta as rotas e os schemas de sucesso e erro, incluindo o contrato de viagem por ID já proposto pelo Ticketing.

## Interfaces HTTP

| Rota pública | Resposta de sucesso | Casos específicos |
|---|---|---|
| `GET /api/trips/{trip_instance_id}` | `200` com a projeção do #63, incluindo `id`, o código da linha em `line_id`, `status`, `disruption` e `stops`. | O SQLite confirma a existência do ID. O percurso da viagem de demonstração mantém-se. Para viagens persistidas sem horários, `stops` é `[]` até à #26. Um ID sem correspondência devolve `404`. |
| `GET /api/lines` | `200` com lista de linhas com `id`, `code`, `name`, `color` e `is_active`. | Ordenação por `code`. |
| `GET /api/lines/{line_id}/stops` | `200` com lista de paragens e `sequence_order`. | Ordenação por `sequence_order`. `404` se a linha não existir. |
| `GET /api/stops` | `200` com lista de paragens com `id`, `code`, `name`, `zone`, `latitude` e `longitude`. | Ordenação por `code`. Coordenadas em falta aparecem como `null`. |
| `GET /api/stops/{stop_id}` | `200` com os campos da paragem e `lines`, a lista das linhas que a servem. | `404` se a paragem não existir. |
| `GET /api/trips?date=YYYY-MM-DD&line_id=...` | `200` com lista de instâncias com `id`, `line_id`, `trip_template_id`, `departure_time`, `date`, `direction` e `status`. | `departure_time` é a hora planeada no terminal de origem, no formato `HH:mm:ss` e em `Europe/Lisbon`, combinada com a data de serviço. Ordenação pela partida e depois pelo ID. `line_id` é opcional. `400` para uma data em falta ou inválida ou um `line_id` presente e vazio. |

Listas sem resultados devolvem `[]`. Uma falha de leitura devolve `500`. Os erros das rotas de catálogo e listagem usam `{"error":"<código>","message":"<mensagem>"}`. A rota de detalhe mantém o erro JSON do #63, com o campo `error`. Em particular, `404` significa que o identificador consultado não tem correspondência e permite ao cliente Ticketing reconhecer uma viagem desconhecida.

O router mantém `/health`, `/api/hello`, os assets e o fallback do frontend. Pedidos a rotas desconhecidas no prefixo `/api` recebem um `404` em JSON. O fallback para o HTML mantém-se nas rotas do frontend.

## Dados e arranque

- A migração inicial cria as tabelas documentadas `lines`, `stops`, `line_stops`, `day_types`, `day_type_exceptions`, `trip_templates` e `trip_instances`. As chaves estrangeiras são internas ao Core e ficam ativas em cada ligação SQLite.
- `line_stops` liga linhas e paragens e guarda `sequence_order`. As coordenadas e as distâncias em falta no seed são representadas por `NULL` na base de dados. Os nomes, códigos e sequências seguem os documentos de seed.
- Os horários recorrentes são tratados como horas locais do template. `trip_instances.date` indica o dia de serviço em `Europe/Lisbon`. Geram-se instâncias na janela documentada de `D−1` a `D+7`, escolhendo o tipo de dia pelas exceções de calendário ou pelo dia da semana. A base de regras de fuso horário do Go deve estar disponível também no contentor.
- Cada instância tem a chave única `(trip_template_id, date)`. O seed, executado numa transação, associa os códigos estáveis a UUIDs e insere os registos em falta. Repetir o seed preserva os IDs e dados das instâncias existentes. Os testes fornecem ao seed uma data fixa.
- As migrações são aplicadas por ordem e registadas numa tabela `schema_migrations`, usando o padrão do Ticketing. Falhas ao abrir, migrar ou carregar a base são registadas e fazem falhar o arranque do Core.

## Validação

1. Criar uma base temporária, aplicar as migrações e correr o seed duas vezes para a mesma data. Reabrir a base e verificar que os IDs se mantêm.
2. Testar a consulta de uma viagem existente, um ID desconhecido e uma falha de leitura. Confirmar a resposta JSON e os códigos HTTP.
3. Testar linhas e paragens, incluindo a ordem das paragens e linhas de uma paragem. Testar listas vazias e os filtros de data e linha com várias instâncias persistidas.
4. Executar a suite do Core, incluindo `/health` e `/api/hello`. Verificar o fallback do frontend e o `404` de uma rota API desconhecida.
5. Testar a consulta de viagens entre Core e Ticketing com uma viagem do seed e um ID desconhecido, usando o contrato do #51. Guardar a evidência de `200` e `404` no Core e de como o Ticketing interpreta as respostas.

## Ficheiros previstos

- `services/core/main.go`, `services/core/go.mod` e `services/core/go.sum`.
- `services/core/internal/api/`, `services/core/internal/store/` e `services/core/migrations/`, com os testes correspondentes.
- `contracts/openapi/core.yaml`.

## Referências

- [Contrato proposto pelo Ticketing](https://github.com/metroisjustabus/ProjectMetroASD/blob/7a29768/contracts/openapi/core.yaml#L10-L26)
- [Modelo de dados](https://github.com/metroisjustabus/ProjectMetroASD/blob/b589f71/docs/planning/Dados_Seed.md)
- [Seed de linhas e paragens](https://github.com/metroisjustabus/ProjectMetroASD/blob/b589f71/docs/seed/01-rede-paragens-linhas.md)
- [Seed de horários e calendário](https://github.com/metroisjustabus/ProjectMetroASD/blob/b589f71/docs/seed/02-horarios-calendario.md)

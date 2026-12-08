# Requisitos — API de leitura da rede no Core

## Rastreabilidade

| Requisito da spec | Origem |
|---|---|
| RN-01 — Confirmar uma viagem por ID | Issue #24, contrato do PR #51, AM-02, IN-02 |
| RN-02 — Consultar linhas e paragens | FR2, FR3, IN-02 |
| RN-03 — Listar viagens por data | Issue #24, AM-01, AM-02, MI-09 |
| RN-04 — Persistir os dados da rede | NFR4, regras de dados do projeto |
| RN-05 — Documentar e verificar a API | Issue #24, NFR8 |

## Requisitos funcionais

### RN-01 — Confirmar uma viagem por ID

- `GET /api/trips/{trip_instance_id}` é público. Consulta uma instância persistida no Core pelo seu ID, tratado como uma string opaca.
- Uma correspondência devolve `200` com `id` no JSON. Um identificador sem correspondência devolve `404`. Uma falha de leitura devolve `500`.
- O resultado confirma a existência da instância. A rota permite ao Ticketing distinguir uma viagem desconhecida de uma falha do Core.
- **Aceitação** — Consultar uma viagem persistida devolve o mesmo ID. Consultar um ID sem correspondência devolve `404`. O teste de integração verifica que o Ticketing reconhece os dois resultados.

### RN-02 — Consultar linhas e paragens

| Endpoint | Resposta esperada |
|---|---|
| `GET /api/lines` | `200` com a lista de linhas e os seus identificadores e nomes. |
| `GET /api/lines/{line_id}/stops` | `200` com as paragens da linha, na ordem de `sequence_order`. `404` se a linha não existir. |
| `GET /api/stops` | `200` com a lista de paragens e os seus identificadores e nomes. |
| `GET /api/stops/{stop_id}` | `200` com a paragem e as linhas que a servem. `404` se a paragem não existir. |

- As consultas são públicas. Uma lista sem resultados devolve `200` e `[]`.
- **Aceitação** — Um teste com paragens inseridas fora de ordem verifica a sequência da linha. Um teste de detalhe confirma as linhas que servem a paragem. Os testes cobrem linhas e paragens inexistentes.

### RN-03 — Listar viagens por data

- `GET /api/trips` é público. Exige `date=YYYY-MM-DD` com uma data de calendário válida e aceita o filtro opcional `line_id`. A data é o dia de serviço em `Europe/Lisbon`.
- A resposta `200` lista instâncias da data escolhida e, quando há filtro, da linha pedida. Cada item inclui o ID da instância, o ID da linha, a data de serviço, o ID do template recorrente e a hora de partida planeada no terminal de origem.
- Uma data ausente ou inválida e um filtro `line_id` vazio devolvem `400`. Uma consulta válida sem correspondências devolve `200` e `[]`.
- **Aceitação** — Usar dados com várias linhas e datas para verificar os dois filtros. Confirmar que duas partidas com horas diferentes são distinguíveis e que instâncias de dias distintos podem referir o mesmo template. Testar uma data inválida e uma consulta válida sem resultados.

### RN-04 — Persistir os dados da rede

- Os dados de linhas, paragens, calendário e viagens são mantidos no SQLite do Core, com migrações versionadas e segundo o modelo documentado. As consultas leem os registos persistidos.
- O seed usa os dados documentados para a rede. Reexecutá-lo para a mesma data preserva os IDs existentes e evita duplicados. Os testes usam uma data controlada.
- **Aceitação** — Executar o seed duas vezes, reabrir a base de dados e verificar que os IDs usados pelas consultas se mantêm.

### RN-05 — Documentar e verificar a API

- O OpenAPI documenta endpoints, parâmetros, respostas de sucesso e erros em JSON. Os campos adicionais e os formatos finais ficam definidos no design.
- O Core mantém `/health`, `/api/hello` e as rotas atuais da WebApp. As consultas da rede funcionam mesmo com os restantes serviços desligados.
- **Aceitação** — A suite inclui casos de sucesso, parâmetros inválidos, recursos inexistentes e listas vazias. Os testes existentes do Core continuam a passar.

## Âmbito da entrega

- A primeira entrega verificável é a consulta de uma viagem por ID com dados persistidos. A issue #24 inclui as restantes consultas descritas nesta spec.
- O contrato de horários por paragem fica para o alinhamento com a #16. As alterações operacionais de atrasos, cancelamentos e desvios pertencem às issues #26 e #22.

## Evidência

- OpenAPI, resultados dos testes do Core, execução de CI e teste de integração Core–Ticketing.
- PR associado à [issue #24](https://github.com/metroisjustabus/ProjectMetroASD/issues/24) e registo de utilização de IA.

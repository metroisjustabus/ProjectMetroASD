# API de leitura da rede no Core

## Fonte

- [Issue #24](https://github.com/metroisjustabus/ProjectMetroASD/issues/24) · Task 19 no GitHub
- M3 · Core Backend · Rafael Gomes · prioridade alta
- Requisitos da issue: FR2 e NFR4. Regras aplicáveis: FR3, AM-01, AM-02, IN-02 e MI-09.
- Consumidores: Ticketing ([PR #51](https://github.com/metroisjustabus/ProjectMetroASD/pull/51)) e WebApp ([issue #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16)).

## Problema

O Core ainda não expõe os dados da rede. O Ticketing tem uma proposta de contrato para confirmar se uma viagem existe e testa essa integração com um Core simulado. A WebApp precisa de dados do Core para mostrar linhas, paragens e viagens.

## Resultado pretendido

O Core responde a consultas públicas sobre a rede e as instâncias de viagem a partir da sua base de dados. As respostas e os erros ficam documentados no OpenAPI e verificados com testes automatizados.

## Âmbito proposto

- Consulta de linhas, paragens e instâncias de viagem, incluindo a ordem das paragens de uma linha.
- Consulta de uma viagem por ID para que o Ticketing possa confirmar a sua existência.
- Migrações e dados de teste para a API, a partir do modelo e dos dados da rede já documentados.

## Tarefas relacionadas

- Interface de consulta da rede e apresentação de horários ([#16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16)).
- Autenticação ([#20](https://github.com/metroisjustabus/ProjectMetroASD/issues/20)), recálculo de atrasos ([#26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26)) e gestão de cancelamentos e desvios ([#22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22)).

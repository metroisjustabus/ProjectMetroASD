# Consulta pública da rede na WebApp

## Origem

- [Issue #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16), Task 15, M3, WebApp
- FR2 para consulta de linhas e paragens, FR3 para o detalhe de uma paragem e suas linhas, FR4 para consulta de chegadas e partidas por dia da semana
- IN-02 para acesso público, AM-01 e AM-02 para calendário e data de serviço, MI-09 para a hora de Lisboa

## Resultado pretendido

Uma pessoa consegue procurar a sua paragem, ver os percursos diretos e consultar o horário para o dia escolhido. A vista Linhas permite percorrer as paragens de uma linha por ordem e abrir o mesmo detalhe. A página distingue carregamento, ausência de resultados e falha do serviço. A UI segue a referência visual que entrou na `develop` pelo [PR #64](https://github.com/metroisjustabus/ProjectMetroASD/pull/64).

## Ponto de partida

O [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56) disponibiliza o catálogo da rede e lista instâncias por data. A [issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26) trabalha sobre horários de uma viagem. A #16 precisa de acordar a leitura no sentido inverso, a partir de uma paragem e de um dia.

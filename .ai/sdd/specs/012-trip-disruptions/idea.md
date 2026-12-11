# Cancelamentos e desvios de viagens

- [Issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22) · Task 21 · M3 Core Backend · Rafael Gomes
- FR7 e FR8 definem a informação sobre cancelamentos e desvios. AM-09 cobre o alcance das ocorrências, AM-11 descreve os desvios e MI-04 define o ciclo ativo e resolvido.

## Problema

O Core já tem estados de viagem e um campo para a linha de destino do desvio. A aplicação precisa de registar o que aconteceu, refletir o efeito nas paragens restantes e conservar o histórico para a consulta do passageiro e para o staff.

## Primeiro resultado verificável

Num cenário de quatro paragens, um membro do staff regista um cancelamento a partir da terceira. A consulta continua a mostrar as duas primeiras e identifica a terceira e a quarta como canceladas. Noutra viagem, um desvio indica a linha de destino e identifica as paragens do percurso original que deixam de ser servidas.

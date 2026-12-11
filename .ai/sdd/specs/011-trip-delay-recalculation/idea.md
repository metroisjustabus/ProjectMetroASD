# Recálculo de chegadas por atraso

- [Issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26) · Task 20 · M3 Core Backend · Rafael Gomes
- FR6 e AM-10 definem o recálculo. AM-08 define o objetivo de atualização da vista do passageiro em cerca de cinco segundos, via SSE ou polling. MI-09 define UTC para armazenamento e Europe/Lisbon para apresentação.

## Problema

Uma viagem com atraso precisa de mostrar aos passageiros novas horas estimadas para as paragens que ainda vai servir. A ordem da viagem e os horários planeados devem continuar disponíveis.

## Primeiro resultado verificável

Numa instância de viagem com quatro paragens, aplicar seis minutos de atraso a partir da terceira. As duas primeiras mantêm as horas já registadas. A terceira e a quarta passam, por exemplo, de 08:20 e 08:30 para 08:26 e 08:36. Repetir a atualização mantém as mesmas estimativas.

## Integração

O [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56) já cria as instâncias datadas e o campo `delay_minutes`. A tabela `stop_schedules` está no modelo de dados e ainda não existe na migração desse PR. As estimativas devem poder ser consumidas pela [UI da rede #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16) e pelo [live tracking #21](https://github.com/metroisjustabus/ProjectMetroASD/issues/21).

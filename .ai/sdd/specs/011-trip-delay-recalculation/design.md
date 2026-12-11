# Desenho — Recálculo de chegadas por atraso

- [Issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26) · Task 20 · Core Backend · FR6
- Base de implementação proposta: Core do [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56).

## Rastreabilidade

| Requisito | Elemento do desenho |
|---|---|
| AT-01 | Identificador da ocorrência e sequência por instância |
| AT-02 | Atraso total em minutos aplicado ao horário planeado |
| AT-03 | Validação da sequência e transação no SQLite do Core |
| AT-04 | Consulta pública de horários por viagem e atualização da WebApp |
| AT-05 | Migração aditiva, consulta de existência compatível e testes |

## Dados e migração

- Criar `stop_schedules` numa migração aditiva. Usar os nomes do modelo para `id`, `trip_instance_id`, `stop_id`, `scheduled_arrival`, `scheduled_departure`, `estimated_arrival` e `status`. Cada ocorrência tem um ID próprio e referências à viagem e à paragem no SQLite do Core.
- Propor o campo adicional `sequence_order`, inteiro positivo e único por instância. A sequência pertence à viagem e já reflete o seu sentido. Uma viagem pode passar duas vezes pelo mesmo `stop_id`. O ID da ocorrência distingue as duas passagens e a sequência permite ordenar a leitura e o recálculo.
- Representar as horas como `TEXT` com instantes completos em UTC, no formato RFC 3339. A data de serviço continua na instância. Uma chegada depois da meia-noite mantém a mesma viagem e usa o dia de calendário correto no instante. A WebApp apresenta em Europe/Lisbon.
- Usar a migração de rede do #56 como pré-requisito. Escolher o número da nova migração na base final e coordená-lo com a migração da #20. Instâncias existentes ficam disponíveis desde a aplicação da migração, mesmo antes de receberem horários por paragem.
- Propor horários sintéticos e explícitos num cenário de teste ou perfil de demonstração escolhido, com identificação da origem. A carga normal de horários depende de a equipa definir a matriz de tempos por paragem ou fornecer um conjunto de horários. Uma instância só fica com horários quando existe uma fonte explícita para os preencher.

## Atualização no Core

A operação interna recebe o ID da viagem, o ID da primeira ocorrência ainda por servir e o atraso total, em minutos. A origem operacional da atualização fornece a ocorrência. A hora dos servidores e os horários planeados, por si sós, representam informação insuficiente para inferir quais as paragens já servidas.

1. Validar o atraso e abrir a transação de escrita do `Store`. O SQLite do #56 já está configurado com `_txlock=immediate`. Usar a mesma transação para a leitura, validação e escrita.
2. Ler a instância e as ocorrências pela sua ordem. Verificar que a primeira ocorrência indicada pertence à viagem e corresponde a uma paragem a servir. Como proposta para integração com #22, devolver um conflito perante uma viagem cancelada ou desviada, até existir uma regra acordada para a combinação de estados.
3. Calcular as chegadas estimadas das ocorrências a servir a partir desse ponto. Aplicar `chegada planeada + atraso total`, mantendo as estimativas das ocorrências anteriores. Preservar registos de paragens marcadas como `SKIPPED` ou `NOT_SERVED`.
4. Verificar a ordem das chegadas estimadas entre as ocorrências a servir, incluindo a fronteira com a última ocorrência anterior preservada. Se o atraso ou as novas horas forem inválidos, devolver um erro e reverter a transação.
5. Guardar as novas estimativas e `trip_instances.delay_minutes` em conjunto. Propor `DELAYED` com atraso positivo e `NORMAL` com atraso zero para as viagens inicialmente normais ou atrasadas. Repetir a mesma atualização conserva o resultado. O valor zero repõe as horas planeadas no segmento recalculado quando a ordem se mantém válida.

O primeiro incremento liga esta operação a testes do Core. A exposição de uma operação de escrita a staff deve usar a autorização da #20 e ser coordenada com a gestão de ocorrências da #22. O contrato `TripDelayed` e a publicação para notificações devem ser acordados com #31 e #28. O recálculo e a consulta de horários conseguem ser testados apenas com o Core.

## Contrato de leitura proposto

`GET /api/trips/{trip_instance_id}/stop-schedules` é público. Devolve `200` com o ID da viagem, o estado atual, o atraso total em minutos e a lista de horários na ordem dessa instância. A leitura deve obter o estado da viagem e as estimativas na mesma consulta SQLite, para corresponderem à mesma atualização.

| Campo | Conteúdo |
|---|---|
| `trip_instance_id`, `status`, `delay_minutes` | Identidade, estado e atraso atuais da instância |
| `stops[].id`, `stop_id`, `sequence_order` | Identidade da ocorrência, paragem e posição |
| `stops[].scheduled_arrival`, `scheduled_departure`, `estimated_arrival` | Horas planeadas e chegada estimada em UTC |
| `stops[].status` | Estado da ocorrência conforme o modelo |

- Uma instância conhecida sem horários guardados devolve a lista `stops: []`. Uma instância desconhecida devolve `404`. Uma falha de leitura devolve `500` com o formato de erro JSON do Core.
- Preservar o comportamento de `GET /api/trips/{trip_instance_id}` usado pelo Ticketing. O novo contrato fica em `contracts/openapi/core.yaml`.
- A consulta de horários por viagem continua disponível. A #21 já faz polling do detalhe da viagem a cada cinco segundos. Para cumprir AM-08, o Core passa a incluir as mesmas estimativas nesse detalhe, usando uma única leitura SQLite para a identidade, o atraso e as paragens. A WebApp mantém o endpoint e o polling que já utiliza.

## Validação

- Testar atraso positivo, repetição, redução e atraso zero sobre os mesmos horários planeados. Verificar paragens anteriores preservadas, segunda ocorrência da mesma paragem, separação entre instâncias e mudança de dia.
- Confirmar rollback perante instância inexistente, ocorrência alheia, atraso inválido ou violação de ordem. Verificar que a leitura mantém os valores anteriores quando a atualização falha.
- Aplicar a migração a uma cópia da base do #56. Confirmar a consulta de viagem existente, a lista vazia quando faltam horários, a resposta de viagem desconhecida e a persistência após reabrir a base.
- Testar a consulta antes e depois do atraso. Coordenar com #21 para verificar a atualização da apresentação e guardar o resultado no log da spec.

## Decisões pedidas nesta revisão

- Confirmar a proposta de guardar a sequência por instância e de usar instantes completos em UTC nos horários.
- Confirmar o endpoint de leitura e o polling proposto para a #21.
- Validar com a equipa a fonte dos horários de demonstração e a origem da indicação de paragem restante. A gestão de atrasos diferentes por paragem de AM-10 e a combinação de estados com a #22 continuam decisões de integração.

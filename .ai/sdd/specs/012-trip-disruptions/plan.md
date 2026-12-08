# Plano — Gestão de cancelamentos e desvios

## Objetivo

Entregar a [issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22) no Core. O primeiro incremento cobre o registo, a consulta, a resolução e a retoma de uma instância de viagem. A expansão para ocorrências por linha, paragem e período, prevista em AM-09, fica para um incremento seguinte, com o âmbito final da issue a confirmar pela equipa.

## Propostas para validação

| Tema | Proposta |
|---|---|
| Registo e estado da viagem | Criar a tabela `disruptions` prevista no modelo. Guardar o registo da ocorrência e atualizar a projeção em `trip_instances` na mesma transação. Usar `CANCELLED` ou `DIVERTED` e, no desvio, indicar `diverted_to_line_id`. Preservar os horários planeados e o histórico. |
| Início do efeito | Usar o ID da primeira ocorrência de paragem afetada, seguindo a sequência por instância da #26. O operador fornece a referência. Validar que essa ocorrência pertence à viagem e preservar as anteriores. Definir no desenho onde se guarda essa referência, porque o modelo atual da ocorrência tem `stop_id` e uma paragem pode aparecer duas vezes. |
| Cancelamento | Mostrar na consulta pública as paragens restantes como canceladas enquanto a ocorrência produz efeito. Preservar os horários planeados como referência e a sequência já percorrida. |
| Desvio | Usar inicialmente a linha de destino, uma das opções previstas em AM-11. Mostrar as paragens originais omitidas como não servidas e indicar a linha de destino. Definir com a #21 como representar a sequência do desvio e de onde vêm as estimativas desse segmento. |
| Sobreposição | Na primeira entrega, cada viagem tem no máximo um cancelamento ou desvio ativo. Um segundo registo incompatível devolve conflito. |
| Resolução e retoma | Resolver encerra a ocorrência e preserva o histórico e o estado operacional da viagem. A retoma depende de confirmação explícita do staff. Perante um atraso ainda válido, a viagem volta a `DELAYED`. Se o staff confirmar que a viagem retoma sem atraso, volta a `NORMAL`. Uma viagem suprimida continua `CANCELLED`. |
| Acesso e contratos | Reservar registo, resolução e retoma a `STAFF` no Core, usando a sessão e a proteção CSRF da #20 nos pedidos da WebApp. Manter a consulta de viagens pública. Alinhar a leitura com a #21 e preservar a rota de confirmação de viagem do #56 usada pelo Ticketing. |

## Sequência proposta

1. Acordar a representação da ocorrência, da primeira paragem afetada e da linha de desvio. Separar o primeiro incremento por viagem da expansão para linha, paragem e período. Fechar a semântica de fim, resolução e sobreposição antes de definir os contratos de escrita.
2. No desenho, especificar a migração aditiva, as transições e os contratos REST. Usar a base de rede do #56, a sequência de horários da #26 e a autorização da #20. Coordenar a numeração das migrações na integração.
3. Após aprovação das tarefas, implementar e testar primeiro o registo e a consulta de um cancelamento por viagem. Acrescentar desvio para outra linha e resolução, verificando o estado e o histórico na base de dados.
4. Validar com o live tracking da #21. Alinhar os contratos `TripCancelled`, `TripDiverted` e `DisruptionResolved` com #31 e #28. Na base analisada, os três schemas ainda são placeholders. O primeiro ensaio de estado e leitura pode ser feito apenas no Core.

## Plano de validação

- Cancelar a partir da terceira de quatro paragens. Confirmar que as anteriores continuam consultáveis e que só a viagem afetada muda de estado.
- Desviar para uma linha válida e verificar a indicação da linha de destino e das paragens omitidas. Testar linha desconhecida, instância inexistente e ocorrência de paragem de outra viagem.
- Resolver uma ocorrência e confirmar que o histórico continua consultável. Verificar os casos de ocorrência sobreposta, atraso anterior e rejeição de um pedido inválido sem alterações parciais.
- Verificar os papéis de acesso e a compatibilidade das consultas do #56 e da #26. Registar o que foi confirmado no Core e, na integração, o que o passageiro vê na #21.

## Decisões em aberto

- Definir se a primeira entrega por viagem basta para a #22 ou se a expansão para os outros âmbitos de AM-09 faz parte da mesma entrega.
- Confirmar como se escolhe a primeira ocorrência em operação e como o passageiro distingue o percurso original da linha de desvio. A disponibilidade de horários por paragem também condiciona a demo.
- Acordar como o operador confirma a retoma e a validade do atraso anterior, bem como o tratamento temporal das ocorrências programadas.

## Referências

- [Requisitos FR7, FR8, AM-09, AM-11 e MI-04](https://github.com/metroisjustabus/ProjectMetroASD/blob/87bd136/docs/requirements.md)
- [Modelo de dados do Core](https://github.com/metroisjustabus/ProjectMetroASD/blob/87bd136/docs/planning/Dados_Seed.md)
- [PR #56 — API da rede](https://github.com/metroisjustabus/ProjectMetroASD/pull/56)
- [#20 — Autenticação](https://github.com/metroisjustabus/ProjectMetroASD/issues/20) · [#21 — Live tracking](https://github.com/metroisjustabus/ProjectMetroASD/issues/21) · [#26 — Recálculo de chegadas](https://github.com/metroisjustabus/ProjectMetroASD/issues/26)

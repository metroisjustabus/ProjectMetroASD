# Desenho — Cancelamentos e desvios de viagens

- [Issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22) · Task 21 · Core Backend · FR7, FR8
- Bases propostas para integração: a rede do #56, os horários da #26 e a sessão do Core da #20.

## Rastreabilidade

| Requisito | Elemento do desenho |
|---|---|
| OC-01 | Registo de ocorrência por instância e identificação por ID de ocorrência de paragem |
| OC-02 | Estado de viagem cancelada e efeito sobre as paragens a partir da posição indicada |
| OC-03 | Linha de destino e identificação explícita das paragens omitidas |
| OC-04 | Resolução da ocorrência e confirmação separada da retoma |
| OC-05 | Transações do Core, papel `STAFF`, controlo CSRF e consultas compatíveis |

## Dados e migração

- Criar `disruptions` no SQLite do Core com as colunas do modelo, chaves estrangeiras internas e datas em UTC. Neste incremento são usados `scope=TRIP` e os tipos `CANCELLATION` e `DIVERSION`. A estrutura de âmbitos do modelo fica disponível para a expansão posterior.
- Guardar na ocorrência a referência à primeira ocorrência afetada de `stop_schedules`. No desvio, guardar também a linha de destino e a lista dos IDs das ocorrências efetivamente omitidas. A lista é pequena, pertence à própria ocorrência e pode ser guardada como um array JSON validado pelo Core. Conservar estes dados no histórico mesmo após a retoma.
- Propor um campo `current_disruption_id` em `trip_instances` para indicar qual ocorrência governa o estado operacional. Essa referência pode apontar para uma ocorrência já resolvida, por exemplo quando uma viagem continua suprimida. O Core verifica que a ocorrência pertence à mesma instância.
- Guardar a decisão tomada na resolução (`AWAITING_RESUME` ou `KEEP_OUTCOME`) e a hora de retoma quando existir. `KEEP_OUTCOME` regista que o cancelamento ou desvio é o desfecho operacional. Assim, a hora de resolução e a hora de retoma podem ser diferentes e o histórico mantém o desfecho.
- A migração é aditiva. Usar um novo número depois de confirmar as migrações da #20 e da #26. Viagens preexistentes começam com a referência de ocorrência vazia.

## Transições no Core

| Ação | Alteração |
|---|---|
| Registar cancelamento | Criar ocorrência `ACTIVE`, ligar a referência à viagem e mudar o estado operacional para `CANCELLED`. |
| Registar desvio | Validar a linha de destino e as ocorrências omitidas. Criar ocorrência `ACTIVE`, ligá-la à viagem e guardar `DIVERTED` e a linha de destino. |
| Resolver ocorrência | Passar a `RESOLVED` e guardar a hora de fim. O operador indica se uma retoma ainda pode ser confirmada ou se o resultado operacional é definitivo. A viagem conserva o estado, a referência e o atraso registado. |
| Confirmar retoma | Exigir ocorrência resolvida com `AWAITING_RESUME`, ainda ligada à viagem. O operador fornece a primeira paragem que falta servir e confirma o atraso total válido, incluindo zero. A viagem passa a `DELAYED` ou `NORMAL`. Limpar a referência operacional e a linha de desvio da viagem e guardar a hora da retoma no histórico. |

- Executar cada alteração numa transação com o bloqueio de escrita já configurado no Core. Um segundo cancelamento ou desvio para a mesma viagem enquanto a referência estiver em uso devolve conflito. Resolver ou retomar uma ocorrência desatualizada também devolve conflito. Proteger a atualização contra alterações concorrentes e manter o resultado anterior se uma escrita falhar.
- Na retoma, reutilizar o cálculo de horários a partir da hora planeada da #26 dentro da mesma transação. Preparar um ponto de reutilização interno que aceite a transação do chamador. A operação normal de atraso da #26 continua a rejeitar uma viagem enquanto estiver cancelada ou desviada.
- Na primeira entrega, o Core regista o início e a resolução no momento em que aceita as respetivas operações. A execução futura de ocorrências programadas e a expansão por linha, paragem e período ficam por desenhar.

## Contrato REST proposto

| Operação | Entrada e resultado |
|---|---|
| `POST /api/trips/{trip_instance_id}/disruptions` | Recebe o tipo, `first_stop_schedule_id` e uma descrição. Num desvio, inclui `destination_line_id` e `omitted_stop_schedule_ids`. Devolve `201` com o ID e o estado da ocorrência. |
| `POST /api/disruptions/{disruption_id}/resolve` | Recebe o desfecho `AWAITING_RESUME` ou `KEEP_OUTCOME`. Devolve o registo resolvido e o estado operacional atual da viagem. |
| `POST /api/disruptions/{disruption_id}/resume` | Recebe a primeira ocorrência ainda por servir e o atraso total confirmado. Devolve a retoma registada e o estado atualizado. |
| `GET /api/trips/{trip_instance_id}/disruptions` | Consulta pública com a indicação da ocorrência operacional atual, se existir, e o histórico dessa viagem. A resposta contém informação de serviço para o passageiro. |

Usar erros JSON do Core. Propor `400` para dados malformados ou ocorrências de paragem incompatíveis, `404` para recursos inexistentes e `409` para conflitos de estado. Nas escritas, exigir sessão e papel `STAFF` no Core. Reutilizar da #20 a validação de origem e do token CSRF nos pedidos da WebApp, com `401` para sessão inválida e `403` para falhas de papel ou CSRF. As integrações e os endpoints ficam documentados no OpenAPI do Core.

## Leitura dos horários e ligação à #21

- Acrescentar ao resultado de `GET /api/trips/{trip_instance_id}/stop-schedules` o resumo da ocorrência atual, quando existir, e um efeito operacional nas ocorrências afetadas. As tabelas de horários conservam as horas planeadas e os estados originais. A resposta distingue o estado do horário e o efeito calculado.
- Um cancelamento acrescenta o efeito `CANCELLED` a partir da primeira ocorrência afetada. Um desvio acrescenta `NOT_SERVED` às ocorrências omitidas e expõe a linha de destino. O staff indica a lista de omissões porque a presença da mesma paragem nas duas linhas, por si só, tem informação insuficiente para inferir se será servida pelo desvio.
- O passageiro pode consultar a linha de destino usando as rotas da #24. A representação da sequência efetiva do desvio e das suas estimativas depende dos dados acordados com a #21.
- Consultar a referência atual e os seus efeitos na mesma leitura do estado da viagem. Manter a resposta da consulta de existência de viagem usada pelo Ticketing. O histórico mostra o que aconteceu nas paragens já percorridas depois de uma retoma.

## Testes e integrações

- Registar cancelamento na terceira de quatro paragens e confirmar as duas anteriores, o efeito nas restantes, o estado da viagem e a independência de outra viagem da mesma linha.
- Testar desvio com uma paragem repetida ou partilhada e com omissões explicitamente escolhidas. Rejeitar uma ocorrência de outra instância, uma omissão anterior à primeira afetada e um destino inexistente.
- Testar resolução com desfecho definitivo e retoma pendente, retoma com atraso e sem atraso, repetição, estado desatualizado, pedidos concorrentes e rollback. Confirmar que resolver uma viagem suprimida preserva o cancelamento.
- Verificar os papéis, CSRF, a compatibilidade das consultas atuais e os dados públicos antes e depois de cada operação. Repetir os casos da #26 para confirmar que a integração preserva a regra de cálculo de atraso.
- Alinhar com #31 e #28 a emissão de `TripCancelled`, `TripDiverted` e `DisruptionResolved` após persistência e o contrato a consumir nas notificações. O primeiro ensaio de estado e leitura funciona com o Core e a sua base de dados.

## Decisões pedidas nesta revisão

- Confirmar que na resolução o staff distingue **retoma possível** de **desfecho definitivo**. A retoma continua a exigir uma confirmação própria.
- Confirmar que o staff indica as paragens omitidas num desvio. Na primeira demonstração, a WebApp apresenta a linha de destino e o efeito nas paragens originais.
- Confirmar a rota e o formato da leitura com a #21. A equipa decide quando incluir ocorrências programadas e os âmbitos de linha, paragem e período.

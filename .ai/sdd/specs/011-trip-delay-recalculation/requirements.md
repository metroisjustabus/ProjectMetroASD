# Requisitos — Recálculo de chegadas por atraso

- [Issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26) · Task 20 · Core Backend
- Estado do documento: rascunho para revisão. O plano da spec 011 foi aprovado.

## Rastreabilidade

| Requisito | Origem |
|---|---|
| AT-01 — Identificar a viagem e as paragens restantes | Issue #26, FR6, AM-02, AM-10 |
| AT-02 — Calcular as chegadas estimadas de forma determinística | Issue #26, FR6, AM-10 |
| AT-03 — Preservar a ordem e guardar a atualização em conjunto | Issue #26, FR6, MI-09 |
| AT-04 — Disponibilizar horários e estimativas ao passageiro | FR4, FR6, AM-08, IN-02, MI-09 |
| AT-05 — Integrar com os registos e consultas existentes | PR #56, NFR4, NFR8 |

FR6 é o requisito direto do recálculo. A issue também inclui FR10, que o documento de requisitos atribui à compra de bilhetes. A correção da rastreabilidade na issue fica por confirmar.

## AT-01 — Viagem e paragens restantes

- Cada atualização identifica uma instância de viagem datada e a primeira ocorrência de paragem ainda por servir na sequência dessa viagem.
- O conjunto afetado começa nessa ocorrência, inclusive. As ocorrências anteriores e as restantes viagens mantêm os seus horários e estimativas.
- **Aceitação** — Numa viagem de quatro paragens com a terceira como primeira restante, só a terceira e a quarta são recalculadas. Outro registo do mesmo itinerário, com um ID de instância diferente, mantém as suas estimativas. Se a mesma paragem ocorrer duas vezes, escolher a segunda ocorrência preserva a primeira.

## AT-02 — Recálculo determinístico

- Para um atraso uniforme, a chegada estimada de cada paragem abrangida resulta da chegada planeada mais o valor total do atraso em minutos. As chegadas e partidas planeadas são preservadas.
- Uma nova atualização usa o atraso total indicado. Um valor zero volta a alinhar com a chegada planeada as estimativas das paragens abrangidas.
- **Aceitação** — Para chegadas planeadas às 08:20 e às 08:30, um atraso de 6 minutos produz 08:26 e 08:36. Repetir mantém 08:26 e 08:36. Substituir por 3 minutos produz 08:23 e 08:33. Aplicar zero repõe 08:20 e 08:30, desde que a sequência temporal continue válida.

## AT-03 — Ordem temporal e consistência

- As chegadas estimadas mantêm uma ordem temporal não decrescente na sequência da viagem, incluindo a fronteira entre a última ocorrência preservada e a primeira recalculada.
- O Core valida que a instância existe, que a ocorrência pertence à viagem e que o atraso é um número inteiro de minutos igual ou superior a zero. Uma entrada inválida ou uma atualização que quebre a sequência recebe um erro e preserva o estado anterior.
- As estimativas e o atraso da instância ficam visíveis em conjunto, numa única atualização persistente. O cálculo usa instantes completos, guardados em UTC, e mantém a data de serviço e o identificador da instância.
- **Aceitação** — Testar uma instância inexistente, uma ocorrência de outra viagem, um atraso negativo e uma redução que colocaria a primeira chegada recalculada antes da anterior. Em cada erro, verificar que o atraso anterior e as estimativas persistidas se mantêm. Num cenário de mudança de dia, 23:58 mais 6 minutos resulta em 00:04 do dia seguinte, associado à mesma instância.

## AT-04 — Consulta das estimativas

- A consulta pública disponibiliza as chegadas planeadas e estimadas por ocorrência de paragem, na ordem da viagem. A apresentação usa a hora de Europe/Lisbon.
- A leitura devolve as estimativas atuais depois do sucesso da atualização. A integração com a vista do passageiro tem o objetivo de mostrar a alteração em cerca de cinco segundos, conforme AM-08. A rota e o mecanismo de atualização ficam para o desenho com #16 e #21.
- **Aceitação** — Consultar uma viagem antes e depois do atraso. A segunda consulta devolve as novas estimativas, a mesma ordem e as mesmas horas planeadas. Na integração com a WebApp, medir o intervalo entre a atualização aceite e a sua apresentação ao passageiro.

## AT-05 — Migração e compatibilidade

- A migração aditiva do Core acrescenta os horários por paragem segundo o modelo do projeto. Preserva as instâncias datadas e a consulta de existência de viagem usada pelo Ticketing.
- Os testes do Core cobrem a aplicação da migração, a persistência após reabrir a base e os cenários de recálculo e erro. O contrato de leitura acordado fica documentado em OpenAPI.
- **Aceitação** — Aplicar a migração a uma cópia de uma base do #56 que tenha uma viagem conhecida. Confirmar que a consulta dessa viagem mantém o ID e que as estimativas persistem após reabrir a base.

## Decisões em aberto para o desenho

- Acordar a fonte dos horários planeados por paragem. Os cenários automatizados usam horários definidos nos próprios testes enquanto a fonte da demonstração está por decidir.
- Acordar quem fornece a primeira ocorrência ainda por servir, como se referenciam as ocorrências e como se registam os atrasos distintos por paragem previstos em AM-10. A primeira entrega verificável cobre o atraso uniforme.
- Alinhar as transições da viagem com a #22 e o contrato do evento `TripDelayed` com #31 e #28. O primeiro ensaio de recálculo usa o Core e a consulta de horários.

## Evidência

Testes do Core, execução de CI, teste de integração com a vista do passageiro, PR associado à #26 e registo de uso de IA.

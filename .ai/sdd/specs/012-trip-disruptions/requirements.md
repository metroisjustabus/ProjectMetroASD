# Requisitos — Cancelamentos e desvios de viagens

- [Issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22) · Task 21 · Core Backend · FR7 e FR8
- Rascunho do primeiro incremento, centrado numa instância de viagem.

## Rastreabilidade

| Requisito | Origem |
|---|---|
| OC-01 — Registar uma ocorrência para uma instância | Issue #22, FR7, FR8, AM-02, MI-05 |
| OC-02 — Refletir o cancelamento nas paragens afetadas | FR7, AM-09, MI-07 |
| OC-03 — Refletir o desvio e a linha de destino | FR8, AM-11 |
| OC-04 — Resolver a ocorrência e confirmar a retoma | MI-04, MI-07, integração com #26 |
| OC-05 — Garantir consistência, acesso e compatibilidade | NFR4, NFR8, MI-05, integração com #20 e #56 |

## OC-01 — Registo por viagem

- Um operador com papel `STAFF` regista um cancelamento ou desvio para uma instância datada. Indica a primeira ocorrência de paragem afetada. O registo tem a sua própria identidade, hora de início e estado.
- A ocorrência de paragem pertence à viagem e identifica uma posição concreta na sequência. O Core valida também a existência da viagem e, nos desvios, da linha de destino.
- **Aceitação** — Registar com sucesso um cancelamento e um desvio em viagens distintas. Usar uma viagem em que uma paragem aparece duas vezes e confirmar que escolher a segunda ocorrência preserva a primeira. Rejeitar uma ocorrência de paragem de outra viagem.

## OC-02 — Cancelamento

- O estado operacional da viagem passa a `CANCELLED`. A consulta pública identifica o cancelamento a partir da primeira ocorrência afetada e preserva as ocorrências anteriores e os horários planeados.
- As restantes instâncias da mesma linha e data mantêm o seu estado e horários.
- **Aceitação** — Cancelar uma viagem de quatro paragens a partir da terceira. A primeira e a segunda mantêm a informação anterior. A terceira e a quarta aparecem como canceladas. Outra viagem da linha continua disponível com os dados anteriores.

## OC-03 — Desvio

- O estado operacional da viagem passa a `DIVERTED`. A consulta pública indica a linha de destino e identifica as paragens omitidas do percurso original como não servidas. O segmento já percorrido e as horas planeadas ficam preservados.
- O desenho define como a linha de destino e o segmento omitido são identificados no contrato de leitura da #21, incluindo passagens partilhadas pelas duas linhas.
- **Aceitação** — Registar um desvio válido, consultar a linha de destino e confirmar as paragens omitidas. Rejeitar um desvio para uma linha inexistente e preservar o estado e os horários da viagem.

## OC-04 — Resolução e retoma

- Resolver encerra a ocorrência, guarda o momento da resolução e conserva o registo no histórico. O estado operacional da viagem mantém-se até uma confirmação explícita de retoma por `STAFF`.
- Se a viagem retomar com um atraso confirmado como válido, fica em `DELAYED` e mantém esse atraso. Se retomar sem atraso confirmado pelo staff, fica em `NORMAL` após atualizar os valores relevantes de atraso e estimativas em articulação com a #26. Uma viagem suprimida continua em `CANCELLED`.
- **Aceitação** — Partir de uma viagem atrasada e cancelá-la. Resolver a ocorrência e verificar que a viagem continua cancelada. Num cenário de retoma confirmada, verificar que volta a `DELAYED` com o atraso indicado como válido. Testar separadamente uma retoma sem atraso e uma viagem suprimida cujo cancelamento foi resolvido. Em todos os casos, verificar que o histórico continua consultável.

## OC-05 — Consistência, acesso e compatibilidade

- O Core atualiza o registo da ocorrência e os dados operacionais da viagem em conjunto. Uma tentativa incompatível com outro cancelamento ou desvio ativo devolve conflito. Erros de validação preservam a ocorrência, os horários e o estado anteriores.
- Os pedidos de registo, resolução e retoma verificam a sessão e o papel `STAFF` no servidor. As alterações iniciadas pela WebApp usam a proteção CSRF da #20. A consulta operacional da viagem pelo passageiro continua pública.
- A consulta de existência de viagem usada pelo Ticketing conserva o contrato do #56. As horas planeadas e estimadas da #26 continuam disponíveis para a vista da viagem.
- **Aceitação** — Testar alterações concorrentes ou sobrepostas, falha de escrita, falta de sessão, sessão de passageiro e rejeição de CSRF. Confirmar que os pedidos rejeitados preservam o estado anterior e que as consultas existentes continuam a funcionar.

## Âmbito e decisões para o desenho

- A primeira entrega é por viagem. A equipa confirma em que incremento entram linha, paragem e período, de acordo com AM-09.
- Acordar como identificar as paragens efetivamente omitidas e como apresentar o segmento desviado. Definir como o operador indica a primeira ocorrência afetada e como confirma que a viagem retoma, com ou sem atraso.
- Acordar a ativação e o fim de ocorrências programadas, bem como os critérios para saber que uma viagem foi suprimida ou já terminou.
- Acordar com a #21 o contrato de consulta do passageiro e com #31 e #28 os contratos de eventos.

## Evidência

Testes de criação, atualização, consulta, histórico e acesso por papel. Teste de integração com a vista do passageiro quando disponível. OpenAPI, execução do CI, PR associado à #22 e registo de uso de IA.

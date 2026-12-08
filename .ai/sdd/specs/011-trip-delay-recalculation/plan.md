# Plano — Recálculo de chegadas por atraso

## Objetivo

Entregar a [issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26) sobre a base SQLite do [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56). O primeiro resultado verificável é recalcular as horas de chegada das paragens restantes de uma viagem datada e disponibilizar as estimativas para consulta. A issue também refere FR10, que os requisitos do projeto atribuem à compra de bilhetes. O plano adota FR6 como requisito direto e regista a divergência para confirmação.

## Propostas para validação

| Tema | Proposta |
|---|---|
| Dados de partida | Usar as instâncias de viagem do Core e acrescentar `stop_schedules` numa migração própria. Manter as horas planeadas e guardar as estimativas em separado. Confirmar a numeração da migração na integração, porque a #20 também introduz uma migração do Core. |
| Paragens afetadas | Receber a primeira paragem ainda por servir na ordem da viagem. Aplicar o recálculo a partir desse ponto. Confirmar de onde vem essa informação e como é representada quando a mesma paragem aparece mais do que uma vez no percurso. Nos testes iniciais, fornecê-la na preparação do cenário. |
| Regra de recálculo | Para o atraso uniforme de AM-10, calcular cada estimativa a partir da hora planeada mais o atraso total atual, em minutos. Ao receber novamente os mesmos dados, conservar o resultado. Um valor zero repõe a hora planeada nas paragens abrangidas. Confirmar como se registam os atrasos distintos por paragem previstos em AM-10. |
| Ordem e atomicidade | Validar a ordem temporal antes de persistir. Se os dados propostos colocarem uma estimativa antes da paragem anterior, devolver um erro sem atualização parcial. Guardar as estimativas e o atraso da viagem na mesma transação. Confirmar a interação com cancelamentos e desvios da #22 antes de definir as transições de estado. |
| Consulta e atualização | Alinhar a leitura pública de horas planeadas e estimadas com #16 e #21. Preservar a rota por ID do #56 usada pelo Ticketing. No desenho, acordar a rota de horários e como a WebApp recebe alterações na janela de cerca de cinco segundos prevista em AM-08. |
| Integração com eventos | Coordenar o contrato `TripDelayed` com #31 e #28. O ficheiro de schema ainda é um placeholder na base analisada. O primeiro ensaio de recálculo usa o SQLite do Core e a consulta de horários. |

## Sequência proposta

1. Acordar a origem dos horários de cada paragem e a indicação da primeira paragem ainda por servir. O seed do #56 tem partidas por linha, tipo de dia e sentido. A fonte consultada não fornece a matriz de tempos entre paragens. Para testar o cálculo podem usar-se horários explícitos de teste, identificados como dados sintéticos.
2. Especificar a persistência de horários, as entradas e a leitura pública. Alinhar o contrato com os consumidores #16 e #21 e a origem da alteração com #22.
3. Após aprovação das tarefas, implementar a migração aditiva, casos de teste determinísticos, o recálculo no Core e a leitura necessária à WebApp.
4. Verificar no Core e com a WebApp que o horário planeado e o estimado distinguem uma viagem atrasada. Registar o teste de integração, CI e PR.

## Plano de validação

- Aplicar atraso uniforme no meio da viagem e confirmar que só as paragens restantes são recalculadas.
- Repetir a mesma atualização, substituir o atraso por outro e testar atraso zero mantendo as horas planeadas de origem.
- Testar mudança de dia, dados inválidos, viagem inexistente, ordem inválida e outra viagem na mesma linha. Confirmar que erros preservam o estado anterior e que o recálculo afeta apenas a instância selecionada.
- Aplicar a migração a uma base com viagens do #56 e confirmar que os seus IDs e as consultas atuais continuam disponíveis. Validar o cenário de atualização do passageiro com o #21 quando o contrato estiver acordado.

## Referências

- [Requisitos e regras AM-08, AM-10 e MI-09](https://github.com/metroisjustabus/ProjectMetroASD/blob/87bd136/docs/requirements.md)
- [Modelo de dados do Core](https://github.com/metroisjustabus/ProjectMetroASD/blob/87bd136/docs/planning/Dados_Seed.md)
- [Seed de horários](https://github.com/metroisjustabus/ProjectMetroASD/blob/87bd136/docs/seed/02-horarios-calendario.md)

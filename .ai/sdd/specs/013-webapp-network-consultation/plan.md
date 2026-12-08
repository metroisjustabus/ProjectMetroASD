# Plano — Consulta pública da rede na WebApp

## Percurso

Listar as linhas, abrir uma linha para ver as suas paragens por ordem, escolher uma paragem e apresentar as linhas que a servem e os seus horários. Reutilizar `GET /api/lines`, `GET /api/lines/{line_id}/stops` e `GET /api/stops/{stop_id}` do [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56). A consulta é pública (IN-02) e segue `design/README.md` e `design/index.html` da `develop`.

## Decisões para aprovar

| Decisão | Proposta | Motivo |
|---|---|---|
| Dia da semana e data de serviço (FR4, AM-01, AM-02, MI-09) | Mostrar opções com o dia da semana e a data concreta, começando em hoje, dentro da janela de horários disponibilizada. Enviar ao Core a data local em `YYYY-MM-DD`. | O passageiro escolhe o dia da semana que lhe interessa e o Core pode aplicar o calendário correto, incluindo feriados e exceções. |
| Informação de cada passagem (FR4, FR5, FR6) | Mostrar linha, sentido, chegada planeada e partida planeada. Apresentar as horas em `Europe/Lisbon`, pela ordem das partidas. A monitorização das estimativas em tempo real fica no live tracking da #21. | Fixa o âmbito da consulta de horários e permite reutilizar a mesma fonte de dados do Core. |
| Fonte dos horários (FR4, AM-01) | Usar ocorrências persistidas em `stop_schedules`. Para desenvolver e demonstrar, preparar um conjunto pequeno, explícito e identificado como demonstração, sujeito a validação da equipa. Usar um horário completo quando a equipa disponibilizar os tempos entre paragens. | O seed já tem frequências e partidas de terminais. Os testes anteriores alimentaram `stop_schedules` com exemplos explícitos, porque a carga normal ainda não gera horários completos por paragem. |

## Contrato de leitura a validar no desenho

Propor uma consulta pública ao Core, `GET /api/stops/{stop_id}/schedules?date=YYYY-MM-DD`, que leia as ocorrências da paragem e do dia de serviço na SQLite do Core. Cada passagem deve identificar a ocorrência, a linha e o sentido e devolver as duas horas planeadas em UTC. A proposta mantém a consulta por viagem da #26 disponível para os seus consumidores.

Prever `200` com lista vazia quando não existem registos para a data numa paragem conhecida, `404` para uma paragem desconhecida e `400` para uma data em falta ou inválida. A interface distingue a lista vazia de um erro de carregamento. Quando uma passagem ultrapassar a meia-noite, tornar visível a mudança de dia.

## Sequência proposta

1. Aprovar as decisões de planeamento. Fixar os critérios FR2–FR4 e fechar o contrato no desenho, incluindo o tratamento do dia de serviço e dos feriados.
2. Reutilizar o catálogo do #56 e coordenar a leitura de `stop_schedules` com a #26. Ligar a primeira versão a dados do Core com um cenário de teste explícito.
3. Implementar a página e validar o fluxo em computador e telemóvel. Guardar a evidência do teste e do CI no registo da tarefa.

## Validação prevista

- Consultar uma linha ativa, verificar a ordem das paragens e confirmar as linhas de uma paragem partilhada.
- Consultar dois dias de serviço, incluindo um feriado, e verificar as chegadas e partidas da paragem em hora de Lisboa.
- Verificar estados de carregamento, resposta vazia, indisponibilidade, data inválida e paragem desconhecida.
- Confirmar que os horários de demonstração ficam identificados e que a consulta pública funciona sem sessão.

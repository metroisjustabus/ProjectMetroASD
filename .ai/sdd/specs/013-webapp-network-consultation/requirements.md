# Requisitos — Consulta pública da rede na WebApp

[Issue #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16), Task 15. O [plano](plan.md) e os requisitos abaixo foram aprovados por Rafael.

## FR2 — Consultar linhas e paragens

- A WebApp apresenta as linhas disponibilizadas pelo Core. Ao escolher uma linha, mostra as respetivas paragens na ordem do percurso.
- A consulta é pública do início ao fim (IN-02). Cada paragem apresentada pode ser aberta para consulta dos seus detalhes.
- **Aceitação** — Sem iniciar sessão, abrir a lista de linhas, escolher uma linha conhecida e confirmar que a lista da página respeita a ordem devolvida pelo Core. Abrir uma paragem dessa lista.

## FR3 — Consultar uma paragem

- O detalhe identifica a paragem escolhida e apresenta as linhas que a servem. A lista inclui as correspondências com outras linhas.
- A UI distingue uma paragem desconhecida de uma paragem conhecida sem horários para o dia escolhido.
- **Aceitação** — Abrir uma paragem partilhada por duas linhas e confirmar que ambas aparecem, independentemente da linha a partir da qual a paragem foi aberta.

## FR4 — Consultar chegadas e partidas por data

- O seletor apresenta o dia da semana e a respetiva data dentro da janela de horários disponibilizada. Usa o dia atual de Lisboa inicialmente, quando disponível.
- O horário corresponde à paragem e à data de serviço selecionadas. O calendário do Core considera sábados, domingos, feriados e exceções registadas (AM-01, AM-02).
- Cada passagem mostra a linha, o sentido, a chegada planeada e a partida planeada. As passagens são ordenadas pela partida. As horas são apresentadas em `Europe/Lisbon` (MI-09). Uma passagem após a meia-noite mantém a data de serviço da viagem e indica o dia em que ocorre.
- O objetivo desta página é consultar os horários planeados. A apresentação de estimativas operacionais é tratada no live tracking da #21.
- **Aceitação** — Para a mesma paragem, selecionar um dia útil e um feriado com horários distintos e confirmar que aparecem as passagens corretas. Incluir uma passagem que cruza a meia-noite. Mudar rapidamente entre duas datas e confirmar que a página termina com o horário da data selecionada.

## Estados e apresentação

- Durante o carregamento, a página informa o utilizador. Uma resposta vazia mostra que o horário está indisponível para a combinação selecionada. Uma falha da consulta apresenta uma mensagem de erro e permite tentar novamente (NFR1, NFR2).
- A consulta da rede e dos horários depende do Core. A indisponibilidade de Ticketing ou Notification permite continuar a consultar os dados disponíveis.
- A interface segue a referência visual em `design/` e é utilizável em computador e telemóvel. Os estados são comunicados em texto.
- **Aceitação** — Simular carregamento, lista vazia e erro. Confirmar que os três estados são distintos e que a recuperação de um erro permite voltar a consultar. Com Ticketing e Notification indisponíveis e o Core operacional, concluir o percurso público.

## Dados e integração

- O catálogo vem do Core do [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56). Os horários por paragem usam as ocorrências persistidas em `stop_schedules`, em coordenação com a [#26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26). O contrato da consulta por paragem fica definido no desenho.
- O cenário de demonstração usa horários explícitos identificados como dados de demonstração, sujeitos a validação da equipa. O preenchimento de um horário completo depende da disponibilização dos tempos entre paragens.
- **Aceitação** — Correr o fluxo com WebApp e Core e uma base de teste. Confirmar que as ocorrências apresentadas provêm da resposta do Core. Registar o teste e a execução de CI na evidência da #16.

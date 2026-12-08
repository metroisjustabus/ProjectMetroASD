# LOG-054 — Recálculo de chegadas por atraso

- **Data** — 2026-12-05
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento, implementação e testes
- **Tarefa** — Tarefa 20, issue #26, spec 011
- **Ferramenta de IA** — ChatGPT Work / Codex
- **Autonomia** — 80% (estimativa de Rafael)
- **Tempo humano** — 80 min (estimativa de Rafael)

## Contexto e resultado

- Rafael concordou em preparar a spec de atrasos enquanto a API de leitura da rede aguarda revisão.
- O Codex cruzou os critérios da issue com FR6, AM-08, AM-10 e com a migração e o seed da #24. A migração introduz instâncias datadas e `delay_minutes`. Os horários por paragem ainda precisam de ser persistidos na tabela prevista no modelo.
- A spec 011 ficou em `plan:draft`. O plano propõe recalcular as chegadas estimadas das paragens restantes a partir das horas planeadas, preservar a ordem temporal e testar repetição, atraso zero e mudança de dia. A origem dos horários por paragem, a identificação da primeira paragem restante e o contrato para o live tracking ficam por acordar.
- Rafael aprovou o plano e autorizou o avanço. A spec passou por `plan:approved` e está em `requirements:draft`. O rascunho cobre a seleção das paragens, recálculo e repetição, ordem temporal, consulta e compatibilidade com as viagens do #56.
- Rafael aprovou os requisitos. A spec passou por `requirements:approved` e avançou para `design:draft`. O desenho propõe sequenciar as ocorrências por viagem, usar instantes completos em UTC, atualizar atraso e horários numa transação e disponibilizar uma rota pública de consulta. O contrato da WebApp e a fonte dos horários da demonstração ficam por validar.
- Rafael aprovou o desenho. A spec passou por `design:approved` e avançou para `tasks:draft`. A checklist detalha seis tarefas. O primeiro resultado verificável é o recálculo e a consulta das chegadas estimadas no Core. A verificação na WebApp fica ligada à #21.

## Implementação e validação

- Rafael aprovou a checklist de tarefas e autorizou a implementação. A spec passou por `tasks:approved` e avançou para `implementation:in-progress`.
- A implementação está na branch local `feature/M3-trip-delay-recalculation`, a partir de `87bd136` do PR #56. O Core persiste as ocorrências em `stop_schedules`, recalcula o atraso numa transação e disponibiliza os horários por viagem em `GET /api/trips/{trip_instance_id}/stop-schedules`.
- A migração adotou o número 0003 para coexistir com a migração de autenticação 0002. A aplicação dos dois ficheiros sobre a base de rede foi verificada nas duas ordens com as chaves estrangeiras ativas.
- Num teste da rota do Core sobre uma base com uma viagem do #56, o atraso de seis minutos a partir da terceira ocorrência mudou 08:20 e 08:30 para 08:26 e 08:36. As duas primeiras horas e as horas planeadas ficaram preservadas. A consulta de existência de viagem manteve o mesmo ID para o Ticketing.
- Passaram os testes do Core, também com deteção de condições de corrida, incluindo repetição, inversão de ordem, atraso zero, mudança de dia e rollback. O Core compilado respondeu às rotas esperadas num ensaio HTTP local. O contrato OpenAPI passou a verificação de referências e chaves duplicadas.
- A validação visual no live tracking, os dados da demonstração e a execução de CI ficam pendentes. A simulação local usa horários de teste e chama a operação interna do Core. A branch está local.

- Em 2026-12-06, a suite do Core voltou a passar com deteção de condições de corrida. No ensaio HTTP conjunto com a #22, foram criados horários de teste numa base temporária. A retoma com seis minutos de atraso preservou as horas planeadas e alterou as estimativas das duas últimas paragens de 08:20/08:30 para 08:26/08:36. O seed normal cria a viagem, mas ainda devolve a lista vazia de horários por paragem.

- Em 2026-12-07, foram isoladas as alterações da #26 numa cópia da integração local de `develop` (`dd80236`) com a versão publicada do #56 (`b99f4a2`). A preparação preservou a descrição do endpoint usado por Ticketing e os logs já presentes. Passaram o vet, os testes do Core com deteção de corridas, a compilação e a verificação de referências e chaves do OpenAPI. A revisão do #56, a validação com live tracking e o CI do futuro PR ficam pendentes.

## Referências

- [Issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26)
- [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56)
- [Plano da spec 011](../../.ai/sdd/specs/011-trip-delay-recalculation/plan.md)
- [Requisitos da spec 011](../../.ai/sdd/specs/011-trip-delay-recalculation/requirements.md)
- [Desenho da spec 011](../../.ai/sdd/specs/011-trip-delay-recalculation/design.md)
- [Tarefas da spec 011](../../.ai/sdd/specs/011-trip-delay-recalculation/tasks.md)

## Integração e validação de 8 de dezembro

Rafael pediu para adiantar a #26 e validar o cenário no tracking para preparar a defesa. O patch foi alinhado com o #56 em `5728206`, incluindo o contrato OpenAPI, o router e o índice de IA. O detalhe já consultado pela WebApp passou a ler as estimativas do SQLite e a indicar o atraso. A rota específica dos horários mantém-se disponível.

Na viagem de teste, o atraso de seis minutos a partir da terceira ocorrência manteve 08:00 e 08:10. As estimativas nas restantes passaram de 08:20 e 08:30 para 08:26 e 08:36. O Chromium mostrou a alteração sem recarregar em cerca de 5,4 segundos, incluindo a chamada que aplicou a atualização. A perda de ligação ao Ticketing manteve o tracking disponível.

Passaram a formatação, vet, testes com deteção de corridas e builds dos três serviços Go e lint, 40 testes e build da WebApp. O ensaio HTTP confirmou consulta da rede, compra e validação idempotentes, ocupação e gestão de subscrições e preferências. Em cópias locais distintas, passaram os testes da #22 e o ensaio Chromium por HTTPS da consulta da rede, autenticação e bilhética da #16 e da #20. O CI com RabbitMQ real passou no #56. A integração desta versão da #26 com RabbitMQ e a publicação para GitHub ficam pendentes.

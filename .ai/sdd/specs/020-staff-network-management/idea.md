# Gestão da rede e horários por Staff

## Fonte

- [Issue #86](https://github.com/metroisjustabus/ProjectMetroASD/issues/86), M3
- P7 (lacuna registada em docs/requirements.md), FR2–FR4, AM-01, AM-02, MI-05, MI-07, MI-09, NFR1, NFR4, NFR8
- Responsável: Rafael Gomes
- Prioridade: média

## Problema

O Core fornece catálogo, calendários e horários públicos por seed. Não existem operações de manutenção com sessão Staff.

## Resultado pretendido

Staff autenticado consegue manter linhas e paragens, a composição de uma linha, partidas/horários e exceções de calendário. As alterações públicas decorrem dos dados persistidos e os registos históricos permanecem consultáveis.

## Decisão do membro

Rafael confirmou em 2026-12-09 que a gestão deve ser implementada nesta entrega, incluindo linhas, paragens e horários.

## Questões de planeamento

O modelo aprovado tem referências históricas e unicidade em line_stops e trip_templates, mas não permite desativar todos esses registos. A gestão precisa de um mecanismo de versionamento e de definir quando se aplicam alterações de horários e de percurso. A proposta consta no plano.

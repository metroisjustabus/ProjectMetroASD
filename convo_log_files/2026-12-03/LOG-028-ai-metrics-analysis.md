---
id: LOG-028
date: 2026-12-03
member: João Canais
phase: Medição / Análise crítica
task: 32 — Analisar métricas de utilização de IA (issue #38)
spec: 007-ai-metrics-analysis
tool: Claude Code (Opus 5.5)
autonomy: POR COMPLETAR
human_minutes: POR COMPLETAR
---

# Implementação da spec 007 (métricas de uso de IA)

## Prompts (texto integral do membro)

1. > agora faz as 5 tasks documentando fazendo tudo em 5 branchs tudo bem
2. Respostas às perguntas do agente: `Aprovo as 5` (tasks), `Todos da develop` (branches),
   `Docker (Recomendado)` (testes Go).
3. > feature/M3-ticketing-specs este branch é suposto anexares as informações de cada branch em cada branch e eliminares este branch feature/M3-ticketing-specs

## O que o agente fez

- Ramo `feature/M3-ai-metrics` criado da `develop` só com a spec 007.
- T2: `docs/report/ai_metrics.sh` (bash + awk + git + gh, sem linguagem nova). Lê a tabela de
  resumo, verifica cada commit com `git cat-file -e` e cada PR com `gh pr view`, junta as
  execuções de CI com `gh run list --limit 500`, e calcula registos, autonomia média e tempo
  humano por membro, fase e ferramenta (com e sem os registos não verificáveis).
- T3: `ai-log-gaps.md` e `ai-metrics-data.md` gerados. Duas execuções seguidas dão o mesmo
  `ai-log-gaps.md` (os dados de CI mudam com novas execuções, o que está dito no ficheiro).
- T4 (rascunho): `ai-metrics.md` com a análise crítica; cada número foi comparado por script
  com os ficheiros gerados.
- Resultado principal: LOG-003, LOG-004 e LOG-005 referem commits que não existem
  (`7f8a12b`, `3a91c4d`, `9b20e11`); ficam fora das métricas até os autores confirmarem (D18).
  8 registos (LOG-012 a LOG-019) têm campos por preencher.

## O que fica para o membro

- T1: perguntar aos autores sobre LOG-003/004/005 e os campos "POR COMPLETAR".
- T4: revisão da análise por outro membro e nova execução do script depois de os registos
  LOG-020 a LOG-028 entrarem na `develop`.
Por isso a spec fica em `implementation:in-progress`.

## Erros / correções

- O primeiro texto da análise dizia "26 commits" verificados; a verificação automática dos
  números mostrou 21. Corrigido antes do commit.
- O `.status` desta spec fica em `implementation:in-progress` (T1 e T4 dependem de pessoas).

## Evidência

Ramo `feature/M3-ai-metrics`; commit `0890d82`; PR #54 para `develop` (sem merge).

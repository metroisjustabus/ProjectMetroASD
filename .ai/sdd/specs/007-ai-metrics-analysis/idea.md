# Analysis of AI Usage Evidence and Metrics

## Source

- Task plan ID: 33 (`docs/planning/Plano_Tarefas.md`)
- Issue: #38 — [Task 32][AGENTIC] Analisar métricas de utilização de IA
- Milestone: Final delivery (11 Dec)
- Requirements: project statement "Measurement & Critical Analysis" (30 % of the grade)
- Owner: João Canais
- Priority: Alta

## Problem

`docs/AI_LOGS.md` collects one entry per task, but several entries are incomplete
("POR COMPLETAR", "commit pendente"), some reference commits that do not exist (LOG-003, LOG-004,
LOG-005), and nothing yet turns the entries into metrics or a critical analysis.

## Intended Outcome

A section for the final report (and its data) with:

- Totals per member, phase, tool: entries, autonomy %, human minutes.
- Defects and rework found in AI output (from "Resultado / Erros"), and which practice caught
  them (human review, CI, tests, deliberate failure).
- CI/CD behaviour: success/failure rate of runs (`gh run list`), failures caused by AI changes.
- Where agents were effective, where they failed, and which practices helped (SDD, AGENTS.md,
  idempotency tests).

## Candidate Scope

- Clean-up list of AI log entries that need data from their authors (no invented values).
- Script or reproducible commands that extract metrics from `docs/AI_LOGS.md` and GitHub.
- Analysis text and tables/charts.

## Non-goals

- Filling other members' entries with guessed values.

## Open Questions For Planning

See D18–D19 in `plan.md`.

# Requirements - Analysis of AI Usage Evidence and Metrics

## Traceability

| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| MX-01 Log quality check | Measurement & Critical Analysis | D18 |
| MX-02 Reproducible extraction | Measurement & Critical Analysis | — |
| MX-03 Metrics | Measurement & Critical Analysis | — |
| MX-04 Critical analysis | Measurement & Critical Analysis | D19 |

## Functional Requirements

### MX-01 - Log quality check

- List every `docs/AI_LOGS.md` entry with missing fields ("POR COMPLETAR", "commit pendente")
  or evidence that does not exist in git/GitHub, with the member responsible.
- LOG-003/004/005 confirmed with their authors; template examples are marked and excluded (D18).
- No value is invented; gaps are reported as gaps.

### MX-02 - Reproducible extraction

- A script under `docs/report/` (D19) parses the summary table of `docs/AI_LOGS.md` and, with
  `gh`, collects PR and CI run data; its output is committed next to it.

### MX-03 - Metrics

- Per member, phase and tool: number of entries, mean autonomy %, total human minutes.
- Defects/rework found in AI output and the practice that caught them.
- CI/CD runs: total, success rate, failures linked to AI-produced changes.

### MX-04 - Critical analysis

- `docs/report/ai-metrics.md`: where agents were effective, where they failed or needed
  intervention, which practices (SDD, `AGENTS.md`, tests, CI gates, human review) prevented or
  detected problems, with references to log entries.

## Non-functional Constraints

Every number traceable to a log entry, commit or CI run.

## Evidence Requirements

Script, its output, PR reviewed by another member, AI log entry.

## Approval

Approved by João Canais on 2026-12-03.

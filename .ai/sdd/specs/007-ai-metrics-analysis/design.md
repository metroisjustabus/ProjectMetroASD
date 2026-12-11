# Design - Analysis of AI Usage Evidence and Metrics

## Traceability

| Requirement | Design element |
|---|---|
| MX-01 | `docs/report/ai-log-gaps.md` (generated) |
| MX-02 | `docs/report/ai_metrics.sh` (bash + awk, already used in the repo) |
| MX-03 | `docs/report/ai-metrics-data.md` (generated tables) |
| MX-04 | `docs/report/ai-metrics.md` (written analysis) |

## Design Summary

A bash/awk script (no new language or dependency, `AGENTS.md` §2; bash is already used by
`run_latest.sh` and the workflows) reads the summary table of
`docs/AI_LOGS.md`, verifies each referenced commit with `git cat-file -e` and each PR / CI run
with `gh`, and writes Markdown tables. The analysis text is written by the team using those
tables.

## Components And Interfaces

`bash docs/report/ai_metrics.sh` → writes `ai-log-gaps.md` and `ai-metrics-data.md`.
CI data: `gh run list --limit 500 --json conclusion,name,headBranch,createdAt`.

## Data

Inputs only; outputs are committed Markdown files.

## Failure Handling

Missing `gh` auth → the script still produces log metrics and marks CI data as unavailable.

## Files Expected To Change

`docs/report/*` (new folder under `docs/`, D19), `docs/AI_LOGS.md` (only marking LOG-003/004/005
after the authors confirm, D18).

## Validation

Re-running the script gives the same output; a reviewer spot-checks 5 numbers against the logs.

## Approval

Approved by João Canais on 2026-12-03, including the extra tables/columns and dependencies listed.

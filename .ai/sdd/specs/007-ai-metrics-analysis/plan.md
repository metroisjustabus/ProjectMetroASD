# Plan - Analysis of AI Usage Evidence and Metrics

## Objective

Turn `docs/AI_LOGS.md`, `convo_log_files/` and GitHub data into the metrics and critical analysis
the final report needs.

## Proposed Decisions

| ID | Question | Where it is open | Recommendation |
|---|---|---|---|
| D18 | What to do with LOG-003/004/005 (commits that do not exist, future dates, Prisma/Redis)? | Found on 2026-11-17 | Ask the authors; if they are template examples, mark them as such and exclude them from metrics. |
| D19 | Where does the analysis live? | Not documented | `docs/report/ai-metrics.md` needs a new folder under `docs/`; alternative: a section in an existing doc. Team decides. |

## Work Sequence

1. Human approves D18–D19 → `plan:approved`.
2. Requirements/design/tasks approved by a human.
3. Run once the logs exist; re-run before the final delivery to refresh the numbers.
4. PR to `develop`, AI log entry.

## Validation Plan

Every number traceable to a log entry, commit or CI run; another member reviews the analysis.

## Evidence To Retain

Extraction commands/script and their output, PR, AI log entry.

## Risks And Mitigations

| Risk | Mitigation |
|---|---|
| Incomplete logs | Request missing data early; report gaps instead of guessing |

## Exit Criteria

Analysis merged, reviewed by a human, numbers reproducible.

## Approval

Approved by João Canais on 2026-12-03: all proposed decisions accepted as recommended.

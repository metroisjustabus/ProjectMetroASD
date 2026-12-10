# Tasks - Analysis of AI Usage Evidence and Metrics

Branch: `feature/M3-ai-metrics` · Issue #38

## Task Checklist

- [ ] **T1 - Ask authors** about LOG-003/004/005 and every "POR COMPLETAR" field (MX-01).
  - The script lists them in `ai-log-gaps.md`; asking the authors is for the member (the agent cannot).
- [x] **T2 - Script** `docs/report/ai_metrics.sh` (MX-02).
- [x] **T3 - Generated tables** `ai-log-gaps.md`, `ai-metrics-data.md` (MX-01, MX-03).
- [ ] **T4 - Analysis** `ai-metrics.md` (MX-04), reviewed by another member.
  - Draft written by the agent; waiting for T1 answers, LOG-020+ in `develop` and a reviewer.
  - 2026-12-09: regenerated on `develop` (62 entries with LOG-071; LOG-020+ now merged). Analysis updated with the
    new numbers and two sections for the issue criteria: support / human decision / validation (§6)
    and normalised prompt summaries (§7). LOG-059/060 filled with marked agent estimates (member's
    decision). Still open: T1 (35 entries for their authors) and the review by another member.

## Completion Criteria

Numbers reproducible; PR with `Closes #38` reviewed; AI log.

## Approval

Approved by João Canais on 2026-12-03 ("Aprovo as 5").

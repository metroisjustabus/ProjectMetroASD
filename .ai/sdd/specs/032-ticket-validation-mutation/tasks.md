# Issue #93 implementation checklist

Execute one task per prompt. Follow AGENTS.md §§7–9 and the actual .status.
Only a human approves SDD phases. On T1, move tasks:approved to
implementation:in-progress. Check a box only when its verification passes.
Append the exact prompt, UTC timestamp, task and outcome to prompt-log.md here;
preserve prior entries. Record each task in docs/AI_LOGS.md and follow the
repository's conversation-log convention. Link evidence under
test-evidence/issue-93/. Stop after the requested task. Do not commit or push.

- [x] T1 — Select tool and scope (M1). Inspect the code and existing tests, compare viable tools briefly, pin the chosen version and demonstrate one scoped pilot mutation. Record limitations and the chosen commands. Exclude pilot results from campaign totals.
  - [Tool selection, pinned version and killed pilot mutant](../../../../test-evidence/issue-93/T1-tool-pilot.md). Pilot excluded from campaign totals.
- [x] T2 — Establish the normal baseline (M2). From services/ticketing run go test -count=1 ./... and the unmutated test command the tool will use. Check the concurrency tests with the repository's race configuration. Record the revision, environment, commands and results. Resolve or document failures before interpreting mutation scores.
  - [Unmodified baseline and race evidence](../../../../test-evidence/issue-93/T2-baseline.md). All three checks passed on `b283d8c`.
- [x] T3 — Measure the existing tests (M2). Run the campaign locally. Save raw results, reconcile outcome counts and report the score and denominator. Preserve evidence before modifying any tests.
  - [Campaign results and ledger](../../../../test-evidence/issue-93/T3-campaign.md). Reconciled 50 generated and 38 conclusive.
- [x] T4 — Analyse effectiveness (M3). Map mutants to single deduction, key replay/conflict and concurrency. Explain relevant survivors and missing operator coverage. Add focused tests where justified or document gaps. If tests change, verify them on unmodified source and repeat the comparable campaign. Keep both results.
  - [Effectiveness analysis and comparable rerun](../../../../test-evidence/issue-93/T4-effectiveness.md). Score moved from 15/38 to 18/38 after the focused replay subtest.
- [x] T5 — Verify and hand off (M4). Check that commands work from a clean checkout and that the evidence links resolve. Summarize counts, score definition, findings, any improvements and limitations in test-evidence/issue-93/README.md for #34. Run applicable checks. Mark implementation:done only when M1–M4 have evidence; leave final review to the human.
  - [Reproduction and issue #34 handoff](../../../../test-evidence/issue-93/README.md). Both campaigns reproduced from clean checkouts and M1–M4 are evidenced.

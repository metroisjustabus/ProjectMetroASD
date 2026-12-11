# LOG-087 — Issue #93, T4 effectiveness

## 2026-12-11T02:54:41Z — T4

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/032-ticket-validation-mutation/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/032-ticket-validation-mutation/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/032-ticket-validation-mutation/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/032-ticket-validation-mutation/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/032-ticket-validation-mutation/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/032-ticket-validation-mutation/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/032-ticket-validation-mutation/.status)Execute only T4 in .ai/sdd/specs/032-ticket-validation-mutation/tasks.md. Analyse the results for single journey deduction, identical-key replay, conflicting key reuse and concurrent validation. Cite mutant IDs, source changes and the tests or gaps that explain each finding. Identify any behaviour the tool did not mutate. If a meaningful survivor can be caught by a focused test, add it, verify it on the original code and repeat the campaign with comparable settings. Preserve the original score alongside the new result. Stop before T5. Do not commit or push.
~~~~

**Outcome:** Mapped mutations to the four validation invariants and documented unmutated SQL and concurrency mechanisms. Added a focused replay subtest with a non-null stop and a changed-stop conflict. The full suite, original-code control and focused race checks passed. Comparable rerun matched all patches and checksums; mutants 4, 23 and 24 moved from survived to killed and the conclusive score increased from 15/38 to 18/38. T4 complete. Stopped before T5 without committing or pushing.

**Evidence:** [test-evidence/issue-93/T4-effectiveness.md](../../test-evidence/issue-93/T4-effectiveness.md)

# LOG-089 — Issue #91, T4 purchase and validation idempotency

## 2026-12-11T01:35:09Z — T4 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T4 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Test purchase and validation separately. For each, send a valid request, replay it with the same Idempotency-Key and payload, then reuse the key with a different valid payload. Verify the replay returns the original result, the changed payload returns HTTP 409, and exactly one business effect persists. Record before-and-after evidence and stop after T4.
~~~~

**Outcome:** Purchase and validation independently returned 201, 200 with the original result, then 409 with `idempotency_conflict`. Fresh reads after every request confirmed one purchased ticket, one accepted validation, one journey consumed, and one occupancy increment on the original trip. T4 is complete. T5 did not start.

**Evidence:** [T4-ticketing-idempotency.md](../../test-evidence/issue-91/T4-ticketing-idempotency.md)

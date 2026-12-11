# LOG-090 — Issue #91, T5 notification deduplication

## 2026-12-11T01:42:04Z — T5 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T5 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Test both redelivery of the same event and delivery of a distinct event with the same deduplication_key. Prove the consumer processed the deliveries and only one notification exists per intended passenger and occurrence/type. Use a distinct occurrence as a control to show legitimate notifications still arrive. Stop after T5.
~~~~

**Outcome:** Consumer logs confirmed exact event deduplication and separate processing of the equivalent event with zero additional notifications. Each of the two subscribed passengers had one SENT notification for the first delay. A distinct occurrence added one SENT notification per passenger. The unsubscribed control received none; the queue drained and the DLQ stayed empty. T5 complete. T6 did not start.

**Evidence:** [T5-notification-deduplication.md](../../test-evidence/issue-91/T5-notification-deduplication.md)

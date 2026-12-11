# Issue #91 prompt log

## 2026-12-10T21:13:49Z — T1

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)Execute only T1 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md for issue #91. Follow the shared agent instructions in that file. Establish and verify the healthy local baseline, record the exact commands and evidence, update the logs and checklist, then stop. Do not commit or push but write commit message if any.
~~~~

**Outcome:** T1 blocked at HEAD `7eb231b`. Both `cat .ai/sdd/specs/031-integrated-failure-recovery/.status` and the directory listing confirmed that the status file is missing. Docker Compose version 5.8.1 is available. The stack and baseline checks await the human-recorded `tasks:approved` state. T1 remains unchecked.

## 2026-12-10T21:22:39Z — T1 resumed

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Resume T1 for issue #91. I have recorded tasks:approved in the spec’s .status. Set it to implementation:in-progress and execute the healthy local baseline checks in tasks.md. Record the commands and actual results. Preserve the earlier blocker entry and append this outcome. Check off T1 only if the baseline passes. Stop before T2. Do not commit or push.
~~~~

**Outcome:** Entered `implementation:in-progress`. The isolated stack, Chromium network and timetable, Staff/passenger authentication, Ticketing and Notification API reads, and RabbitMQ checks passed. Notification has no passenger WebApp route or implemented client on this revision, so the complete healthy baseline for the affected UI could not be verified and T1 remains unchecked. Stopped the isolated stack with volumes retained. T2 did not start.

**Evidence:** [LOG-085 report](../../../../test-evidence/issue-91/T1-baseline.md)

## 2026-12-10T21:33:26Z — T1 verified after merge

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)I’ve pulled the latest develop locally. Switch to test/failure-validation-recovery-idempotency and merge develop into it. Check git status first and preserve all staged, unstaged and untracked work, including the SDD files and T1 evidence. Use the actual test branch for verification.

Resolve any AI log conflicts by preserving both histories. LOG-075 already exists on develop, so renumber our colliding entries and update their references. Verify that develop is an ancestor of the test branch before resuming T1.

Then rebuild the isolated stack and finish T1 on the updated branch. Verify the healthy passenger Notifications page through the WebApp and record the actual results. Check off T1 only if all baseline checks pass. Stop before T2.

A merge commit is allowed if needed. Leave the T1 changes uncommitted and do not push.
~~~~

**Outcome:** Started from a clean test branch, preserved both AI histories and renumbered the existing T1 records to LOG-084 and LOG-085. Merge commit `a064267` contains local develop `72531f6`. The rebuilt isolated stack passed all T1 baseline checks, including the live passenger Notifications page in Chromium. Marked T1 complete and stopped before T2. Stopped the local stack with volumes retained. Left the T1 verification changes uncommitted and did not push.

**Evidence:** [LOG-086 report](../../../../test-evidence/issue-91/T1-baseline.md)

## 2026-12-10T21:43:36Z — T2 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T2 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Stop Notification while RabbitMQ stays healthy. Verify network and timetable consultation, capture the unavailable state in the WebApp, and publish a matching event. After restarting Notification, prove the intended passenger received the queued notification. Record actual results and stop after T2.
~~~~

**Outcome:** Stopped only Notification. RabbitMQ stayed healthy and Chromium displayed the Notifications unavailable state with HTTP 503. Fresh network and Coimbra-B timetable requests returned HTTP 200. Published one persistent matching TripDelayed event. The queue moved from zero to one ready event with no consumers. After restart the same signed-in passenger saw the matching SENT notification. The queue drained and the DLQ remained empty. T2 is complete and the isolated stack is restored. T3 did not start.

**Evidence:** [LOG-087 report](../../../../test-evidence/issue-91/T2-notification-recovery.md)

## 2026-12-11T01:29:20Z — T3 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T3 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Confirm Notification is healthy, then stop only Ticketing. Verify fresh network and timetable requests still work and capture what the WebApp shows for the affected feature. Restore Ticketing and demonstrate a successful retry through that feature. Stop after T3.
~~~~

**Outcome:** Confirmed Notification healthy with broker connected and passenger Notifications HTTP 200. Stopped only Ticketing. The WebApp catalogue returned 503 and displayed “Tickets are temporarily unavailable” with “Try again.” Fresh network and Coimbra-B timetable requests returned 200. After restart and Core proxy readiness, clicking “Try again” returned a fresh catalogue 200 and restored four ticket cards. T3 complete. Stack restored; T4 did not start.

**Evidence:** [LOG-088 report](../../../../test-evidence/issue-91/T3-ticketing-recovery.md)

## 2026-12-11T01:35:09Z — T4 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T4 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Test purchase and validation separately. For each, send a valid request, replay it with the same Idempotency-Key and payload, then reuse the key with a different valid payload. Verify the replay returns the original result, the changed payload returns HTTP 409, and exactly one business effect persists. Record before-and-after evidence and stop after T4.
~~~~

**Outcome:** Purchase and validation independently returned 201, 200 with the original result, then 409 with `idempotency_conflict`. Fresh reads after every request confirmed one purchased ticket, one accepted validation, one journey consumed, and one occupancy increment on the original trip. T4 is complete. T5 did not start.

**Evidence:** [LOG-089 report](../../../../test-evidence/issue-91/T4-ticketing-idempotency.md)

## 2026-12-11T01:42:04Z — T5 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T5 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Test both redelivery of the same event and delivery of a distinct event with the same deduplication_key. Prove the consumer processed the deliveries and only one notification exists per intended passenger and occurrence/type. Use a distinct occurrence as a control to show legitimate notifications still arrive. Stop after T5.
~~~~

**Outcome:** Consumer logs confirmed exact event deduplication and separate processing of the equivalent event with zero additional notifications. Each of the two subscribed passengers had one SENT notification for the first delay. A distinct occurrence added one SENT notification per passenger. The unsubscribed control received none; the queue drained and the DLQ stayed empty. T5 complete. T6 did not start.

**Evidence:** [LOG-090 report](../../../../test-evidence/issue-91/T5-notification-deduplication.md)

## 2026-12-11T01:54:03Z — T6 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T6 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Repeat the documented procedure from its baseline and map each issue #91 acceptance criterion to an observed result and evidence. Distinguish Notification being offline from RabbitMQ being offline, and record what remains unverified. Run the applicable checks and prepare the evidence for issue #34. Set implementation:done only if every criterion is verified. Do not commit or close either issue.
~~~~

**Outcome:** Repeated the baseline and all live scenarios on fresh Compose volumes at `4ba71ef`. Verified R1–R6 and recorded outcomes, commands, limitations and cleanup in the issue #34 handoff. Go formatting, vet, race and tagged broker integration checks passed. WebApp lint, 184 tests and build passed. Marked T6 complete and set `.status` to `implementation:done`. The broker stayed up during the live outage tests. Nothing was committed and neither issue was closed.

**Evidence:** [LOG-091 report](../../../../test-evidence/issue-91/T6-handoff.md)

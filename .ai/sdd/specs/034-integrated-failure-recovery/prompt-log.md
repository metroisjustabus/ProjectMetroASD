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

**Evidence:** [LOG-096 report](../../../../test-evidence/issue-91/T1-baseline.md)

## 2026-12-10T21:33:26Z — T1 verified after merge

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)I’ve pulled the latest develop locally. Switch to test/failure-validation-recovery-idempotency and merge develop into it. Check git status first and preserve all staged, unstaged and untracked work, including the SDD files and T1 evidence. Use the actual test branch for verification.

Resolve any AI log conflicts by preserving both histories. LOG-075 already exists on develop, so renumber our colliding entries and update their references. Verify that develop is an ancestor of the test branch before resuming T1.

Then rebuild the isolated stack and finish T1 on the updated branch. Verify the healthy passenger Notifications page through the WebApp and record the actual results. Check off T1 only if all baseline checks pass. Stop before T2.

A merge commit is allowed if needed. Leave the T1 changes uncommitted and do not push.
~~~~

**Outcome:** Started from a clean test branch, preserved both AI histories and renumbered the existing T1 records to LOG-084 and LOG-085. Merge commit `a064267` contains local develop `72531f6`. The rebuilt isolated stack passed all T1 baseline checks, including the live passenger Notifications page in Chromium. Marked T1 complete and stopped before T2. Stopped the local stack with volumes retained. Left the T1 verification changes uncommitted and did not push.

**Evidence:** [LOG-097 report](../../../../test-evidence/issue-91/T1-baseline.md)

## 2026-12-10T21:43:36Z — T2 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T2 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Stop Notification while RabbitMQ stays healthy. Verify network and timetable consultation, capture the unavailable state in the WebApp, and publish a matching event. After restarting Notification, prove the intended passenger received the queued notification. Record actual results and stop after T2.
~~~~

**Outcome:** Stopped only Notification. RabbitMQ stayed healthy and Chromium displayed the Notifications unavailable state with HTTP 503. Fresh network and Coimbra-B timetable requests returned HTTP 200. Published one persistent matching TripDelayed event. The queue moved from zero to one ready event with no consumers. After restart the same signed-in passenger saw the matching SENT notification. The queue drained and the DLQ remained empty. T2 is complete and the isolated stack is restored. T3 did not start.

**Evidence:** [LOG-089 report](../../../../test-evidence/issue-91/T2-notification-recovery.md)

## 2026-12-11T01:29:20Z — T3 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T3 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Confirm Notification is healthy, then stop only Ticketing. Verify fresh network and timetable requests still work and capture what the WebApp shows for the affected feature. Restore Ticketing and demonstrate a successful retry through that feature. Stop after T3.
~~~~

**Outcome:** Confirmed Notification healthy with broker connected and passenger Notifications HTTP 200. Stopped only Ticketing. The WebApp catalogue returned 503 and displayed “Tickets are temporarily unavailable” with “Try again.” Fresh network and Coimbra-B timetable requests returned 200. After restart and Core proxy readiness, clicking “Try again” returned a fresh catalogue 200 and restored four ticket cards. T3 complete. Stack restored; T4 did not start.

**Evidence:** [LOG-090 report](../../../../test-evidence/issue-91/T3-ticketing-recovery.md)

## 2026-12-11T01:35:09Z — T4 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T4 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Test purchase and validation separately. For each, send a valid request, replay it with the same Idempotency-Key and payload, then reuse the key with a different valid payload. Verify the replay returns the original result, the changed payload returns HTTP 409, and exactly one business effect persists. Record before-and-after evidence and stop after T4.
~~~~

**Outcome:** Purchase and validation independently returned 201, 200 with the original result, then 409 with `idempotency_conflict`. Fresh reads after every request confirmed one purchased ticket, one accepted validation, one journey consumed, and one occupancy increment on the original trip. T4 is complete. T5 did not start.

**Evidence:** [LOG-091 report](../../../../test-evidence/issue-91/T4-ticketing-idempotency.md)

## 2026-12-11T01:42:04Z — T5 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T5 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Test both redelivery of the same event and delivery of a distinct event with the same deduplication_key. Prove the consumer processed the deliveries and only one notification exists per intended passenger and occurrence/type. Use a distinct occurrence as a control to show legitimate notifications still arrive. Stop after T5.
~~~~

**Outcome:** Consumer logs confirmed exact event deduplication and separate processing of the equivalent event with zero additional notifications. Each of the two subscribed passengers had one SENT notification for the first delay. A distinct occurrence added one SENT notification per passenger. The unsubscribed control received none; the queue drained and the DLQ stayed empty. T5 complete. T6 did not start.

**Evidence:** [LOG-092 report](../../../../test-evidence/issue-91/T5-notification-deduplication.md)

## 2026-12-11T01:54:03Z — T6 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T6 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Repeat the documented procedure from its baseline and map each issue #91 acceptance criterion to an observed result and evidence. Distinguish Notification being offline from RabbitMQ being offline, and record what remains unverified. Run the applicable checks and prepare the evidence for issue #34. Set implementation:done only if every criterion is verified. Do not commit or close either issue.
~~~~

**Outcome:** Repeated the baseline and all live scenarios on fresh Compose volumes at `4ba71ef`. Verified R1–R6 and recorded outcomes, commands, limitations and cleanup in the issue #34 handoff. Go formatting, vet, race and tagged broker integration checks passed. WebApp lint, 184 tests and build passed. Marked T6 complete and set `.status` to `implementation:done`. The broker stayed up during the live outage tests. Nothing was committed and neither issue was closed.

**Evidence:** [LOG-093 report](../../../../test-evidence/issue-91/T6-handoff.md)

## 2026-12-11T14:16:31Z — PR #119 review fixes (LOG-098)

### Exact prompt

```text
Address all feedback on PR #119 for issue #91. Work on test/failure-validation-recovery-idempotency. Read the latest review, AGENTS.md and the current branch diff before editing. Complete the following as one review-fix task.

1. Integrate current develop and resolve the numbering collisions.
   - Fetch origin/develop and the current heads of PRs #117, #118 and #120. Preserve existing local work. Merge origin/develop into the PR branch; a merge commit is allowed if needed.
   - Check the reviewer’s proposed spec 034 and LOG-086 through LOG-094 against develop and those PRs. Some numbers overlap our old range, so build an explicit old-to-new mapping before renaming anything.
   - If the proposed identifiers are available, use them. If any are taken, use the next verified free identifiers and explain the difference. Rename only issue #91’s records.
   - Resolve docs/AI_LOGS.md by preserving both sides’ summary rows and detailed entries. Update the spec directory, conversation-log filenames, anchors, evidence references and scripts. Preserve exact historical prompts and raw observations. Check for duplicate IDs and broken links.

2. Fix test-evidence/issue-91/helpers/reproduce.sh and reproduce.md.
   - Add port 8080 to the preflight checks alongside the other ports published by the current local Compose file.
   - Keep the Core health check and add a bounded readiness check for https://localhost:8443/. Verify that it serves the WebApp HTML. Report a clear error if the UI never becomes ready.
   - Document Linux as a prerequisite because the launcher uses ss. Keep the commands in reproduce.md consistent with the script.

3. Execute the actual launcher end to end.
   - Use a clean local Linux environment with the integrated develop code, an isolated Compose project and fresh test volumes. Run the exact command documented for another teammate. Leave shared dev/prod services alone.
   - Record the develop SHA, the exact code and script revision or working-tree diff tested, command, prerequisites, exit status, scenario results and cleanup. Save sanitized evidence under test-evidence/issue-91/ and link it from the index and reproduction guide.
   - Keep this run distinct from the original T1–T6 results and the reviewer’s independent run. A syntax check alone does not satisfy this request. If the launcher fails, fix the cause within scope and rerun. If execution is genuinely blocked, record the error and leave R6 verification pending.

4. Handle the two items that need human input.
   - Check whether the team already recorded agreement under AGENTS.md §3.6 to use the root test-evidence/ folder for #91 and #93. Link the decision if it exists. Otherwise draft a short decision for the team to confirm. Preserve the evidence in place pending that decision.
   - Inventory every issue #91 AI log missing autonomy or human minutes. Fill in values supported by existing records. For the rest, give me one table listing each LOG ID and the values I need to supply. Do not invent metrics or team approval.

5. Finish with git diff --check, shell syntax validation, link and ID checks, and the launcher result. Update the prompt and AI logs according to the repo rules. Report each review item as fixed, blocked or awaiting human input, with its evidence. Give me a suggested commit message and a short Portuguese reply I can paste into the PR.

Leave the review fixes uncommitted. Do not push, post comments or resolve GitHub review threads.
```

### Outcome

Integrated develop at `d4e7d1e` in merge `f495ed5` and preserved both AI log histories. Moved issue #91 to spec 034 and changed only its log identifiers using the recorded map. Updated the Linux launcher with port 8080 and bounded HTTPS WebApp readiness. The clean-runtime Compose run exited 0 after all scenarios, and the isolated runtime was removed. R6 verified. The team folder decision and per-log metrics remain pending. Review fixes are uncommitted.

[Launcher verification](../../../../test-evidence/issue-91/launcher-review-run.md) · [Review decisions](../../../../test-evidence/issue-91/review-119.md)

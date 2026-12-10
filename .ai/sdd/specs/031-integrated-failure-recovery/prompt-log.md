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

**Evidence:** `convo_log_files/2026-12-10/LOG-085-issue-91-t1-baseline.md`

# LOG-088 — Issue #91, T3 Ticketing outage and recovery

## 2026-12-11T01:29:20Z — T3 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T3 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Confirm Notification is healthy, then stop only Ticketing. Verify fresh network and timetable requests still work and capture what the WebApp shows for the affected feature. Restore Ticketing and demonstrate a successful retry through that feature. Stop after T3.
~~~~

**Outcome:** Confirmed Notification healthy with broker connected and passenger Notifications HTTP 200. Stopped only Ticketing. The WebApp catalogue returned 503 and displayed “Tickets are temporarily unavailable” with “Try again.” Fresh network and Coimbra-B timetable requests returned 200. After restart and Core proxy readiness, clicking “Try again” returned a fresh catalogue 200 and restored four ticket cards. T3 complete. Stack restored; T4 did not start.

**Evidence:** [T3-ticketing-recovery.md](../../test-evidence/issue-91/T3-ticketing-recovery.md)

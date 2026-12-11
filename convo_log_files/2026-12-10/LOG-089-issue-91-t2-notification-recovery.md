# LOG-087 — Issue #91, T2 Notification outage and recovery

## 2026-12-10T21:43:36Z — T2 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T2 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Stop Notification while RabbitMQ stays healthy. Verify network and timetable consultation, capture the unavailable state in the WebApp, and publish a matching event. After restarting Notification, prove the intended passenger received the queued notification. Record actual results and stop after T2.
~~~~

**Outcome:** Stopped only Notification. RabbitMQ stayed healthy and Chromium displayed the Notifications unavailable state with HTTP 503. Fresh network and Coimbra-B timetable requests returned HTTP 200. Published one persistent matching TripDelayed event. The queue moved from zero to one ready event with no consumers. After restart the same signed-in passenger saw the matching SENT notification. The queue drained and the DLQ remained empty. T2 is complete and the isolated stack is restored. T3 did not start.

**Evidence:** [T2-notification-recovery.md](../../test-evidence/issue-91/T2-notification-recovery.md)

# Issue #91 implementation checklist

## Agent instructions

Execute one task per human prompt, in order. Follow AGENTS.md §§7–9,
docs/GITHUB_GUIDELINES.md and the actual .status. Only a human approves SDD
phases. Begin T1 from tasks:approved and enter implementation:in-progress.

For every task:

- Run the applicable checks and record the actual commands and outcomes.
- Check the task only after verification passes. Leave blocked work unchecked
  and record the failure, evidence and remaining work.
- Append the exact human prompt, UTC timestamp, task and brief outcome to
  prompt-log.md in this directory. Preserve earlier entries.
- Record AI-assisted work in docs/AI_LOGS.md using the next available LOG
  number in its summary and detail sections. Follow the repository's
  conversation-log convention. Reference only evidence that exists.
- Stop after the requested task. Do not commit or push.

## Tasks

- [x] **T1 — Establish the baseline.** Inventory existing coverage and fixtures. Verify the healthy local stack, network and timetable reads, affected features, broker queue and required roles. Record setup commands and the evidence location.
  - Baseline evidence: [LOG-096 report](../../../../test-evidence/issue-91/T1-baseline.md). Services, network/timetable reads, roles and queue passed. Notification has no passenger WebApp entry point on this revision, so the full baseline remains unverified.
  - Verified after merging develop at `a064267`: live passenger Notifications returned HTTP 200 and rendered its healthy empty state. All baseline checks passed. Commands and results: [LOG-097 report](../../../../test-evidence/issue-91/T1-baseline.md).
- [x] **T2 — Verify Notification outage and recovery (R1, R2).** Execute the outage, capture the unavailable UI and unaffected reads, queue an event, restore Notification and verify delivery to the intended passenger.
  - Verified on `a064267`: Notification 503 and visible fallback, fresh network/timetable reads 200, one queued event during outage, and one matching SENT notice for the intended passenger after restart. [Commands and evidence](../../../../test-evidence/issue-91/T2-notification-recovery.md).
- [x] **T3 — Verify Ticketing outage and recovery (R3).** Execute the separate outage, capture unaffected reads and the unavailable UI, then restore Ticketing and verify a fresh successful request.
  - Verified on `3a37768`: Ticketing catalogue 503 during outage, fresh network/timetable reads 200, Notification remained available, and the WebApp retry returned a fresh catalogue 200 after restart. [Commands and evidence](../../../../test-evidence/issue-91/T3-ticketing-recovery.md).
- [x] **T4 — Verify purchase and validation retries (R4).** Execute both three-request sequences. Record responses and persistent effects, including after each HTTP 409.
  - Verified on `ff215a7`: independent purchase and validation sequences returned 201/200/409, with unchanged state after each replay and conflict. [Commands and evidence](../../../../test-evidence/issue-91/T4-ticketing-idempotency.md).
- [x] **T5 — Verify notification deduplication (R5).** Execute both replay variants and the distinct-occurrence control. Verify processing and per-passenger results.
  - Verified on `ab1ad53`: exact and equivalent deliveries added no rows; a new occurrence added one SENT row per intended passenger, and the unsubscribed control remained empty. [Commands and evidence](../../../../test-evidence/issue-91/T5-notification-deduplication.md).
- [x] **T6 — Reproduce and hand off (R6).** Repeat the procedure from the documented baseline. Record the revision, commands, evidence per criterion, cleanup and known limitations for #34. Run applicable tests and linters. Set implementation:done only when all acceptance evidence is present. Leave final review to the human reviewer.
  - Verified R1–R6 on `4ba71ef` using fresh Compose volumes. Go and WebApp checks passed. [Issue #34 handoff](../../../../test-evidence/issue-91/T6-handoff.md).
  - [PR #119 launcher verification on integrated develop](../../../../test-evidence/issue-91/launcher-review-run.md). R6 verified in an isolated Linux Compose run with exit 0.

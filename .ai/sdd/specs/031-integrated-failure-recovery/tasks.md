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

- [ ] **T1 — Establish the baseline.** Inventory existing coverage and fixtures. Verify the healthy local stack, network and timetable reads, affected features, broker queue and required roles. Record setup commands and the evidence location.
  - Baseline evidence: `convo_log_files/2026-12-10/LOG-075-issue-91-t1-baseline.md`. Services, network/timetable reads, roles and queue passed. Notification has no passenger WebApp entry point on this revision, so the full baseline remains unverified.
- [ ] **T2 — Verify Notification outage and recovery (R1, R2).** Execute the outage, capture the unavailable UI and unaffected reads, queue an event, restore Notification and verify delivery to the intended passenger.
- [ ] **T3 — Verify Ticketing outage and recovery (R3).** Execute the separate outage, capture unaffected reads and the unavailable UI, then restore Ticketing and verify a fresh successful request.
- [ ] **T4 — Verify purchase and validation retries (R4).** Execute both three-request sequences. Record responses and persistent effects, including after each HTTP 409.
- [ ] **T5 — Verify notification deduplication (R5).** Execute both replay variants and the distinct-occurrence control. Verify processing and per-passenger results.
- [ ] **T6 — Reproduce and hand off (R6).** Repeat the procedure from the documented baseline. Record the revision, commands, evidence per criterion, cleanup and known limitations for #34. Run applicable tests and linters. Set implementation:done only when all acceptance evidence is present. Leave final review to the human reviewer.

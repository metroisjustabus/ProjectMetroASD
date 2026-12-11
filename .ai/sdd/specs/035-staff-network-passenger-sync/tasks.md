# Implementation checklist

## Agent rules

Follow AGENTS.md §§7–9 and the actual .status. Only a human approves SDD
phases. Execute one task per prompt. At T1, move tasks:approved to
implementation:in-progress.

For each task, run the relevant checks, record the results and link evidence.
Append the exact human prompt, UTC timestamp, task and brief outcome to
prompt-log.md in this directory. Preserve previous entries. Update
docs/AI_LOGS.md using a verified free LOG identifier and follow the project's
conversation-log convention. Check off a task only after verification. Stop
before the next task. Do not commit or push.

## Tasks

- [x] **T1 — Reproduce and locate each discrepancy.** Capture the Staff save, effective date, public API response and passenger rendering for stop removal, a new stop, the Aeminium timing change and a cancellation notice. Compare a published trip with a newly generated eligible trip. Record which symptoms belong to Core, rendering or expected versioning behaviour.
  - [Verified local reproduction, API traces and Chromium evidence](evidence/T1-reproduction.md).
- [x] **T2 — Verify and correct Core propagation (R1–R4).** Test effective-date boundaries, additions, removals, repeated occurrences, both directions, the +3-minute example and preservation of published trips. Fix confirmed discrepancies. Where Core already behaves correctly, record the regression evidence.
  - [Verified Core regression and Go test results](evidence/T2-core-propagation.md).
- [x] **T3 — Fix passenger maps and Staff feedback (R1/R2/R4).** Verify fresh reads, marker placement, stop labels, route connections, shared-line membership and the effective date shown after saving. Test the network map and line detail/map independently. Capture browser evidence.
  - [Verified passenger maps, accessible lists and Staff confirmation](evidence/T3-passenger-maps.md).
- [x] **T4 — Identify the line in cancellation messages (R5).** Add a passenger-facing line label using authoritative data. Cover two lines cancelled at the same time, a reason when supplied, older event payloads and deduplication. Verify the message actually received by the passenger.
  - [Verified cancellation events, replay and received passenger notices](evidence/T4-cancellation-line.md).
- [x] **T5 — Verify the integrated behaviour (R6).** Run the applicable Go tests and the WebApp lint, tests and build. Exercise the real Staff-to-passenger flow locally and map each requirement to observed evidence. Record limitations. Set implementation:done when all requirements are verified and leave final review to the human.
  - [Integrated walkthrough and acceptance results](evidence/T5-integrated-verification.md). R4 failed at first (no service date in the passenger timeline); fixed and verified in the [R4 follow-up](evidence/T5-integrated-verification.md#r4-follow-up-2026-12-11).

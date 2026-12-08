# Prompt Log — Task 18 (`016-m3-staff-inspection-occupancy`)

Chronological record of human prompts for Task 18, per the **Prompt logging** rule in `tasks.md`.

## Entry 1 — 2026-12-07T18:20:32Z (backfilled)

- **Task / Phase:** T1 (read-only review) · `plan:draft`
- **Prompt:**

~~~~text
@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/idea.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/requirements.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/design.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/plan.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/.status]Work on Task 18 (M3 WebApp, FR14 and FR15). Review T1 only from:

.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md

Read AGENTS.md first, then read .status, idea.md, plan.md, requirements.md, design.md and tasks.md in that spec directory.

If .status is plan:draft or any other state before tasks:approved, treat this as a read-only review to prepare T1. Keep the current status and leave T1 unchecked. If implementation is already authorised under AGENTS.md, execute T1 only and mark it complete only when its criteria are met.

1. Check the current branch for the Staff navigation entry point, session helper and Ticketing API client. Cite the relevant files.
2. Compare design.md with the OpenAPI contract and backend handlers. Verify that validation history supports exactly one filter, ticket_id or trip_instance_id, and that Ticketing enforces STAFF access. Verify the occupancy fields and how the service distinguishes a zero reading from missing data.
3. Identify existing fixtures or representative responses for both inspection filters, a valid occupancy reading and missing occupancy data.
4. Report whether the proposed meaning of “active validation” (an ACCEPTED validation for the selected dated trip) and the proposed five-second occupancy refresh are already agreed or still need my decision. Treat draft proposals as pending decisions.

Report your findings, any contract mismatches and the decisions you need from me. Stop after T1. Do not start T2, change production code, commit, push or open a PR.
~~~~

- **Outcome:** The review was read-only, the spec was at `plan:draft` and T1 remained unchecked. Reported findings on `feature/M3-back-office-inspection-occupation` (`dd80236`), contract checks, missing WebApp Staff navigation/session/client pieces, representative backend test responses, and pending decisions.

## Entry 2 — 2026-12-07T18:27:04Z (backfilled)

- **Task / Phase:** T1 (design decisions) · `plan:draft`
- **Prompt:**

~~~~text
@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/idea.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/requirements.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/design.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/plan.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/.status]Decision	My recommendation
What counts as an active validation?	Use “Accepted validations for this trip” for ACCEPTED records on the selected dated trip. Keep every outcome in history. This wording avoids implying that the passenger is still on board.
How often should occupancy refresh?	Approve five seconds while the selected trip’s occupancy panel is open. The existing five-second HTTP timeout serves a different purpose.
How should Staff enter?	Specify a Staff-only navigation link and a directly accessible URL. Let the agent reuse the routing approach available on the target branch when T2 starts.
~~~~

- **Outcome:** Recorded the three decisions (accepted validations wording, 5-second occupancy refresh, Staff-only link and direct URL). Kept `.status` at `plan:draft` and T1 unchecked, and requested confirmation for updating the draft specs, advancing SDD approvals, UI language (`S18-08`), and extra contract fields.

## Entry 3 — 2026-12-07T18:28:54Z

- **Task / Phase:** Task 18 documentation (prompt logging setup) · `plan:draft`
- **Prompt:**

~~~~text
@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/idea.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/requirements.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/design.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/plan.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/.status]Make a documentation-only update for Task 18 in the existing spec folder:
.ai/sdd/specs/016-m3-staff-inspection-occupancy/

1. Add a “Prompt logging” section near the top of tasks.md with this rule:

   For every human prompt about Task 18, including reviews, decisions, corrections and implementation requests, append one entry to prompt-log.md in this directory before finishing the turn. Record the UTC timestamp, task or phase, exact human prompt and a brief outcome. Preserve the prompt’s wording and line breaks. Append new entries in chronological order and preserve existing entries. If a prompt explicitly prohibits all file edits, defer its entry until the next authorised write. Continue using docs/AI_LOGS.md for the project’s AI activity summaries.

2. Create prompt-log.md if it is missing. Backfill the previous T1 review prompt from this conversation and log this instruction as a separate entry. For the T1 outcome, record that the review was read-only, the spec was at plan:draft and T1 remained unchecked. If an original timestamp is unavailable, label the entry “backfilled” and use the time of recording. If the exact prompt text is unavailable, identify the missing entry instead of reconstructing it.

3. Report the path of the log and the entries added. Keep this change limited to documentation. Leave the SDD state and task checkboxes as they are, then stop before T2. Do not commit.
~~~~

- **Outcome:** Added the “Prompt logging” rule to `tasks.md`, created `prompt-log.md` with the backfilled T1 review entry, the backfilled T1 decisions entry, and this instruction entry. Left `.status` at `plan:draft` and all task checkboxes unchecked.


## Entry 4 — 2026-12-07T18:32:40Z

- **Task / Phase:** T1 · `plan:draft` (stopped before implementation)
- **Prompt:**

~~~~text
@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/idea.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/requirements.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/design.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/plan.md]@[/home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/.status]Execute only T1 from .ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md for Task 18 — Staff Ticket Inspection and Occupancy (FR14, FR15).

Read AGENTS.md and the spec’s .status, requirements.md, design.md, plan.md and tasks.md. If .status is tasks:approved, transition to implementation:in-progress. If it is already implementation:in-progress, proceed. For any other state, report the current phase and stop before implementation.

Complete the selected task according to its acceptance criteria. For a review or documentation task, verify the findings against the repository. For code changes, run the relevant tests and linters. For T6, also run the full WebApp checks listed in tasks.md. Mark only T1 complete, and only after its criteria pass. Report any failed checks or unresolved decisions.

Update docs/AI_LOGS.md with the work performed. At the end of the turn, append one entry to .ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md, including for a blocked or review-only turn. Create the log if needed. Record the UTC timestamp, task ID, exact text of this prompt and a brief outcome with verification results. Preserve all previous entries.

Follow AGENTS.md for subsequent status changes. Stop after T1. Do not commit, push, open a PR or begin the next task.
~~~~

- **Outcome:** Verification of `.status` confirmed the spec is at `plan:draft` (neither `tasks:approved` nor `implementation:in-progress`). Stopped before implementation without changing `.status`, marking T1 complete, editing `docs/AI_LOGS.md`, or touching production code. Unresolved items remain the human SDD phase approvals (`plan:approved` → `requirements:approved` → `design:approved` → `tasks:approved`) plus confirmation on UI language (`S18-08` English vs existing Portuguese UI) and extra contract fields (`reason`, `trip_full`, `status`, `manual_adjustment`).

## Entry 5 — 2026-12-07T21:51:48Z

- **Task / Phase:** T1 · SDD approvals and `implementation:in-progress`
- **Prompt:**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/.status)I approve the Task 18 plan, requirements, design and task list in .ai/sdd/specs/016-m3-staff-inspection-occupancy/. Record my approvals according to AGENTS.md, set .status to implementation:in-progress and complete T1 only.

Use these decisions: show “Accepted validations for this trip” for ACCEPTED records on the selected dated trip, keep all outcomes in history, refresh occupancy every five seconds while the panel is open, and provide Staff-only navigation with direct URL access. Use English UI text.

Record these decisions in the spec. Use the existing T1 review as evidence and verify any remaining gaps. Once T1’s acceptance criteria are met, mark T1 complete in tasks.md, update docs/AI_LOGS.md, and append this exact prompt and its outcome to the end of the feature’s prompt-log.md. Report the result and stop before T2. Do not commit.
~~~~

- **Outcome:** Recorded the requester's plan, requirements, design and task approvals and all four UI decisions. Advanced `.status` to `implementation:in-progress`. Verified the Staff integration points, both history filters and representative occupancy responses against `dd80236`. Ticketing API and store tests passed. Marked T1 complete and added LOG-028. Stopped before T2 with documentation changes only and no commit.

## Entry 6 — 2026-12-07T21:57:03Z

- **Task / Phase:** T2 · `implementation:in-progress`
- **Prompt:**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/.status)Complete only T2 in .ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md. Follow the approved spec and AGENTS.md. Run the checks required for T2, mark it complete when they pass, update docs/AI_LOGS.md, and append this exact prompt and its outcome to the feature’s prompt-log.md. Report what changed and which checks passed. Stop after T2. Do not commit but write the commit message with the changes made in the chat.
~~~~

- **Outcome:** Added the Staff-only navigation link and direct URL, session gating, and protected-content cleanup for access loss. Verified the WebApp access matrix and 401/403 boundary behavior and the Ticketing history endpoint authorization. All 32 WebApp tests passed with Node 26 Web Storage disabled. Lint, build and Ticketing API tests passed. Marked T2 complete and added LOG-029. Stopped before T3. No commit was created.

## Entry 7 — 2026-12-07T22:08:54Z

- **Task / Phase:** T3 · `implementation:in-progress`
- **Prompt:**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/.status)Complete only T3 in .ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md. Follow the approved spec and AGENTS.md. Run the checks required for T3, mark it complete when they pass, update docs/AI_LOGS.md, and append this exact prompt and its outcome to the feature’s prompt-log.md. Report what changed and which checks passed. Stop after T3. Do not commit but write commit message in chat.
~~~~

- **Outcome:** Implemented authenticated inspection by ticket or dated trip, all-outcome history, the accepted trip view, and clearing and cancellation. Six route-level tests passed against mocked Ticketing responses. All 38 WebApp tests passed with the Node 26 storage compatibility option, and lint and build passed. Marked T3 complete and added LOG-030. Stopped before T4 without a commit.

## Entry 8 — 2026-12-08T16:56:46Z

- **Task / Phase:** Merge from `origin/develop` · `implementation:in-progress`
- **Prompt:**

~~~~text
[@App.jsx](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/web/src/App.jsx)fix all merge conflicts that resulted in merging origin/develop into current feature branch
~~~~

- **Outcome:** Preserved the shared shell, passenger trip tracking, protected Staff inspection and both branches' AI records. Staff entries formerly LOG-028–030 are now LOG-043–045. Passed 55 WebApp tests, lint, build and the three Go race suites. LOG-047 records the merge resolution.

## Entry 9 — 2026-12-08T17:28:03Z

- **Task / Phase:** T4 · `implementation:in-progress`
- **Prompt:**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/.status)Complete only T4 in .ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md. Follow the approved spec and AGENTS.md. Run the checks required for T4, mark it complete when they pass, update docs/AI_LOGS.md, and append this exact prompt and its outcome to the feature’s prompt-log.md. Report what changed and which checks passed. Stop after T4. Do not commit but paste commit message in chat.
~~~~

- **Outcome:** Added the Staff occupancy panel with trip selection, a shared Ticketing read, a five-second refresh, Lisbon observation times and cleanup on selection or access changes. Seven new route-level tests passed against mocked responses. All 62 WebApp tests passed with the Node 26 storage compatibility option, and lint and build passed. Marked T4 complete and added LOG-048. Stopped before T5 without a commit.

## Entry 10 — 2026-12-08T17:37:12Z

- **Task / Phase:** T5 · `implementation:in-progress`
- **Prompt:**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/.status)Complete only T5 in .ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md. Follow the approved spec and AGENTS.md. Run the checks required for T5, mark it complete when they pass, update docs/AI_LOGS.md, and append this exact prompt and its outcome to the feature’s prompt-log.md. Report what changed and which checks passed. Stop after T5. Do not commit but write commit message.
~~~~

- **Outcome:** Verified stale responses, panel failure isolation, timeout and 503 recovery, and 401/403 cleanup with five added route tests. Chromium verified keyboard search and clear, English labels, Lisbon timestamps and no horizontal overflow at 1280, 375 and 320 px. These checks used mocked Ticketing responses. All 67 WebApp tests, lint and build passed. Marked T5 complete and added LOG-049. Stopped before T6 without a commit.

## Entry 11 — 2026-12-08T17:42:57Z

- **Task / Phase:** T6 · `implementation:done`
- **Prompt:**

~~~~text
[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md)Complete only T6 in .ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md. Follow the approved spec and AGENTS.md. Run the checks required for T6, mark it complete when they pass, update docs/AI_LOGS.md, and append this exact prompt and its outcome to the feature’s prompt-log.md. Report what changed and which checks passed. Stop after T6. Do not commit but write commit message in chat.
~~~~

- **Outcome:** Passed all 67 WebApp tests, lint and build. Verified Staff navigation and direct access, live accepted history and occupancy, passenger history refusal, and passenger tracking fallback after stopping Ticketing. Confirmed issue #25, recorded the live and mocked evidence, marked T6 complete, advanced `.status` to `implementation:done` and added LOG-050. Stopped after T6 without committing.

## Entry 12 — 2026-12-08T19:51:01Z

- **Task / Phase:** Merge from `origin/develop` · `implementation:done`
- **Prompt:**

~~~~text
[@AI_LOGS.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/docs/AI_LOGS.md)fix the conflicts that occurred by mergingdevelop into feature branch
~~~~

- **Outcome:** Resolved both conflict hunks in the AI log. Kept the develop metrics record at LOG-043, fixed its summary link, and moved Staff T1 to LOG-051. Verified that all summary IDs and headings match. Added LOG-052 for the merge resolution.

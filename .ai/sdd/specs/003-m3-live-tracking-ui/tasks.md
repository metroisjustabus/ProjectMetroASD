Tasks Checklist: FR5 & FR16

Agent Rule: Execute one task at a time. After completing each task, run the relevant tests/linters, check off the box below, update .status, and append the prompt you were given to .ai/prompt-log.md.

[x] T1 — Initialize Prompt Log & Agent Rule

Create .ai/003-m3-live-tracking-ui/prompt-log.md with a header and template.

Verify: .ai/003-m3-live-tracking-ui/prompt-log.md exists and contains the T1 prompt entry.

Always log the prompts inside .ai/003-m3-live-tracking-ui/prompt-log.md

[x] T2 — Implement Configurable Capacity Status Calculator (FR16)

Add capacity status calculation (LOW, MEDIUM, FULL) using configurable thresholds (50, 90) in the Ticketing & Occupancy Service.

Write unit tests for boundary percentages (49%, 50%, 89%, 90%, 100%, and zero-capacity guard).

Verify: Unit tests pass.

[x] T3 — Expose GET /api/occupancy/{tripInstanceId} Endpoint (FR16)

Serve the spec 005 occupancy schema. A trip with no observation returns HTTP 200 with a default-capacity LOW response and null `updated_at` (PR #63 review).

Verify: Endpoint unit/handler tests pass.

[x] T4 — Implement Trip Disruption Projection Logic (FR5)

In Core Backend, implement projection of active disruptions onto a dated trip instance's stops (delay offset, cancellation marking, diversion NOT_SERVED / divertedToLine).

Write unit tests for all 4 trip states (ON_TIME, DELAYED, CANCELLED, DIVERTED).

Verify: Unit tests pass.

[x] T5 — Expose GET /api/trips/{tripInstanceId} Endpoint (FR5)

Wire the public REST endpoint returning the trip instance and projected stop timeline in UTC.

Verify: Endpoint tests pass and response matches design.md.

[x] T6 — Build Frontend Trip Tracking & Capacity UI (FR5 + FR16)

Create TripTrackingPage and CapacityBadge components in the Web App.

Format UTC timestamps to Europe/Lisbon.

Poll trip and occupancy endpoints every 5 seconds (AM-08).

Isolate occupancy fetch errors so trip tracking still renders with Capacity: Unavailable (NFR1, NFR2).

Verify: Linter and frontend tests pass; graceful degradation verified when occupancy endpoint fails.

[x] T7 — Final Verification & Status Update

Run full test suite and linters (NFR8).

Confirm .ai/prompt-log.md contains all prompts from T1–T7.

Update .status (status: completed, completed_tasks: 7).

[x] T8 - Refining frontend design to meet design structure

Set .ai/sdd/specs/003-m3-live-tracking-ui/.status to implementation:in-progress, append Task T8 ("Apply Approved Visual Design System per AGENTS.md §9.6") to .ai/sdd/specs/003-m3-live-tracking-ui/tasks.md, and execute T8:
- Read design/index.html, design/README.md, and AGENTS.md §9.6 carefully.
- Update the Live Trip Tracking UI (TripTrackingPage, CapacityBadge, and related stylesheets/font imports in web/) to match the approved design system (#FAC85A yellow, #191428 navy, Parkinsans typography, spacing, and component patterns).
- Preserve existing App.jsx shell routes/tabs and all existing Vitest assertions (or record any approved shell preservation note in design.md per §9.6).
- Run `npm run lint && npm test && npm run build` in web/, check off T8 in tasks.md, set .status back to implementation:done, append the T8 entry to .ai/003-m3-live-tracking-ui/prompt-log.md, and log LOG-035 in docs/AI_LOGS.md. Do not commit.

[x] PR #63 review — FR5 startup and FR16 contract corrections

- Core startup serves the approved dated L3 example through the same router used by `main`. The startup regression checks its UUID, line, terminal stops, and the unknown-trip 404.
- Both Ticketing GET endpoints return the same seven-field snake_case schema with the spec 005 status. HTTP contract tests cover exact fields, batch order, missing observations and configured thresholds.
- Confirmed the real trip and both occupancy responses over HTTP. Chromium rendered all nine stops and kept the timeline visible after Ticketing stopped, when the capacity badge changed to Unavailable.
- Core and Ticketing race tests and vet, all 40 WebApp tests, lint, build and OpenAPI YAML checks passed. Full SQLite trip/timeline integration remains follow-up work with PR #56.

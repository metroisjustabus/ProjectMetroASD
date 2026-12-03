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

Wire the handler/route returning currentOccupancy, maxCapacity, occupancyPercentage, and capacityStatus.

Return 404 if the trip instance does not exist.

Verify: Endpoint unit/handler tests pass.

[ ] T4 — Implement Trip Disruption Projection Logic (FR5)

In Core Backend, implement projection of active disruptions onto a dated trip instance's stops (delay offset, cancellation marking, diversion NOT_SERVED / divertedToLine).

Write unit tests for all 4 trip states (ON_TIME, DELAYED, CANCELLED, DIVERTED).

Verify: Unit tests pass.

[ ] T5 — Expose GET /api/trips/{tripInstanceId} Endpoint (FR5)

Wire the public REST endpoint returning the trip instance and projected stop timeline in UTC.

Verify: Endpoint tests pass and response matches design.md.

[ ] T6 — Build Frontend Trip Tracking & Capacity UI (FR5 + FR16)

Create TripTrackingPage and CapacityBadge components in the Web App.

Format UTC timestamps to Europe/Lisbon.

Poll trip and occupancy endpoints every 5 seconds (AM-08).

Isolate occupancy fetch errors so trip tracking still renders with Capacity: Unavailable (NFR1, NFR2).

Verify: Linter and frontend tests pass; graceful degradation verified when occupancy endpoint fails.

[ ] T7 — Final Verification & Status Update

Run full test suite and linters (NFR8).

Confirm .ai/prompt-log.md contains all prompts from T1–T7.

Update .status (status: completed, completed_tasks: 7).

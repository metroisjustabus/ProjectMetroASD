Implementation Plan: FR5 & FR16

Phase 0: Agent Governance & Prompt Logging Setup

Initialize .ai/prompt-log.md so all subsequent agent interactions for FR5 and FR16 are recorded consistently.

Ensure avante.md (or .ai/coding-standards.md) instructs the agent to append every prompt to .ai/prompt-log.md before finishing a task.

Phase 1: Occupancy Capacity Logic (FR16 — Backend)

Implement configurable threshold calculation (LOW < 50%, MEDIUM 50–89%, FULL >= 90%) in the Ticketing & Occupancy Service.

Expose GET /api/occupancy/{tripInstanceId}.

Add unit tests covering boundary values (0%, 49%, 50%, 89%, 90%, 100%, and maxCapacity = 0).

Phase 2: Real-Time Trip Tracking Endpoint (FR5 — Backend)

Implement GET /api/trips/{tripInstanceId} in the Core Backend.

Apply active disruption rules:

Constant delay offset to remaining stops (AM-10).

Mark subsequent stops CANCELLED on cancellation (FR7).

Mark skipped stops NOT_SERVED and diverted stops with target line info (AM-11).

Add unit tests for on-time, delayed, cancelled, and diverted trips.

Phase 3: Web App Trip Tracking & Capacity View (FR5 + FR16 — Frontend)

Build the TripTrackingPage component displaying trip status, stop timeline (formatted in Europe/Lisbon), and the CapacityBadge component.

Implement 5-second polling hook with cleanup on unmount (AM-08).

Handle Occupancy Service failure gracefully by displaying Capacity: Unavailable while keeping trip tracking functional (NFR1, NFR2).

Phase 4: Verification & CI Gate

Run backend unit tests, frontend linter/tests, and verify .ai/prompt-log.md has entries for every completed task.

Update .status to completed.

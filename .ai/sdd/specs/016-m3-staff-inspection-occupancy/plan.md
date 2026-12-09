# Delivery Plan

## Human approvals

The requester explicitly approved the plan, requirements, design and task list together on 2026-12-07. The exact approval and accompanying decisions are recorded in [prompt log entry 5](prompt-log.md).

| Phase | Recorded approval |
|---|---|
| Plan | `plan:approved` |
| Requirements | `requirements:approved` |
| Design | `design:approved` |
| Tasks | `tasks:approved` |

The requester authorised the transition to `implementation:in-progress` and execution of T1 only.

1. **Confirm the contract.** Compare the Ticketing OpenAPI specification, handlers and WebApp client on the target branch with design.md. Verify the approved trip inspection view, five-second refresh and Staff access design.
2. **Integrate Staff access.** Reuse the session, navigation and HTTP client. Check navigation, direct access and session changes.
3. **Implement ticket inspection.** Query by ticket or dated trip. Show history and the approved view for accepted validations on the selected dated trip.
4. **Implement occupancy on the merged branch.** The Staff branch already includes PR #63. Extend the shared Ticketing read for the Staff fields, keep the passenger badge working, and implement the selected-trip refresh described in design.md.
5. **Verify and deliver.** Run the scenarios in requirements.md, lint, tests and build. Record evidence for the issue, PR and Task Plan.

Dependencies include a Core session with the STAFF role, a reachable Ticketing service and a dated trip with data for integrated verification. Use representative contract responses in automated tests.

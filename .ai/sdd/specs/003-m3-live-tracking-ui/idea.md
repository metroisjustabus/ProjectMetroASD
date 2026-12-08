Feature Idea: Real-Time Trip Tracking & Passenger Capacity Monitoring (FR5, FR16)

Problem Statement

Passengers consulting an upcoming scheduled trip need to know two things in real time before boarding:

Operational status (FR5): Whether the specific dated trip instance is on time, delayed (with updated arrival times), diverted, or cancelled.

Occupancy status (FR16): How crowded the vehicle currently is (Low, Medium, or Full) based on accepted ticket validations.

Target Actor

Passenger (Public / Unauthenticated): Per IN-02, trip consultation and capacity viewing are public and do not require login.

Scope

In Scope:

Public trip detail endpoint(s) returning a dated trip instance, its stop schedule, active disruptions (delay, cancellation, diversion), and live capacity status.

Real-time/near-real-time UI updates (within ~5 seconds via SSE or polling, per AM-08).

Graceful degradation when the Ticketing & Occupancy Service is unreachable (NFR1, NFR2).

Automatic logging of all AI agent prompts given during this feature's development to .ai/prompt-log.md.

Out of Scope:

Staff back-office forms for creating disruptions (FR6–FR8 write paths) or inspecting ticket history (FR14, FR15).

Push/in-app disruption notifications (FR9, FR20).

Ticket purchasing and validation workflows (FR10–FR13).

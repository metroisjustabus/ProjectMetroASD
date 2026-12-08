Feature Requirements: FR5 & FR16

1. Functional Requirements

FR5 — Real-Time Trip Tracking

FR5.1: A passenger must be able to consult a specific dated trip instance (AM-02) without logging in (IN-02).

FR5.2: The trip view must display the ordered list of stops with scheduled times and, when active disruptions exist, reflect:

Delay (AM-10): Recalculated expected arrival/departure times for remaining stops.

Cancellation (FR7): Affected subsequent stops clearly marked as CANCELLED.

Diversion (AM-11): Skipped stops marked as NOT_SERVED and replacement stops/lines marked with Diverted from line X.

FR5.3: Operational changes must appear in the passenger view within ~5 seconds without a manual page reload (AM-08).

FR5.4: All timestamps must be stored in UTC and displayed in Europe/Lisbon (MI-09).

FR16 — Passenger Capacity Monitoring

FR16.1: When consulting an upcoming trip instance, the system must display a capacity status badge derived from current occupancy vs. max_capacity (AM-06, AM-07):

LOW: occupancy < 50%

MEDIUM: 50% ≤ occupancy < 90%

FULL: occupancy ≥ 90%

FR16.2: Occupancy thresholds (50%, 90%) must be configurable via environment variables or service config (AM-07).

2. Non-Functional & Process Requirements

NFR1 / NFR2 (Failure Isolation & Resilience): If the Ticketing & Occupancy Service times out or is unavailable, the trip tracking view (FR5) must still load normally and display capacity status as UNAVAILABLE rather than failing the request.

NFR7 (Observability): Both backend endpoints must log structured errors on upstream timeouts and expose health checks.

NFR8 (Quality Gates): All changes must pass unit tests, linter checks, and CI builds.

AI-LOG (Prompt Logging): Every prompt given to the AI agent during the specification, implementation, or debugging of this feature must be appended to .ai/prompt-log.md with a timestamp, task ID, prompt summary/text, and resulting files changed.

3. Acceptance Criteria (Given / When / Then)

AC-1 (On-Time Trip + Low Occupancy):

Given a scheduled trip instance with max_capacity = 50, occupancy = 10, and no active disruptions,

When a passenger opens the trip view,

Then all stops show scheduled times in Europe/Lisbon and the capacity badge displays Low Occupancy.

AC-2 (Delayed Trip + Full Capacity):

Given a trip instance with a +10 minute delay and occupancy = 46 / 50 (92%),

When the passenger views the trip,

Then remaining stops show +10 min updated times, the trip status shows DELAYED, and the capacity badge displays Full.

AC-3 (Occupancy Service Down — Graceful Degradation):

Given the Ticketing & Occupancy Service is unreachable or times out,

When the passenger views a trip,

Then the trip schedule and disruptions still render with HTTP 200 and capacity status shows Unavailable.

AC-4 (Prompt Logging):

Given the agent executes any task in tasks.md,

When the task completes,

Then .ai/prompt-log.md contains a new entry logging the user prompt, date/time, and modified files.

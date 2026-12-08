Technical Design: FR5 & FR16

1. Architecture & Component Boundaries

Aligned with System Decomposition (Section 6):

Core Backend: Owns trip_instances, stops, and disruptions. Exposes the trip tracking REST endpoint and optionally aggregates occupancy from the Ticketing & Occupancy Service (or the Web App queries both independently with isolated error handling).

Ticketing & Occupancy Service: Owns validations and occupancy. Exposes an internal/public read endpoint for trip occupancy status.

Web App (Frontend): Renders the Trip Tracking page, polls every 5 seconds (or subscribes via SSE) per AM-08, and formats UTC timestamps into Europe/Lisbon.

2. API Contracts

A. Core Backend — `GET /api/trips/{trip_instance_id}`

The [Core OpenAPI contract](../../../../contracts/openapi/core.yaml) preserves `id` and adds `line_id` (the line code), `status`, nullable `disruption`, and ordered `stops`. Stop fields include `stop_id`, `name`, `scheduled_arrival_utc`, nullable `estimated_arrival_utc`, `stop_status` and optional `diverted_from_line`. Unknown trip UUIDs return HTTP 404. Ticketing continues to use this endpoint to confirm trip existence.

On this branch Core seeds a single dated sample into memory at startup: L3 outbound on 2026-12-08 at 09:00 Europe/Lisbon, UUID `4ea49409-ffbb-5ba8-a1e5-8473809e35ee`. Its UUIDs match the Core network seed convention. Its nine ordered stops and minute offsets come from the approved network and timetable seeds. Full FR5 integration still needs the SQLite trip source and stored stop schedules and disruptions. When integrating PR #56, keep one handler for the trip detail route and preserve `id` and HTTP 404.

B. Ticketing & Occupancy Service — `GET /api/occupancy/{trip_instance_id}` and `GET /api/occupancy?trip_instance_id=a,b`

Both endpoints use spec 005's [Occupancy schema](../../../../contracts/openapi/ticketing.yaml). The single endpoint returns one object, and the batch endpoint returns an array in request order. Each object has `trip_instance_id`, `current_occupancy`, `max_capacity`, `remaining`, `status`, `manual_adjustment` and `updated_at`. Only spec 005 assigns LOW, MEDIUM or FULL. Missing observations return HTTP 200 with zero occupancy, the configured positive default capacity, LOW and null `updated_at`. Zero capacity is rejected by startup configuration and the SQLite constraint. The WebApp derives a display percentage from the counts and displays “Capacity: Unavailable” on request failure.

3. Resilience & Real-Time Strategy

Timeout & Fallback (NFR1, NFR2): Any call to /api/occupancy/{trip_instance_id} uses a strict timeout (e.g., 2s). On timeout or 5xx error, render “Capacity: Unavailable” without blocking /api/trips/{trip_instance_id}.

Real-Time Updates (AM-08): Start with 5-second polling on the Trip Tracking view (clean, stateless, easy to test); keep the data-fetching hook isolated so it can be upgraded to SSE without changing UI components.

4. Agent Prompt Logging Format (.ai/prompt-log.md)

Every time the agent completes a prompt for this feature, it appends an entry to .ai/prompt-log.md:

### [YYYY-MM-DD HH:MM UTC] — Task T#
- **Prompt:** "<exact or verbatim user prompt>"
- **Summary of Action:** <brief description of what was implemented>
- **Files Modified:** `<file1>`, `<file2>`

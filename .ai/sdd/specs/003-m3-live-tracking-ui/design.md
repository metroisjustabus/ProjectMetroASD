Technical Design: FR5 & FR16

1. Architecture & Component Boundaries

Aligned with System Decomposition (Section 6):

Core Backend: Owns trip_instances, stops, and disruptions. Exposes the trip tracking REST endpoint and optionally aggregates occupancy from the Ticketing & Occupancy Service (or the Web App queries both independently with isolated error handling).

Ticketing & Occupancy Service: Owns validations and occupancy. Exposes an internal/public read endpoint for trip occupancy status.

Web App (Frontend): Renders the Trip Tracking page, polls every 5 seconds (or subscribes via SSE) per AM-08, and formats UTC timestamps into Europe/Lisbon.

2. API Contracts

A. Core Backend — GET /api/trips/{tripInstanceId}

Returns the dated trip instance, ordered stops, and active operational changes.

{
  "tripInstanceId": "trip-2026-12-02-L12-0805",
  "lineId": "L12",
  "status": "DELAYED",
  "disruption": {
    "type": "DELAY",
    "delayMinutes": 10,
    "divertedToLine": null,
    "message": "Traffic congestion on Avenida Central"
  },
  "stops": [
    {
      "stopId": "S01",
      "name": "Estação Central",
      "scheduledArrivalUtc": "2026-12-02T08:05:00Z",
      "estimatedArrivalUtc": "2026-12-02T08:15:00Z",
      "stopStatus": "DELAYED"
    }
  ]
}


Possible status values: ON_TIME, DELAYED, DIVERTED, CANCELLED.

Possible stopStatus values: ON_TIME, DELAYED, CANCELLED, NOT_SERVED, DIVERTED_FROM_LINE.

B. Ticketing & Occupancy Service — GET /api/occupancy/{tripInstanceId}

Returns occupancy metrics and computed status based on configurable thresholds (OCCUPANCY_MEDIUM_THRESHOLD=50, OCCUPANCY_FULL_THRESHOLD=90).

{
  "tripInstanceId": "trip-2026-12-02-L12-0805",
  "currentOccupancy": 46,
  "maxCapacity": 50,
  "occupancyPercentage": 92,
  "capacityStatus": "FULL"
}


Possible capacityStatus values: LOW, MEDIUM, FULL, UNAVAILABLE.

3. Resilience & Real-Time Strategy

Timeout & Fallback (NFR1, NFR2): Any call to /api/occupancy/{tripInstanceId} uses a strict timeout (e.g., 2s). On timeout or 5xx error, return/render capacityStatus: "UNAVAILABLE" without blocking /api/trips/{tripInstanceId}.

Real-Time Updates (AM-08): Start with 5-second polling on the Trip Tracking view (clean, stateless, easy to test); keep the data-fetching hook isolated so it can be upgraded to SSE without changing UI components.

4. Agent Prompt Logging Format (.ai/prompt-log.md)

Every time the agent completes a prompt for this feature, it appends an entry to .ai/prompt-log.md:

### [YYYY-MM-DD HH:MM UTC] — Task T#
- **Prompt:** "<exact or verbatim user prompt>"
- **Summary of Action:** <brief description of what was implemented>
- **Files Modified:** `<file1>`, `<file2>`

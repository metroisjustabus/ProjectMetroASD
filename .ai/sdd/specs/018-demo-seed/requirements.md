# Requirements

| ID | Requirement | Source |
|---|---|---|
| DS-01 | Every seeded trip instance has one `stop_schedules` row per stop of its line, `sequence_order` 1…n in travel order, status `SERVED`. | FR4, FR5, FR6, docs/seed/02 |
| DS-02 | Outbound minute of a stop = minutes in docs/seed/01 (2 min between stops up to Quinta da Ponte, 3 min from Ceira). Inbound = reversed order, `min_volta = min_total − min_ida`. Arrival = departure = estimated arrival. | docs/seed/01 |
| DS-03 | Times are the template's local Europe/Lisbon departure on the trip date plus the minutes, stored in UTC (RFC 3339). | MI-09, AM-02 |
| DS-04 | Seeding is idempotent and never overwrites existing occurrences (delays, skipped stops, disruptions). | NFR3, MI-07 |
| DS-05 | `deploy/seed-demo.py` applies on day D: L2 OUTBOUND 09:00 cancelled, L2 OUTBOUND 17:00 diverted to L1 (docs/seed/02); occupancy adjustments L1 OUTBOUND 08:00 = 25, L1 OUTBOUND 08:30 = 55, L3 INBOUND 18:00 = 75 (docs/seed/04). | FR7, FR8, FR15–FR17 |
| DS-06 | The script creates (or signs in) a demo passenger and buys one ticket of each type with a fixed `Idempotency-Key` per type, so a second run buys nothing new. | FR10, NFR3 |
| DS-07 | Credentials and the JWT secret come from environment variables or the compose env file, never from the repository. | AGENTS.md §6 |

Out of scope: the L1 08:30 delay of docs/seed/02 (there is no staff delay endpoint yet; it belongs to
spec 011 / #26), extending the window, new endpoints.

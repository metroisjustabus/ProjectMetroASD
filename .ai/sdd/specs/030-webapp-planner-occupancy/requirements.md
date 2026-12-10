# Requirements

| ID | Requirement | Source |
|---|---|---|
| PO-01 | Every visible departure shows a capacity state with text (Low / Medium / Full / Checking… / Unavailable) for its own `trip_instance_id`. | FR16 |
| PO-02 | Values come from Ticketing's occupancy (accepted validations + adjustments); the planner and Live Tracking show the same state for the same trip. | FR17, AM-06, AM-07 |
| PO-03 | Ticketing down or slow → "Unavailable" per row; departures, times and tracking still work. | NFR1, NFR2 |
| PO-04 | Only rows on screen are read ("Show more" loads the next ones); requests are aborted when the search changes. | NFR2 |
| PO-05 | Tests: states per row, unavailable, coherent with tracking; manual check that an accepted validation raises the planner value. | NFR8 |

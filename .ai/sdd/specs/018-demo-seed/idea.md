# Idea — Complete timetable and demo data (spec 018)

The Core seed creates lines, stops, templates and dated trips (D−1 … D+7) but no `stop_schedules`, so
stop timetables, the trip search (FR5) and the trip tracking have nothing to show. Spec 013 planned
to use a complete timetable "when the team provides the times between stops": `docs/seed/01` now
has them (minutes from the terminal per line). The member also wants one script that fills the
running stack with the demo scenarios of `docs/seed/02` and `docs/seed/04` and a passenger with tickets.

# Plan

Member decisions (2026-12-08): timetable in the regular Core seed; demo script with day-D
scenarios, occupancy and a passenger with tickets; keep the D−1 … D+7 window (AM-01, AM-02).

- Core: after `SeedNetwork`, generate the stop occurrences of every dated trip that has none, from
  the line order and the minutes in `docs/seed/01`. Trips that already have occurrences (and their
  delays or disruptions) are left untouched. The separate demo database (spec 013) is unchanged.
- `deploy/seed-demo.py` (Python standard library only, no new dependency): talks only to the public
  REST APIs (AGENTS.md 3.1), as staff and passenger, and can be run again without duplicating data.

# Plan

New staff page "Disruptions" next to "Staff inspection" (same `#staff` area and `StaffAccess` guard).
Staff picks a line and a date, then a trip; the page shows the trip's stop occurrences (planned and
estimated), the current state and the history, and offers the actions the Core allows for that
state. Uses only Core routes (spec 012 + spec 019). Depends on spec 019 for the delay route, so the
branch starts from `feature/M3-core-delay-events`.

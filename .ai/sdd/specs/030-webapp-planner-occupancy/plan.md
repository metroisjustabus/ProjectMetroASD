# Plan

Each departure row of the planner reads the public occupancy of its `trip_instance_id` with the
existing `readTripOccupancy` (Ticketing through `/ticketing/api/occupancy/{id}`, 2 s timeout) and
shows the existing `CapacityBadge` in compact form. Failure → "Capacity: Unavailable"; the search
keeps working. No backend change.

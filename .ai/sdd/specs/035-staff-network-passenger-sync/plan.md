# Implementation plan

1. Reproduce each symptom on a local stack using separate Staff and passenger
   sessions. Record the saved change, effective date, public API response and
   rendered result.
2. Trace the Core reads and dated-trip generator. Fix confirmed discrepancies
   in route version selection, ordered stop occurrences and scheduled times.
3. Verify and correct the network map and line detail/map independently.
   Include a new stop code with no predefined schematic position and a shared
   stop removed from only one line.
4. Trace cancellation text from the producer to the passenger notification.
   Include the affected line while retaining event compatibility and existing
   delivery behaviour.
5. Run regression tests and an integrated Staff-to-passenger walkthrough.
   Link each acceptance requirement to its evidence.

Use the local stack for test edits. Record findings from each task before
starting the next one.

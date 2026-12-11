# Staff network edits in passenger views

## Problem

Staff can save changes under Manage network → Route, but passengers report that
removed stops remain on the network and line maps, newly assigned stops are
missing, and edits to “Minutes from previous stop” do not appear in live trip
tracking. A cancellation notification also gives the date and departure time
without identifying the affected line.

## Expected outcome

Passengers see the route version applicable to their service date. A new stop
appears on both maps and in trips generated for that route version. Staff can
tell when a saved edit takes effect. Cancellation messages identify the line
using a passenger-facing code or name.

## Existing decision

Spec 020, particularly NM-02, NM-03 and NM-06, preserves already-published
trip instances. Verify the reported timing problem using one published trip
and one newly generated trip eligible for the edited route. Record both trip
IDs, service dates and directions.

## Traceability

Relates to Staff network management (#86), passenger network consultation,
real-time trip tracking and disruption notifications. Add the GitHub issue
number when available.

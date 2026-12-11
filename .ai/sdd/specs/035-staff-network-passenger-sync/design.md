# Design and test strategy

## Route data and effective dates

Trace a Staff save through web/src/pages/staff/StaffNetwork.jsx,
web/src/api/staffNetwork.js, the Core route-version write, public reads and
dated-trip generation. Capture the response used by each passenger view before
deciding whether the correction belongs in persistence, the API or rendering.

Establish which service date an undated map represents. Use the existing
Europe/Lisbon service-date rules. Test both sides of the effective-date
boundary with controlled dates. Use stable IDs and ordered stop occurrences;
the same stop may occur more than once in a route.

Calculate scheduled times from the departure and the applicable segment
durations. Verify outbound and inbound traversal. Keep operational delay
offsets separate from scheduled times. Preserve published trip instances
as required by spec 020.

## Network and line maps

Inspect web/src/hooks/useLineNetwork.js, web/src/networkMapLayout.js,
web/src/pages/passenger/NetworkMapPage.jsx and
web/src/pages/passenger/LinesPage.jsx.

The network schematic contains predefined positions for known stop codes.
Verify separately that the API returns the stop, that the view lists it and that
the map draws it. Preserve the established layout for existing stops. Provide
deterministic placement for new intermediate and terminal stops, including
stops without geographic coordinates. Derive line connections and interchange
membership from the effective route. Verify that removing a shared stop from
one line preserves its other connections.

## Cancellation notifications

Inspect services/notification/internal/domain/notification.go, its tests, the
cancellation producer and the event contract. Trace where a passenger-facing
line code or name is available. Preserve the existing departure time, service
date, optional reason and deduplication key. Keep delivery independent of a
mandatory synchronous Core lookup. If the event contract changes, apply the
repository's compatibility rules and test an older payload.

## Evidence

Use separate Staff and passenger sessions against the same isolated local stack.
Capture the effective date, line ID, direction, published trip ID and newly
generated trip ID. Record the actual API response and screenshots of both maps,
the timeline and the delivered cancellation notice. Store sanitized evidence
under this spec's evidence/ directory. Exclude credentials, cookies and tokens.

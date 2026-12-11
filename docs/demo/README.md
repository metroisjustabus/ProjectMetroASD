# Demo videos

Two recordings of the whole system, one desktop and one mobile. Each video shows two
browser sessions side by side at the same time:

- **left:** the passenger;
- **right:** the Staff member.

A caption on each side says what is happening and which requirement it covers.

| Video | Viewport | Length |
|---|---|---|
| [`MetroIsJustABus-desktop.mp4`](MetroIsJustABus-desktop.mp4) | 1280×800 per side | 3:56 |
| [`MetroIsJustABus-mobile.mp4`](MetroIsJustABus-mobile.mp4) | Pixel 7 (412×839) per side | 4:07 |

GitHub plays MP4 files in the browser. If the preview does not load, use **View raw**
to download the file.

## What is shown

1. **Passenger, without an account**
   - home search and trip tracking;
   - lines, map and network search with stop schedules (FR2–FR5).
2. **Accounts**
   - Staff signs in.
   - The passenger types a wrong password twice and sees how many attempts are left before sign-in is blocked (spec 038).
   - The passenger then creates an account and signs in (FR1).
3. **Alerts and tickets**
   - the passenger follows the Blue Line (FR18, FR19);
   - buys a 10-journey pack (FR10, NFR3);
   - sees the ticket in the wallet (FR11).
4. **Validation**
   - Staff validates the ticket on a trip (FR13).
   - The same ticket on the same trip is stored as DUPLICATE and does not use a journey (NFR3, AM-05).
   - The wallet shows 9 of 10 journeys left.
5. **Inspection**
   - Staff inspects the ticket and the trip occupancy (FR14–FR16).
6. **Disruptions**
   - Staff delays, cancels and diverts three trips (FR6–FR8).
   - The passenger receives each notification (FR9, FR20).
   - The passenger opens the delayed trip, with estimated times and service date (FR5).
7. **Network management**
   - Staff renames a stop and the passenger sees the new name.
   - Staff changes a route segment time with an effective date.
   - Staff shows the schedules and the service calendar.
8. **Clean-up**
   - Staff restores the network and resolves and resumes the trips.
   - The passenger receives the "resolved" notifications.
   - Both sign out.

## How they were recorded

- The browser was driven by Playwright and recorded on 2026-12-11.
- The target was the development environment (https://metroisjustabus-dev.tail19f1b3.ts.net), running release `b000570`. This is the same application code as `main`.
- The production server was offline at that time.
- Every change made during the recording was reverted at the end. Disruptions are kept as resolved history (MI-07).

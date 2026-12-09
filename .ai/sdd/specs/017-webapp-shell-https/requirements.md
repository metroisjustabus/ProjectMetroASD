# Requirements

| ID | Requirement | Source |
|---|---|---|
| SH-01 | `docker compose -f deploy/docker-compose.local.yml up --build` serves the WebApp on `https://localhost:8443` and a passenger can sign up, sign in, buy a ticket and see it in the wallet. | FR1, FR10, FR11, NFR6 |
| SH-02 | The dev compose (`deploy/docker-compose.dev.yml`) serves the app over HTTPS on the VM address given in `PUBLIC_HOST`, with the auth variables taken from the environment (no secret in the repo). | FR1, NFR5, AGENTS §6 |
| SH-03 | Public consultation keeps working over plain HTTP on port 5000 and when auth is not configured. | IN-02, NFR1 |
| SH-04 | Navbar follows the design: logo + "metro is / just a bus" wordmark, pages as links with the yellow underline for the current one, "Sign in"/"Account" and "Buy ticket" buttons, "Menu" button under 1000 px. Staff link only for STAFF. | design/, FR14 |
| SH-05 | Home follows the design hero: heading, lead text, buttons, animated bus scene (respects reduced motion). The trip-tracking form replaces the planner card in the dark card slot. The M1 "Backend says"/health placeholder is removed. | design/, FR5 |
| SH-06 | Footer follows the design, with links only to pages that exist. | design/ |
| SH-07 | Ticket store cards use the design ticket card (yellow top with notch, price, conditions list, Buy button). | design/, FR10 |
| SH-08 | Existing WebApp tests keep passing; new tests cover the navbar, mobile menu and home. | NFR8 |

## Change 2026-12-08 (member request after PRs #74, #75 and #76)

| ID | Requirement | Source |
|---|---|---|
| SH-09 | Navigation shows only the pages the visitor can use: guests see Home, Lines, Map and Network; Tickets, Wallet and "Buy ticket" appear only for a signed-in PASSENGER; Staff inspection only for STAFF. If the session ends on a protected page, the app returns to Home. The server keeps enforcing roles (AGENTS §6). | FR1, FR10, FR11, FR14, IN-02 |
| SH-10 | **Lines** page ("The lines, stop by stop") as in the design: one tab per line, header with symbol, name, terminals, number of stops, first–last departure and time between buses, horizontal diagram with every stop, terminals, interchanges (other line symbols) and fare zones. Stops, zones and lines come from `GET /api/lines` and `GET /api/lines/{id}/stops`; departures from `GET /api/trips?date=&line_id=`. Inactive lines show "Under construction". | FR2, FR3, design/ |
| SH-11 | **Map** page ("Network map") as in the design: schematic map with the lines drawn in parallel on shared sections, interchanges, terminals, river and legend. Line membership and stop names come from the API; only the drawing positions are a fixed schematic layout in the WebApp. | FR2, design/ |
| SH-12 | The home hero follows the design: the dark card holds the trip search from PR #76 (origin, destination, date); hero buttons "See the lines" and "Network map". | FR5, design/ |

## Change 2026-12-08 (2) — richer home (member choice: all four sections)

| ID | Requirement | Source |
|---|---|---|
| SH-13 | Trip search laid out as the design planner: "From ⇅ To" on one row (swap button), "Date" and "Search" on the next row (no time field). Results appear after Search as rows (line symbol, line, departure time) that open the trip tracking; the query and results are kept when returning. | FR5, design/ |
| SH-14 | Home sections below the hero: line status ribbon (per line from today's trips: running with interval, delayed, cancelled or diverted counts, or under construction, always as text); lines at a glance (one card per line opening the Lines page on that line); how it works (buy, validate, follow); fares from the public ticket catalogue with "Buy" for passengers and "Sign in to buy" for guests. | FR2, FR5, FR7, FR8, FR10, design/ |

## Change 2026-12-08 (3) — planner shows trips at once (requested by the member)

| ID | Requirement | Source |
|---|---|---|
| SH-15 | As in `design/index.html`, the planner opens on Coimbra-B → Lousã - Estação and searches at once; swapping a searched route searches again. Today lists only departures not yet gone; if none are left, the opening search moves to the next day and says so, and a manual search offers "See tomorrow". Each row shows departure → arrival, "towards" terminal, duration and the trip state as text (Delayed, Cancelled, Diverted), read from `/api/trips/{id}/stop-schedules`; three rows first, then "Show more". | FR5, FR7, FR8, design/ |

## Change 2026-12-08 (4) — "Leave at" in the planner (requested by the member)

| ID | Requirement | Source |
|---|---|---|
| SH-16 | The planner adds the design's "Leave at" time next to the date (Date, Leave at, Search), prefilled with the current Lisbon time so every search lists the departures closest to it first. With a time, it lists the date's departures from that time (Lisbon time; after midnight counts as later); cleared, it keeps SH-15 (today from now, another date the whole day). Moving to the next day clears the time. | FR5, design/ |

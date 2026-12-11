# T5 integrated verification

On 2026-12-11, revision `03a78f55755c377584b91bbe5c7e4b05128856ac` ran in the isolated `metro035-t5` Compose project with fresh volumes for Core, Ticketing, Notification and RabbitMQ and with the WebApp behind HTTPS. The final walkthrough used one authenticated Staff profile and one authenticated passenger profile in Chromium. The Staff saved routes through the WebApp and used the Staff API for cancellations and the rejected deactivation. The passenger followed both lines through the Notification API and read the actual messages in the WebApp.

**Result:** R1, R2, R3 and R5 passed. T5 exercised R4 and reproduced an acceptance failure: the passenger timeline showed no service date. That gap was fixed afterwards (see [R4 follow-up](#r4-follow-up-2026-12-11)), so R1–R6 now pass and the spec is `implementation:done`.

## Requirement results

| Requirement | Expected and observed | Evidence |
|---|---|---|
| R1 | The new stop `T5NEW035` (Mondego Gate), created without coordinates, was absent from the pending public route. At effectiveness, both passenger views showed its label and marker between Casa do Sal Norte and Açude. The L3 SVG path connected the three markers in order. The line diagram, accessible lists and effective public stop IDs agreed with the Staff route. | Network [before](t5-before-map.png), [pending](t5-pending-map.png), [effective](t5-effective-map.png). L3 [before](t5-before-l3.png) and [effective](t5-effective-l3.png). [Public API and DOM](t5-observations.jsonl). |
| R2 | Loja do Cidadão (`STOP_34`) left the L3 path and membership while L2 retained it. The network marker became an L2-only circle and L3 bent around it. The edited display name Casa do Sal Norte appeared on fresh reads even while the route change was pending. Core returned 409 when Staff tried to deactivate the stop L2 still serves, and published L3 schedules retained its historical occurrence. | [Network SVG and Staff API](t5-observations.jsonl), [L2 diagram](t5-effective-l2.png), [Core boundary and deactivation regression](T2-core-propagation.md). |
| R3 | New L2 and L3 trips matched each saved route's ordered stop IDs and cumulative segment times in both directions. On L2 outbound, the segment ending at Aeminium went from 2 to 5 minutes. Its offset changed from 8 to 11 minutes, with upstream offsets fixed and every downstream offset up by 3. Inbound, Aeminium stayed at +69 minutes and the +3 shift began at the next stop, Loja do Cidadão. On L3 the new timeline included Mondego Gate and excluded Loja do Cidadão. | [Timing arrays and stop schedules](t5-observations.jsonl), [published L2 timeline](t5-published-l2.png), [new L2 timeline](t5-generated-l2.png), [published L3 timeline](t5-published-l3.png), [new L3 timeline](t5-generated-l3.png). |
| R4 | **Passed after the follow-up below.** Both Staff confirmations displayed Lisbon service date **2026-12-19**. Fresh reads changed at that boundary with Core and SQLite running continuously. All four sampled published trips kept their IDs, stop occurrence IDs, order, scheduled and estimated times and disruption state. A cancellation on the published L2 inbound trip and its public history stayed identical. Stop names are live catalogue metadata, so the comparison excludes the name field changed by the explicit rename. **Failure:** neither the published nor the new passenger timeline visibly identifies its service date. For example, the new L2 timeline shows Aeminium at 08:11, with the full timestamp available only in the `time[datetime]` attribute. | [L3 Staff confirmation](t5-staff-date.png), [L2 Staff confirmation](t5-staff-timing-date.png), [unchanged published timeline](t5-published-l2-reread.png), [new timeline showing the gap](t5-generated-l2.png), [published API snapshots and disruption history](t5-observations.jsonl). |
| R5 | Core published real L2 and L3 cancellations at the same 08:00 departure for 2026-12-19. Notification returned one `SENT` notice per cancellation with line, time, date and reason. Replaying both events and then sending a fresh envelope for the same disruption added zero notices. A legacy v1 event omitting line code and reason added one notice. The signed-in passenger saw exactly three cards. | [Broker envelopes and passenger API](t5-observations.jsonl), [passenger screenshot](t5-notifications.png), [T4 contract and reason coverage](T4-cancellation-line.md). |
| R6 | The real Staff-to-passenger walkthrough ran and recorded R1–R5, including the R4 failure. The Core, Notification and Ticketing Go suites passed. WebApp lint, 187 tests in 28 files, and the production build passed. | [Walkthrough driver](t5-browser.mjs), [Go results](t5-go-tests.log), [WebApp results](t5-web-checks.log), [cleanup](t5-cleanup.log). |

The passenger received “The 08:00 trip on line L2 on 2026-12-19 has been cancelled. T5 road closure for L2.” and “The 08:00 trip on line L3 on 2026-12-19 has been cancelled. T5 road closure for L3.”

## Trip and route fixtures

The actual Lisbon date was 2026-12-11. The last published day at save time was 2026-12-18 at both lines and the newly generated day was 2026-12-19. Compare elapsed minutes from departure because the published weekday trips left at 07:00 and the generated Saturday trips left at 08:00.

| Line and direction | Published 2026-12-18 | Generated 2026-12-19 |
|---|---|---|
| L2 outbound | `72b94cde-21e7-5263-89ad-1910b09c0533` | `9eaeec4f-032f-5622-9454-d2168916bd42` |
| L2 inbound, published control cancellation | `67745217-c1b5-500b-80b4-4c1f9a8000ac` | `2c83229d-d406-5bcf-aa63-9217a8926638` |
| L3 outbound | `b659feff-d448-52df-ba27-f836650652af` | `6c830589-afe9-5c13-95ce-7c943ea28ece` |
| L3 inbound | `75bb3c6c-5390-5894-b425-4a52fe776f36` | `8b7313d6-37b3-59a2-9e5c-fce53fc73d48` |

L2 `140b35d5-9fa5-5e50-a94e-c2791a65659e` saved route version `dc135281-a718-4f62-a2e7-42586b7f32b7`. L3 `03deb6ad-79be-51cc-98f9-c8a308eaa29a` saved version `5552aa2c-1cb7-42e7-8bf9-2652fb91ecf3`.

## Reproduction and limits

1. From the tested revision, start a fresh Compose project using `deploy/docker-compose.local.yml` and a private env file with `APP_ENV=test`, fixture `AUTH_STAFF_EMAIL`, generated `AUTH_STAFF_PASSWORD`, generated `JWT_SECRET`, and dedicated `RABBITMQ_USER` and `RABBITMQ_PASSWORD`. Name the project `metro035-t5`. Publish HTTPS at loopback port 8443, Core at loopback port 19550 and RabbitMQ management at loopback port 19572. Reset the WebApp, Ticketing and Notification host ports in the override so they stay on the Compose network.
2. Before starting Core, copy `services/core` into the run directory and apply the existing [service-clock patch](service-clock.patch), adjusting its paths to the temporary copy. Build it with `CGO_ENABLED=0 go build -buildvcs=false -o "$run/core-t5" .` and bind-mount the executable read-only at `/app/core`. Mount a traversable, initially empty `"$run/clock"` directory read-only at `/t1-clock`. The driver writes a readable `service-date` after saving both routes, and the test clock advances Core's public route reads and normal service-window worker. The passenger browser aligns its display clock on the effective date. Session handling, cancellation creation and notification delivery use wall time on the services.
3. Save the private env file as `$run/local.env` and the fixture Staff values as an `email` and `password` JSON object in `$run/staff.json`. Use fresh Chromium profiles with `--ignore-certificate-errors` for the local HTTPS fixture and CDP ports 19532 (passenger) and 19533 (Staff). Start both at `about:blank` and run `node t5-browser.mjs "$run"`. The driver signs up the passenger, saves the fixtures, captures the before and after state, and replays the broker events. Its final `verified` flag confirms the walkthrough assertions ran. The independent `visibleDate` field captures the unresolved R4 check.
4. Run `go test -count=1 ./...` in each of `services/core`, `services/notification` and `services/ticketing`, and run `npm run lint`, `npm test` and `npm run build` in `web/`. Core and Ticketing need loopback for their HTTP test servers. The first sandboxed attempts were denied that bind, and the suites passed with loopback.
5. Tear down only the isolated project with Compose `down --volumes`. The cleanup query found no remaining T5 containers, volumes or networks.

The controlled run covers a single Lisbon effective-date transition on a seeded local network, live in-app notifications and rejection of deactivation for a still-served stop. It did not exercise external email delivery, a successful deactivation of a historical-only stop, or an unmodified wall-clock rollover. Early driver attempts encountered a date-file permission issue and a browser startup race. The accepted run used a readable test clock file and fresh profiles with the map fully loaded before login. Evidence contains synthetic fixtures, no credentials or session material, and no production code changes.

## R4 follow-up (2026-12-11)

Requested by João Canais to finish T5 and integrate the branch into `develop`.

**Change:** the trip tracking page shows **Service date: <weekday> <day> <month> <year>** under its title,
inside a `time` element with the ISO date. The trip API has no date field, so the page uses the Lisbon
day of the first stop, which is the trip's service date (MI-09). A stop reached after midnight shows
its own day, for example `00:11 (Sunday 20 December)`, so it is not read as the service date's. No API
or contract change. Files: `web/src/pages/passenger/TripTrackingPage.jsx`, `web/src/App.css`.

| Check | Result |
|---|---|
| New unit test (`TripTrackingPage.test.jsx`): date shown, ISO `dateTime`, a stop after midnight with its day | Pass |
| WebApp lint, tests and build (Node 20) | Lint clean; 188 tests in 28 files; build ok |
| Go `-race` tests of Core, Notification and Ticketing, after merging `develop` | Pass |
| Local stack, trip L2 20:00 of 2026-12-12 (`5a441617-3cc7-57f9-ba22-db656c7f921d`) in Chromium | "Service date: Saturday 12 December 2026"; 32 stops, 20:00 to 21:17. [Screenshot](t5-service-date.png) |

The full Staff-to-passenger walkthrough above was not repeated: the change only adds the date to the
page and leaves the data flow unchanged.

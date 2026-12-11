# Acceptance requirements

| ID | Observable result |
|---|---|
| R1 | Once a route edit is effective, fresh passenger reads show the applicable ordered route on the network map and line detail/map. A newly assigned stop with a previously unseen code has a visible label, marker and route connection. |
| R2 | Removing a stop occurrence updates the affected line's path and membership. A stop shared with another line remains visible on that line. Supported edits to displayed stop metadata appear on a fresh read. Stop deactivation follows the existing validation and history rules. |
| R3 | A trip generated under the edited version uses its stop order and segment durations. On an otherwise unchanged outbound route, changing the segment ending at Aeminium from 2 to 5 minutes shifts the scheduled time there and downstream by 3 minutes. Upstream times stay fixed. Inbound times follow the existing reverse-direction rules. |
| R4 | Already-published trips retain their IDs, stop occurrences, scheduled times and disruption state. Staff can see when a saved edit takes effect. Passenger views identify the dated trip being shown. Effective edits are observable after a fresh read without a service restart or reseed. |
| R5 | Newly generated cancellation notifications include the actual passenger-facing line code or name, service date, departure time and cancellation reason when supplied. Messages distinguish two lines cancelled at the same time. Older events remain consumable and deduplication is preserved. |
| R6 | Regression tests and a reproducible local Staff-to-passenger walkthrough cover R1–R5. Evidence identifies the revision, effective dates, fixtures, expected and actual results, and any limitations. |

Project requirements: FR2–FR5 for network consultation and trip tracking,
FR7/FR9/FR20 for cancellations and passenger notifications, and NFR8 for
verification.

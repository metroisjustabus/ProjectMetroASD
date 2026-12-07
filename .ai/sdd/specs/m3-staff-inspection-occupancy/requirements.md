# Requirements and Acceptance Criteria

| ID | Requirement | Acceptance criteria |
|---|---|---|
| S18-01 · MI-05 | Restrict the area to authorised Staff | STAFF can enter through a Staff-only navigation link or a direct URL. Missing, expired or PASSENGER sessions cannot retrieve inspection data. Ticketing enforces STAFF access to validation history. |
| S18-02 · FR14 | Inspect ticket usage and history | Show a ticket's validations newest first, with trip, local time and outcome. Distinguish ACCEPTED, REJECTED and DUPLICATE in text. |
| S18-03 · FR14 | Inspect validations for the selected trip | Show “Accepted validations for this trip” using ACCEPTED records for the selected dated trip. Keep ACCEPTED, REJECTED and DUPLICATE in its history. |
| S18-04 · FR15, AM-02, AM-06 | Show current occupancy and maximum capacity | Display the counts returned by the service for the selected dated trip. Refresh every five seconds while the selected trip’s occupancy panel is open. A new reading appears without reselecting the trip. Explain that occupancy is estimated from accepted validations and manual adjustments. |
| S18-05 | Support ticket and trip filters | Require an identifier before searching. Changing or clearing a filter clears the previous result. A late response for trip A never appears under trip B. |
| S18-06 | Distinguish loading, empty and zero states | Show an explicit message for empty history and missing occupancy data. Show zero passengers and the maximum when the service supplies a valid zero reading. |
| S18-07 · NFR1/2 | Handle access and service errors | A 401 prompts sign-in and a 403 shows access denied. Network errors, timeouts and 5xx responses allow a retry. Each panel can show its valid results when the other panel has a service failure. |
| S18-08 · MI-09, NFR8 | Meet presentation and verification requirements | Use English UI text, display times in Europe/Lisbon and identify statuses in text. Web lint, tests and build pass. |

Record the linked PR, validation results and the actual Task 18 status update in the Task Plan.

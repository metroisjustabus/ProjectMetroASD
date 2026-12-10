# Requirements

| ID | Requirement | Source |
|---|---|---|
| SD-01 | Only a staff session sees the page; the server still checks role and CSRF on every write (a passenger or guest gets the existing access message). | FR1, AGENTS.md §6 |
| SD-02 | Staff chooses line and date (default today, Lisbon) and a trip from the list (departure, direction, status as text). | FR4, FR5 |
| SD-03 | The trip view lists the occurrences (stop, planned, estimated, service effect) and the disruption history (type, status, description, start/end). | FR6, MI-04 |
| SD-04 | Actions by state: NORMAL/DELAYED → Delay, Cancel, Divert; active cancellation/diversion → Resolve (resume possible / keep outcome); resolved with resume possible → Resume (first stop still to serve + total delay). | spec 012, spec 019 |
| SD-05 | Delay: first affected occurrence + total minutes (≥ 0) + description. Cancel: first affected occurrence + description. Divert: destination line (other lines), omitted occurrences (checkboxes from the affected segment) + description. | FR6–FR8 |
| SD-06 | After each action the view reloads the trip and shows a text confirmation; errors show the Core message (400/409) or "Core unavailable"; buttons are disabled while sending. | NFR2, design |
| SD-07 | Follows `design/` (tokens, buttons, cards); states always carry text. | AGENTS.md §9.6 |
| SD-08 | Tests: guard, trip selection, each action sends the right request, errors, reload after success. | NFR8 |
| SD-09 | While a change is being saved, and until the new state is read, the other actions are disabled; the line, date and trip selectors are disabled while it is being saved. | Review of PR #101, NFR3 |

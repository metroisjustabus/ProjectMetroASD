# Plan

1. Shared components in `web/src/components/pickers/`: `Select`, `DatePicker`, `TimePicker`,
   `StopPicker` (line → stop). Plain React, no new dependency (AGENTS.md §2).
2. Replace every native picker listed in `idea.md`.
3. Tests (Vitest + Testing Library) for each component and for the screens that use them.
4. Chrome check on the local stack (desktop and phone width), screenshots, AI log, PR to develop.

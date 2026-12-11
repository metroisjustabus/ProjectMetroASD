# Tasks

## Task Checklist

- [x] **T1 - Select + usePopover** (PK-01) with tests.
- [x] **T2 - DatePicker** (PK-02) with tests.
- [x] **T3 - TimePicker** (PK-03) with tests.
- [x] **T4 - StopPicker** (PK-04) with tests (L4 disabled, stops of the chosen line, retry).
- [x] **T5 - Screens** (PK-05): TripFinder, NetworkPage, StaffInspection; screen tests updated.
- [x] **T6 - Checks** (PK-06): lint, tests, build; Chrome 1280 px and 390 px with screenshots.
- [x] **T7 - Docs and AI log**, PR to develop.

## Evidence (2026-12-09)

- T1–T4: `web/src/components/pickers/` (`Select`, `DatePicker`, `TimePicker`, `StopPicker`,
  `usePopover`, `useNetworkLines`, `dates.js`, `pickers.css`); 10 tests in `pickers.test.jsx`
  (mouse, keyboard, disabled option with its reason, Escape/outside click, calendar Monday first +
  today in text + PageDown/arrows + min, time columns + Any time, line → stops in route order, L4
  disabled and its stops never requested, line change clears the stop, load failure + Try again).
- T5: TripFinder, NetworkPage and StaffInspection use the components; no native `<select>`,
  `type="date"` or `type="time"` left in `web/src`. Screen tests use `src/test/pickers.js`.
- T6: `npm run lint`, `npm test` (119 passed), `npm run build` green. Chrome on the local stack at
  1280 px and 390 px: L4 listed as "Under construction" and not selectable, Red Line → 32 stops,
  calendar and keyboard date change, 18:30 chosen, search runs. Screenshots
  `convo_log_files/2026-12-09/LOG-077-*.png`.
- Note: the Alerts page of #102 still has native selects; it moves to `Select` after #102 and this
  PR are merged (follow-up).

## Completion Criteria

All PK requirements met, checks green, PR open to develop with "Issue/requirement" tags.

## Approval

Approved by João Canais on 2026-12-09. Issue #113.

## Ajuste visual (2026-12-11)

- PK-01: o seletor partilhado suporta opcionalmente uma pesquisa num popover com altura limitada, para as listas longas de viagens Staff (SV-02). O seletor original mantém-se nos restantes ecrãs. Testes de filtragem, teclado, referências de viagens repetidas e testes anteriores passaram.

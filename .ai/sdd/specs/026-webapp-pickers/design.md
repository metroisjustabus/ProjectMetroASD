# Design

## Components (`web/src/components/pickers/`)

| File | Exports | Notes |
|---|---|---|
| `Select.jsx` | `Select({ id, label, value, options, placeholder, onChange, disabled })` | `options`: `{ value, label, disabled?, note?, render? }`; button `aria-haspopup="listbox"`, list `role="listbox"`, `aria-activedescendant` |
| `DatePicker.jsx` | `DatePicker({ id, label, value, min, max, onChange })` | grid `role="grid"`, days `role="gridcell"` buttons; dates handled as `YYYY-MM-DD` strings at 12:00 UTC (no time-zone drift) |
| `TimePicker.jsx` | `TimePicker({ id, label, value, onChange })` | two listboxes (hours, minutes) + Clear |
| `StopPicker.jsx` | `StopPicker({ id, label, lines, value, otherStopId, onChange })` | `Select` of lines → `Select` of the line's stops; caches stops per line |
| `usePopover.js` | open/close, outside click, Escape, focus return | shared |
| `pickers.css` | styles with the existing App.css variables (`--k`, `--y`, `--rule`, `--paper`, `--muted`) | popover over content, full width under 480 px |

## Screens

- `TripFinder.jsx`: `StopField` → `StopPicker` (lines from `listLines`, stops per line from
  `listLineStops`); date → `DatePicker`; time → `TimePicker`. The submitted search, swap and
  default route stay as they are (they use stop ids).
- `NetworkPage.jsx`: service date `<select>` → `Select` (same options).
- `StaffInspection.jsx`: both `<select>` → `Select`.

## Decisions

- D1: no library (AGENTS.md §2: no new dependency without need); ~400 lines of components.
- D2: "Under construction" in English (MI-09 team decision: the app is in English).
- D3: a stop served by several lines appears under each of them; the value is still the stop id.

# Requirements

## Traceability

GitHub issue: #113

FR2, FR3, FR5 (consultation), FR14 (staff inspection), MI-09 (English, Europe/Lisbon), NFR8;
AGENTS.md §9.6 (design), `docs/seed/01-rede-paragens-linhas.md` (L4 `is_active = false`).

### PK-01 - Select
- A button shows the chosen option (or a placeholder); it opens a list styled with `design/` tokens
  (white surface, 1.5 px `#E6E3EC` border, 12 px corners, Parkinsans 500, navy text, yellow for the
  chosen option, never colour alone).
- Accessible as an ARIA listbox: the button has the field label; Arrow up/down, Home/End move;
  Enter/Space choose; Escape closes and returns focus; typing a letter jumps to an option; clicking
  outside closes.
- Disabled options are shown, cannot be chosen, and carry text that says why (e.g. "Under
  construction").
- Same values as the native element (`value` string, `onChange(value)`).

### PK-02 - DatePicker
- A button shows the date as "Wed, 9 Dec 2026"; it opens a month calendar (Monday first, English
  names, "today" from Europe/Lisbon marked with text), with previous/next month.
- Keyboard: arrows move a day/week, PageUp/PageDown a month, Enter chooses, Escape closes.
- Value `YYYY-MM-DD` as the native input; optional `min` / `max` disable days outside.

### PK-03 - TimePicker
- A button shows `HH:MM` (24 h, as in Portugal) or "Any time"; it opens hour (00–23) and minute
  (00–55, step 5) columns; "Clear" returns to no time.
- Keyboard as in PK-01 within each column. Value `HH:MM` or `""`.

### PK-04 - Stop picker: line first, then stop
- In the trip finder, From and To each ask first for a line, then list only the stops of that line
  (`GET /api/lines/{id}/stops`), in route order.
- Inactive lines (`is_active = false`, today L4 "Linha do Hospital") are listed but disabled with
  the text "Under construction"; they cannot be chosen.
- Lines show their symbol/colour (line colours only on lines, AGENTS.md §9.6).
- The default route (Coimbra-B → Lousã - Estação), the swap button, and stops already chosen keep
  working: a chosen stop shows its line; the stop picked on the other side stays disabled.
- If the stops of a line cannot be loaded, the field says so and offers "Try again" (NFR1).

### PK-05 - Every native picker replaced
- The fields in `idea.md` use PK-01…PK-04; no `<select>`, `type="date"` or `type="time"` remains in
  `web/src` outside tests.

### PK-06 - Tests and checks
- Unit tests per component (open, keyboard, choose, disabled, Escape) and screen tests updated.
- `npm run lint`, `npm test`, `npm run build` green; Chrome check at 1280 px and 390 px.

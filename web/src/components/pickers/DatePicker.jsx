// Spec 026 (PK-02): month calendar in place of <input type="date">. Values are "YYYY-MM-DD" like the
// native input; days are computed at 12:00 UTC so no time zone can move them. "Today" is the
// Europe/Lisbon date (MI-09) and is marked with text, not only colour.
import { useEffect, useRef, useState } from "react";
import { lisbonServiceDate } from "../../format.js";
import { addDays, addMonths, formatDateButton, toDate, toIso } from "./dates.js";
import usePopover from "./usePopover.js";
import "./pickers.css";

const WEEKDAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
const monthLabel = new Intl.DateTimeFormat("en-GB", { timeZone: "UTC", month: "long", year: "numeric" });
const dayLabel = new Intl.DateTimeFormat("en-GB", { timeZone: "UTC", weekday: "long", day: "numeric", month: "long", year: "numeric" });

// Days shown for the month of `iso`: whole weeks, Monday first.
function monthGrid(iso) {
  const first = toDate(`${iso.slice(0, 7)}-01`);
  const offset = (first.getUTCDay() + 6) % 7;
  const start = addDays(toIso(first), -offset);
  const weeks = [];
  for (let w = 0; w < 6; w++) {
    const week = Array.from({ length: 7 }, (_, d) => addDays(start, w * 7 + d));
    if (w > 0 && week[0].slice(0, 7) !== iso.slice(0, 7)) break;
    weeks.push(week);
  }
  return weeks;
}

export default function DatePicker({ id, label, value, min, max, onChange, placeholder = "Choose a date" }) {
  const { open, setOpen, close, root, button } = usePopover();
  const today = lisbonServiceDate();
  const [focus, setFocus] = useState(value || today);
  const grid = useRef(null);
  const outOfRange = (iso) => (min && iso < min) || (max && iso > max);

  useEffect(() => {
    if (open) grid.current?.querySelector(`[data-date="${focus}"]`)?.focus();
  }, [open, focus]);

  function choose(iso) {
    if (outOfRange(iso)) return;
    close();
    if (iso !== value) onChange(iso);
  }

  function onKey(event) {
    const moves = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 };
    if (moves[event.key]) setFocus((f) => addDays(f, moves[event.key]));
    else if (event.key === "PageUp") setFocus((f) => addMonths(f, -1));
    else if (event.key === "PageDown") setFocus((f) => addMonths(f, 1));
    else if (event.key === "Escape") close();
    else return;
    event.preventDefault();
  }

  const labelId = `${id}-label`;
  return (
    <div className="pk" ref={root}>
      {label && <span id={labelId} className="pk-label">{label}</span>}
      <button
        id={id}
        ref={button}
        type="button"
        className="field-input pk-button"
        aria-haspopup="dialog"
        aria-expanded={open}
        aria-labelledby={label ? `${labelId} ${id}` : undefined}
        data-value={value}
        onClick={() => {
          if (open) return close();
          setFocus(value || today);
          setOpen(true);
        }}
      >
        <span className={value ? "pk-value" : "pk-value pk-placeholder"}>{value ? formatDateButton(value) : placeholder}</span>
        <span className="pk-caret" aria-hidden="true">▾</span>
      </button>
      {open && (
        <div className="pk-pop pk-calendar" role="dialog" aria-label={`${label ?? "Date"}: calendar`} onKeyDown={onKey}>
          <div className="pk-cal-head">
            <button type="button" className="pk-nav" aria-label="Previous month" onClick={() => setFocus((f) => addMonths(f, -1))}>‹</button>
            <span aria-live="polite">{monthLabel.format(toDate(focus))}</span>
            <button type="button" className="pk-nav" aria-label="Next month" onClick={() => setFocus((f) => addMonths(f, 1))}>›</button>
          </div>
          <table role="grid" ref={grid} className="pk-grid">
            <thead>
              <tr>{WEEKDAYS.map((d) => <th key={d} scope="col" abbr={d}>{d.slice(0, 2)}</th>)}</tr>
            </thead>
            <tbody>
              {monthGrid(focus).map((week) => (
                <tr key={week[0]}>
                  {week.map((iso) => {
                    const other = iso.slice(0, 7) !== focus.slice(0, 7);
                    const classes = ["pk-day", other && "is-other", iso === value && "is-selected", iso === today && "is-today"].filter(Boolean).join(" ");
                    return (
                      <td key={iso} role="gridcell" aria-selected={iso === value}>
                        <button
                          type="button"
                          data-date={iso}
                          className={classes}
                          tabIndex={iso === focus ? 0 : -1}
                          disabled={Boolean(outOfRange(iso))}
                          aria-label={`${dayLabel.format(toDate(iso))}${iso === today ? ", today" : ""}`}
                          aria-current={iso === today ? "date" : undefined}
                          onClick={() => choose(iso)}
                        >
                          {Number(iso.slice(8))}
                        </button>
                      </td>
                    );
                  })}
                </tr>
              ))}
            </tbody>
          </table>
          <div className="pk-cal-foot">
            <button type="button" className="pk-link" disabled={Boolean(outOfRange(today))} onClick={() => choose(today)}>Today</button>
          </div>
        </div>
      )}
    </div>
  );
}

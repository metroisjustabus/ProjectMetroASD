// Spec 026 (PK-03): time of day in place of <input type="time">. 24 h "HH:MM" (as in Portugal),
// minutes in steps of 5; "" means "Any time". Hours and minutes are two keyboard listboxes.
import { useEffect, useRef } from "react";
import usePopover from "./usePopover.js";
import "./pickers.css";

const HOURS = Array.from({ length: 24 }, (_, h) => String(h).padStart(2, "0"));
const MINUTES = Array.from({ length: 12 }, (_, m) => String(m * 5).padStart(2, "0"));

function Column({ id, label, items, value, onPick, autoFocus }) {
  const ref = useRef(null);
  useEffect(() => {
    const target = ref.current?.querySelector('[aria-selected="true"]') ?? ref.current?.firstElementChild;
    target?.scrollIntoView?.({ block: "center" });
    if (autoFocus) ref.current?.focus();
  }, [autoFocus]);
  const index = Math.max(0, items.indexOf(value));
  function onKey(event) {
    const step = { ArrowDown: 1, ArrowUp: -1 }[event.key];
    if (step) {
      event.preventDefault();
      onPick(items[(index + step + items.length) % items.length], false);
    } else if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onPick(items[index], true);
    }
  }
  return (
    <ul id={id} ref={ref} role="listbox" tabIndex={0} aria-label={label} className="pk-col"
      aria-activedescendant={`${id}-${items[index]}`} onKeyDown={onKey}>
      {items.map((item) => (
        <li key={item} id={`${id}-${item}`} role="option" data-value={item} aria-selected={item === value}
          className={`pk-opt${item === value ? " is-active" : ""}`} onClick={() => onPick(item, true)}>
          {item}
        </li>
      ))}
    </ul>
  );
}

export default function TimePicker({ id, label, value, onChange, emptyLabel = "Any time" }) {
  const { open, setOpen, close, root, button } = usePopover();
  const [hour, minute] = value ? value.split(":") : ["", ""];
  // Minutes off the 5-minute grid (e.g. the current clock, 09:32) are shown as they are.
  const minutes = minute && !MINUTES.includes(minute) ? [...MINUTES, minute].sort() : MINUTES;

  const labelId = `${id}-label`;
  return (
    <div className="pk" ref={root}>
      {label && <span id={labelId} className="pk-label">{label}</span>}
      <button id={id} ref={button} type="button" className="field-input pk-button" aria-haspopup="dialog" aria-expanded={open}
        aria-labelledby={label ? `${labelId} ${id}` : undefined} data-value={value}
        onClick={() => (open ? close() : setOpen(true))}>
        <span className={value ? "pk-value" : "pk-value pk-placeholder"}>{value || emptyLabel}</span>
        <span className="pk-caret" aria-hidden="true">▾</span>
      </button>
      {open && (
        <div className="pk-pop pk-time" role="dialog" aria-label={`${label ?? "Time"}: hours and minutes`}
          onKeyDown={(event) => event.key === "Escape" && (event.preventDefault(), close())}>
          <div className="pk-time-cols">
            <Column id={`${id}-hours`} label="Hours" items={HOURS} value={hour} autoFocus
              onPick={(h) => onChange(`${h}:${minute || "00"}`)} />
            <Column id={`${id}-minutes`} label="Minutes" items={minutes} value={minute}
              onPick={(m, done) => {
                onChange(`${hour || "00"}:${m}`);
                if (done) close();
              }} />
          </div>
          <div className="pk-cal-foot">
            <button type="button" className="pk-link" onClick={() => { onChange(""); close(); }}>{emptyLabel}</button>
            <button type="button" className="pk-link" onClick={() => close()}>Done</button>
          </div>
        </div>
      )}
    </div>
  );
}

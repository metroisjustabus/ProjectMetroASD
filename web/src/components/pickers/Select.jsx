// Spec 026 (PK-01): the WebApp dropdown, in place of the native <select>. A button shows the
// choice; the list is an ARIA listbox driven by the keyboard (arrows, Home/End, Enter/Space,
// Escape, first letter). Disabled options stay visible with a note saying why (e.g. "Under
// construction"); states are never colour alone (AGENTS.md §9.6).
import { useEffect, useRef, useState } from "react";
import usePopover from "./usePopover.js";
import "./pickers.css";

function nextEnabled(options, from, step) {
  for (let i = from + step; i >= 0 && i < options.length; i += step) {
    if (!options[i].disabled) return i;
  }
  return from;
}

export default function Select({ id, label, value, options, placeholder = "Choose…", onChange, disabled = false, className = "" }) {
  const { open, setOpen, close, root, button } = usePopover();
  const list = useRef(null);
  const selectedIndex = options.findIndex((o) => o.value === value);
  const [active, setActive] = useState(-1);
  const selected = options[selectedIndex];

  useEffect(() => {
    if (open) list.current?.focus();
  }, [open]);

  useEffect(() => {
    if (open && active >= 0) list.current?.querySelector(`[data-index="${active}"]`)?.scrollIntoView?.({ block: "nearest" });
  }, [open, active]);

  function openList() {
    const first = selectedIndex >= 0 ? selectedIndex : nextEnabled(options, -1, 1);
    setActive(first);
    setOpen(true);
  }

  function choose(index) {
    const option = options[index];
    if (!option || option.disabled) return;
    close();
    if (option.value !== value) onChange(option.value);
  }

  function onButtonKey(event) {
    if (["ArrowDown", "ArrowUp", "Enter", " "].includes(event.key)) {
      event.preventDefault();
      openList();
    }
  }

  function onListKey(event) {
    const keys = {
      ArrowDown: () => setActive((i) => nextEnabled(options, i, 1)),
      ArrowUp: () => setActive((i) => nextEnabled(options, i, -1)),
      Home: () => setActive(nextEnabled(options, -1, 1)),
      End: () => setActive(nextEnabled(options, options.length, -1)),
      Enter: () => choose(active),
      " ": () => choose(active),
      Escape: () => close(),
      Tab: () => close(false),
    };
    if (keys[event.key]) {
      if (event.key !== "Tab") event.preventDefault();
      keys[event.key]();
      return;
    }
    if (event.key.length === 1) {
      const letter = event.key.toLowerCase();
      const order = [...options.keys()].slice(active + 1).concat([...options.keys()].slice(0, active + 1));
      const match = order.find((i) => !options[i].disabled && String(options[i].label).toLowerCase().startsWith(letter));
      if (match !== undefined) setActive(match);
    }
  }

  const labelId = `${id}-label`;
  const listId = `${id}-list`;
  return (
    <div className={`pk ${className}`} ref={root}>
      {label && <span id={labelId} className="pk-label">{label}</span>}
      <button
        id={id}
        ref={button}
        type="button"
        className="field-input pk-button"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={open ? listId : undefined}
        aria-labelledby={label ? `${labelId} ${id}` : undefined}
        data-value={value}
        disabled={disabled}
        onClick={() => (open ? close() : openList())}
        onKeyDown={onButtonKey}
      >
        <span className={selected ? "pk-value" : "pk-value pk-placeholder"}>{selected ? (selected.render ?? selected.label) : placeholder}</span>
        <span className="pk-caret" aria-hidden="true">▾</span>
      </button>
      {open && (
        <ul
          id={listId}
          ref={list}
          role="listbox"
          tabIndex={-1}
          className="pk-pop pk-list"
          aria-labelledby={label ? labelId : undefined}
          aria-activedescendant={active >= 0 ? `${id}-opt-${active}` : undefined}
          onKeyDown={onListKey}
        >
          {options.map((option, index) => (
            <li
              key={option.value}
              id={`${id}-opt-${index}`}
              data-index={index}
              data-value={option.value}
              role="option"
              aria-selected={index === selectedIndex}
              aria-disabled={option.disabled || undefined}
              className={`pk-opt${index === active ? " is-active" : ""}`}
              onMouseEnter={() => !option.disabled && setActive(index)}
              onClick={() => choose(index)}
            >
              <span>{option.render ?? option.label}</span>
              {option.note && <span className="pk-note">{option.note}</span>}
              {index === selectedIndex && <span className="pk-check" aria-hidden="true">✓</span>}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

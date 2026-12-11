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

// Optional filter for long lists (e.g. staff trips). The original listbox remains
// available for direct keyboard and type-ahead selection.
function filterOptions(options, query) {
  const words = query.toLowerCase().trim().split(/\s+/).filter(Boolean);
  return options.filter(option => {
    const text = `${option.label} ${option.searchText ?? ""}`.toLowerCase();
    return words.every(word => text.includes(word));
  });
}

export default function Select({ id, label, value, options, placeholder = "Choose…", onChange, disabled = false, className = "", searchLabel }) {
  const { open, setOpen, close, root, button } = usePopover();
  const list = useRef(null);
  const search = useRef(null);
  const selected = options.find(o => o.value === value);
  const [query, setQuery] = useState("");
  const visibleOptions = searchLabel ? filterOptions(options, query) : options;
  const selectedIndex = visibleOptions.findIndex(o => o.value === value);
  const [active, setActive] = useState(-1);

  useEffect(() => {
    if (open) (searchLabel ? search.current : list.current)?.focus();
  }, [open, searchLabel]);

  useEffect(() => {
    if (open && active >= 0) list.current?.querySelector(`[data-index="${active}"]`)?.scrollIntoView?.({ block: "nearest" });
  }, [open, active, query]);

  function openList() {
    const index = options.findIndex(o => o.value === value);
    setQuery("");
    setActive(index >= 0 ? index : nextEnabled(options, -1, 1));
    setOpen(true);
  }

  function choose(index) {
    const option = visibleOptions[index];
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
    if (searchLabel && event.key === "Tab" && event.shiftKey) {
      event.preventDefault();
      search.current?.focus();
      return;
    }
    const keys = {
      ArrowDown: () => setActive((i) => nextEnabled(visibleOptions, i, 1)),
      ArrowUp: () => setActive((i) => nextEnabled(visibleOptions, i, -1)),
      Home: () => setActive(nextEnabled(visibleOptions, -1, 1)),
      End: () => setActive(nextEnabled(visibleOptions, visibleOptions.length, -1)),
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
      const order = [...visibleOptions.keys()].slice(active + 1).concat([...visibleOptions.keys()].slice(0, active + 1));
      const match = order.find((i) => !visibleOptions[i].disabled && String(visibleOptions[i].label).toLowerCase().startsWith(letter));
      if (match !== undefined) setActive(match);
    }
  }

  function onSearchKey(event) {
    if (event.key === "Escape") {
      event.preventDefault();
      close();
    } else if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      list.current?.focus();
    } else if (event.key === "Enter") {
      event.preventDefault();
      choose(active);
    }
  }

  const labelId = `${id}-label`;
  const listId = `${id}-list`;
  const popId = `${id}-pop`;
  const listbox = (
    <ul
      id={listId}
      ref={list}
      role="listbox"
      tabIndex={searchLabel ? 0 : -1}
      className={searchLabel ? "pk-list pk-filtered-list" : "pk-pop pk-list"}
      aria-labelledby={label ? labelId : undefined}
      aria-activedescendant={active >= 0 && active < visibleOptions.length ? `${id}-opt-${active}` : undefined}
      onKeyDown={onListKey}
    >
      {visibleOptions.map((option, index) => (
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
  );

  return (
    <div className={`pk ${className}`} ref={root}>
      {label && <span id={labelId} className="pk-label">{label}</span>}
      <button
        id={id}
        ref={button}
        type="button"
        className="field-input pk-button"
        aria-haspopup={searchLabel ? "dialog" : "listbox"}
        aria-expanded={open}
        aria-controls={open ? (searchLabel ? popId : listId) : undefined}
        aria-labelledby={label ? `${labelId} ${id}` : undefined}
        data-value={value}
        disabled={disabled}
        onClick={() => (open ? close() : openList())}
        onKeyDown={onButtonKey}
      >
        <span className={selected ? "pk-value" : "pk-value pk-placeholder"}>{selected ? (selected.render ?? selected.label) : placeholder}</span>
        <span className="pk-caret" aria-hidden="true">▾</span>
      </button>
      {open && (searchLabel ? (
        <div id={popId} role="dialog" aria-labelledby={label ? labelId : undefined} className="pk-pop pk-search-pop">
          <input ref={search} type="search" className="pk-filter" aria-label={searchLabel} placeholder={searchLabel}
            value={query} onChange={event => {
              const next = event.target.value;
              setQuery(next);
              setActive(nextEnabled(filterOptions(options, next), -1, 1));
            }} onKeyDown={onSearchKey} />
          {listbox}
          {!visibleOptions.length && <p className="pk-empty" role="status">No matching options.</p>}
        </div>
      ) : listbox)}
    </div>
  );
}

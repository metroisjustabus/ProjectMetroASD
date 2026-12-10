// Spec 026: test helpers for the WebApp pickers (they replace fireEvent.change on native fields).
import { fireEvent, screen } from "@testing-library/react";

// Option of a list by value (compared in JS: values such as "trip/2026-07-14" need no CSS escaping).
function optionIn(listId, value) {
  const list = document.getElementById(listId);
  return list ? [...list.querySelectorAll("[data-value]")].find((o) => o.dataset.value === value) : undefined;
}

function field(labelOrElement) {
  return typeof labelOrElement === "string" ? screen.getByLabelText(labelOrElement) : labelOrElement;
}

// pick chooses the option with this value in a Select (label text or the button element).
export function pick(labelOrElement, value) {
  const button = field(labelOrElement);
  if (button.getAttribute("aria-expanded") !== "true") fireEvent.click(button);
  const option = optionIn(`${button.id}-list`, value);
  if (!option) throw new Error(`no option ${value} in ${button.id}`);
  fireEvent.click(option);
}

// pickDate opens the calendar, moves month by month to the date and chooses it.
export function pickDate(labelOrElement, iso) {
  const button = field(labelOrElement);
  if (button.getAttribute("aria-expanded") !== "true") fireEvent.click(button);
  for (let i = 0; i < 48 && !document.querySelector(`[data-date="${iso}"]`); i++) {
    const shown = document.querySelector("[data-date]").dataset.date;
    fireEvent.click(screen.getByRole("button", { name: iso < shown ? "Previous month" : "Next month" }));
  }
  fireEvent.click(document.querySelector(`[data-date="${iso}"]`));
}

// pickTime sets "HH:MM" (on the 5-minute grid) or "" (Any time).
export function pickTime(labelOrElement, value) {
  const button = field(labelOrElement);
  if (button.getAttribute("aria-expanded") !== "true") fireEvent.click(button);
  if (!value) {
    fireEvent.click(screen.getByRole("button", { name: "Any time" }));
    return;
  }
  const [h, m] = value.split(":");
  fireEvent.click(optionIn(`${button.id}-hours`, h));
  fireEvent.click(optionIn(`${button.id}-minutes`, m));
}

// pickStop chooses the first line that has the stop, then the stop ("From", "To"...).
export function pickStop(label, stopId) {
  const lineButton = screen.getByLabelText(`${label} line`);
  fireEvent.click(lineButton);
  const lines = [...document.getElementById(`${lineButton.id}-list`).querySelectorAll('[role="option"]:not([aria-disabled])')].map((o) => o.dataset.value);
  if (lineButton.getAttribute("aria-expanded") === "true") fireEvent.click(lineButton);
  for (const line of lines) {
    pick(lineButton, line);
    const stopButton = screen.getByLabelText(`${label} stop`);
    fireEvent.click(stopButton);
    const option = optionIn(`${stopButton.id}-list`, stopId);
    if (option) {
      fireEvent.click(option);
      return;
    }
    fireEvent.click(stopButton);
  }
  throw new Error(`no line has stop ${stopId}`);
}


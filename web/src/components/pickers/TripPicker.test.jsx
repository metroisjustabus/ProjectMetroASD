import { fireEvent, render, screen, within } from "@testing-library/react";
import { useState } from "react";
import { expect, it, vi } from "vitest";
import TripPicker from "./TripPicker.jsx";

const trips = [
  { id: "abcdef01-1234-4321-aaaa-000000000001", departure_time: "10:00:00", direction: "INBOUND", status: "NORMAL" },
  { id: "abcdef02-1234-4321-aaaa-000000000002", departure_time: "10:00:00", direction: "INBOUND", status: "DELAYED" },
  { id: "abcdef03-1234-4321-aaaa-000000000003", departure_time: "09:30:00", direction: "OUTBOUND", status: "NORMAL" },
];

function ControlledPicker({ onChange }) {
  const [value, setValue] = useState("");
  return <TripPicker id="trip" value={value} trips={trips} onChange={id => { setValue(id); onChange(id); }} />;
}

it("shows chronological, readable trips, with references for coincident departures", () => {
  const onChange = vi.fn();
  render(<ControlledPicker onChange={onChange} />);
  fireEvent.click(screen.getByRole("button", { name: /Trip Choose/ }));
  const list = screen.getByRole("listbox", { name: "Trip" });
  const options = within(list).getAllByRole("option");
  expect(options[0]).toHaveTextContent(/09:30.*Outbound/);
  expect(options[1]).toHaveTextContent(/10:00.*Inbound.*abcdef01/);
  expect(options[2]).toHaveTextContent(/10:00.*Inbound.*abcdef02/);
  expect(list).not.toHaveTextContent(trips[0].id);
  fireEvent.click(options[2]);
  expect(onChange).toHaveBeenCalledWith(trips[1].id);
  expect(screen.getByRole("button", { name: /Trip 10:00.*Inbound/ })).toHaveAttribute("data-value", trips[1].id);
  fireEvent.click(screen.getByText(/Trip reference · abcdef02/));
  expect(screen.getByText(trips[1].id)).toBeVisible();
});

it("filters by time, direction or a complete ID, and supports keyboard selection without form submission", () => {
  const onChange = vi.fn();
  const onSubmit = vi.fn(event => event.preventDefault());
  render(<form onSubmit={onSubmit}><ControlledPicker onChange={onChange} /></form>);
  const button = screen.getByRole("button", { name: /Trip Choose/ });
  fireEvent.keyDown(button, { key: "ArrowDown" });
  const filter = screen.getByRole("searchbox", { name: "Filter by time, direction or ID" });
  expect(filter).toHaveFocus();
  fireEvent.change(filter, { target: { value: "0930 outbound" } });
  expect(screen.getAllByRole("option")).toHaveLength(1);
  expect(screen.getByRole("option")).toHaveTextContent(/09:30.*Outbound/);
  fireEvent.change(filter, { target: { value: "no such trip" } });
  expect(screen.getByRole("status")).toHaveTextContent("No matching options.");
  fireEvent.keyDown(filter, { key: "Enter" });
  expect(onChange).not.toHaveBeenCalled();
  fireEvent.change(filter, { target: { value: trips[0].id } });
  fireEvent.keyDown(filter, { key: "ArrowDown" });
  fireEvent.keyDown(screen.getByRole("listbox"), { key: "Enter" });
  expect(onChange).toHaveBeenCalledWith(trips[0].id);
  expect(onSubmit).not.toHaveBeenCalled();
  expect(button).toHaveFocus();
});

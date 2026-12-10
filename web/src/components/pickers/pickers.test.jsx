import { fireEvent, render, screen, within } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import DatePicker from "./DatePicker.jsx";
import Select from "./Select.jsx";
import StopPicker from "./StopPicker.jsx";
import TimePicker from "./TimePicker.jsx";
import useNetworkLines from "./useNetworkLines.js";

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

function Controlled({ Component, initial = "", onChange = () => {}, ...props }) {
  const [value, setValue] = useState(initial);
  return <Component {...props} value={value} onChange={(next) => { setValue(next); onChange(next); }} />;
}

const OPTIONS = [
  { value: "a", label: "Alpha" },
  { value: "b", label: "Bravo", disabled: true, note: "Under construction" },
  { value: "c", label: "Charlie" },
  { value: "d", label: "Delta" },
];

// Spec 026 PK-01.
describe("Select", () => {
  it("opens a listbox, chooses with the mouse and shows the choice", () => {
    const onChange = vi.fn();
    render(<Controlled Component={Select} id="s" label="Letter" options={OPTIONS} onChange={onChange} />);
    const button = screen.getByLabelText("Letter");
    expect(button).toHaveTextContent("Choose…");
    fireEvent.click(button);
    const list = screen.getByRole("listbox", { name: "Letter" });
    fireEvent.click(within(list).getByRole("option", { name: "Charlie" }));
    expect(onChange).toHaveBeenCalledWith("c");
    expect(screen.queryByRole("listbox")).toBeNull();
    expect(button).toHaveTextContent("Charlie");
    expect(button).toHaveFocus();
  });

  it("is driven by the keyboard and skips disabled options", () => {
    const onChange = vi.fn();
    render(<Controlled Component={Select} id="s" label="Letter" options={OPTIONS} onChange={onChange} />);
    fireEvent.keyDown(screen.getByLabelText("Letter"), { key: "ArrowDown" });
    const list = screen.getByRole("listbox");
    expect(list).toHaveFocus();
    expect(list).toHaveAttribute("aria-activedescendant", "s-opt-0");
    fireEvent.keyDown(list, { key: "ArrowDown" });
    expect(list).toHaveAttribute("aria-activedescendant", "s-opt-2");
    fireEvent.keyDown(list, { key: "End" });
    expect(list).toHaveAttribute("aria-activedescendant", "s-opt-3");
    fireEvent.keyDown(list, { key: "a" });
    expect(list).toHaveAttribute("aria-activedescendant", "s-opt-0");
    fireEvent.keyDown(list, { key: "Enter" });
    expect(onChange).toHaveBeenCalledWith("a");
  });

  it("shows why an option is disabled and never chooses it", () => {
    const onChange = vi.fn();
    render(<Controlled Component={Select} id="s" label="Letter" options={OPTIONS} onChange={onChange} />);
    fireEvent.click(screen.getByLabelText("Letter"));
    const bravo = screen.getByRole("option", { name: /Bravo/ });
    expect(bravo).toHaveAttribute("aria-disabled", "true");
    expect(bravo).toHaveTextContent("Under construction");
    fireEvent.click(bravo);
    expect(onChange).not.toHaveBeenCalled();
    expect(screen.getByRole("listbox")).toBeInTheDocument();
  });

  it("closes with Escape and with a click outside", () => {
    render(<><Controlled Component={Select} id="s" label="Letter" options={OPTIONS} /><p>outside</p></>);
    const button = screen.getByLabelText("Letter");
    fireEvent.click(button);
    fireEvent.keyDown(screen.getByRole("listbox"), { key: "Escape" });
    expect(screen.queryByRole("listbox")).toBeNull();
    expect(button).toHaveFocus();
    fireEvent.click(button);
    fireEvent.mouseDown(screen.getByText("outside"));
    expect(screen.queryByRole("listbox")).toBeNull();
  });
});

// Spec 026 PK-02.
describe("DatePicker", () => {
  it("shows the month with Monday first, marks today in text and chooses a day", () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-09T23:30:00Z")); // still 9 December in Lisbon
    const onChange = vi.fn();
    render(<Controlled Component={DatePicker} id="d" label="Date" initial="2026-12-09" onChange={onChange} />);
    const button = screen.getByLabelText("Date");
    expect(button).toHaveTextContent("Wed, 9 Dec 2026");
    fireEvent.click(button);
    const dialog = screen.getByRole("dialog", { name: "Date: calendar" });
    expect(within(dialog).getByText("December 2026")).toBeInTheDocument();
    expect(within(dialog).getAllByRole("columnheader")[0]).toHaveTextContent("Mo");
    expect(within(dialog).getByRole("button", { name: "Wednesday, 9 December 2026, today" })).toHaveFocus();
    fireEvent.click(within(dialog).getByRole("button", { name: "Next month" }));
    expect(within(dialog).getByText("January 2027")).toBeInTheDocument();
    fireEvent.click(within(dialog).getByRole("button", { name: "Saturday, 2 January 2027" }));
    expect(onChange).toHaveBeenCalledWith("2027-01-02");
    expect(button).toHaveTextContent("Sat, 2 Jan 2027");
  });

  it("moves with the arrow keys and PageDown, chooses with Enter, and respects min", () => {
    const onChange = vi.fn();
    render(<Controlled Component={DatePicker} id="d" label="Date" initial="2026-01-31" min="2026-01-30" onChange={onChange} />);
    fireEvent.click(screen.getByLabelText("Date"));
    const dialog = screen.getByRole("dialog");
    expect(within(dialog).getByRole("button", { name: /Thursday, 29 January 2026/ })).toBeDisabled();
    fireEvent.keyDown(dialog, { key: "PageDown" });
    expect(screen.getByRole("button", { name: "Saturday, 28 February 2026" })).toHaveFocus(); // 31 Jan → end of Feb
    fireEvent.keyDown(dialog, { key: "ArrowRight" });
    expect(screen.getByRole("button", { name: "Sunday, 1 March 2026" })).toHaveFocus();
    fireEvent.keyDown(dialog, { key: "ArrowUp" });
    const day = screen.getByRole("button", { name: "Sunday, 22 February 2026" });
    expect(day).toHaveFocus();
    fireEvent.click(day);
    expect(onChange).toHaveBeenCalledWith("2026-02-22");
  });
});

// Spec 026 PK-03.
describe("TimePicker", () => {
  it("chooses hours and minutes, and Any time clears", () => {
    const onChange = vi.fn();
    render(<Controlled Component={TimePicker} id="t" label="Leave at" initial="09:32" onChange={onChange} />);
    const button = screen.getByLabelText("Leave at");
    expect(button).toHaveTextContent("09:32");
    fireEvent.click(button);
    const hours = screen.getByRole("listbox", { name: "Hours" });
    expect(hours).toHaveFocus();
    fireEvent.keyDown(hours, { key: "ArrowDown" });
    expect(onChange).toHaveBeenLastCalledWith("10:32");
    fireEvent.click(within(screen.getByRole("listbox", { name: "Minutes" })).getByRole("option", { name: "45" }));
    expect(onChange).toHaveBeenLastCalledWith("10:45");
    expect(screen.queryByRole("dialog")).toBeNull();
    fireEvent.click(button);
    fireEvent.click(screen.getByRole("button", { name: "Any time" }));
    expect(onChange).toHaveBeenLastCalledWith("");
    expect(button).toHaveTextContent("Any time");
  });
});

// Spec 026 PK-04.
describe("StopPicker", () => {
  const lines = [
    { id: "l2", code: "L2", name: "Linha Vermelha", is_active: true },
    { id: "l1", code: "L1", name: "Linha Azul", is_active: true },
    { id: "l4", code: "L4", name: "Linha do Hospital", is_active: false },
  ];
  const lineStops = {
    l1: [{ id: "se", name: "Serpins", sequence_order: 3 }, { id: "cb", name: "Coimbra-B", sequence_order: 1 }, { id: "ae", name: "Aeminium", sequence_order: 2 }],
    l2: [{ id: "re", name: "República", sequence_order: 1 }, { id: "ae", name: "Aeminium", sequence_order: 2 }],
  };

  function stub({ fail = 0 } = {}) {
    let failures = fail;
    const fetch = vi.fn(async (url) => {
      if (url === "/api/lines") {
        if (failures-- > 0) return new Response(null, { status: 503 });
        return Response.json(lines);
      }
      const match = /^\/api\/lines\/(\w+)\/stops$/.exec(url);
      if (match && lineStops[match[1]]) return Response.json(lineStops[match[1]]);
      return new Response(null, { status: 404 });
    });
    vi.stubGlobal("fetch", fetch);
    return fetch;
  }

  function Field({ initial = "", other = "", onChange = () => {} }) {
    const network = useNetworkLines();
    const [value, setValue] = useState(initial);
    return <StopPicker id="from" label="From" network={network} value={value} otherStopId={other}
      onChange={(next) => { setValue(next); onChange(next); }} />;
  }

  it("asks for the line first, then lists only its stops in route order", async () => {
    const fetch = stub();
    const onChange = vi.fn();
    render(<Field other="ae" onChange={onChange} />);
    const lineButton = await screen.findByLabelText("From line");
    expect(screen.getByLabelText("From stop")).toBeDisabled();
    expect(screen.getByLabelText("From stop")).toHaveTextContent("Choose a line first");
    fireEvent.click(lineButton);
    const options = within(screen.getByRole("listbox", { name: "From line" })).getAllByRole("option");
    expect(options.map((o) => o.textContent)).toEqual(["L1 Blue Line", "L2 Red Line", "L4 Hospital LineUnder construction"]);
    // L4 is under construction: listed, not available, no stops requested for it.
    expect(options[2]).toHaveAttribute("aria-disabled", "true");
    fireEvent.click(options[2]);
    expect(screen.getByLabelText("From stop")).toBeDisabled();
    expect(fetch).not.toHaveBeenCalledWith("/api/lines/l4/stops", expect.anything());
    fireEvent.click(options[0]);
    fireEvent.click(screen.getByLabelText("From stop"));
    const stops = within(screen.getByRole("listbox", { name: "From stop" })).getAllByRole("option");
    expect(stops.map((o) => o.textContent)).toEqual(["Coimbra-B", "AeminiumAlready chosen", "Serpins"]);
    expect(stops[1]).toHaveAttribute("aria-disabled", "true");
    fireEvent.click(stops[2]);
    expect(onChange).toHaveBeenCalledWith("se");
  });

  it("shows the line of a stop chosen before and clears the stop when the line changes", async () => {
    stub();
    const onChange = vi.fn();
    render(<Field initial="cb" onChange={onChange} />);
    expect(await screen.findByLabelText("From line")).toHaveTextContent("Blue Line");
    expect(screen.getByLabelText("From stop")).toHaveTextContent("Coimbra-B");
    fireEvent.click(screen.getByLabelText("From line"));
    fireEvent.click(screen.getByRole("option", { name: /Red Line/ }));
    expect(onChange).toHaveBeenCalledWith("");
    expect(screen.getByLabelText("From stop")).toHaveTextContent("Choose a stop");
  });

  it("says when the lines cannot be loaded and tries again (NFR1)", async () => {
    stub({ fail: 1 });
    render(<Field />);
    expect(await screen.findByRole("alert")).toHaveTextContent("From: could not load the lines.");
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByLabelText("From line")).toBeInTheDocument();
  });
});

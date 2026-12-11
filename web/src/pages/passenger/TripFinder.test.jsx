import { fireEvent, render, screen, within } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import TripFinder from "./TripFinder.jsx";
import { pickDate, pickTime } from "../../test/pickers.js";

// Spec 017 (SH-15): the planner opens on the design's route and lists the next trips at once.
const stops = [
  { id: "cb", name: "Coimbra-B" }, { id: "le", name: "Lousã - Estação" },
  { id: "se", name: "Serpins" }, { id: "ae", name: "Aeminium" },
];
const departures = ["06:30", "07:00", "07:30", "08:00", "08:30", "09:00"].map((time, i) => ({
  id: `occ-${i}`, trip_instance_id: `trip-${i}`, line_code: "L1", scheduled_departure: `2026-12-09T${time}:00Z`,
}));
const tripStops = (id, start) => ({
  trip_instance_id: id, status: id === "trip-3" ? "CANCELLED" : "NORMAL",
  stops: [
    { id: `occ-${id.at(-1)}`, stop_id: "cb", scheduled_arrival: start },
    { id: `${id}-le`, stop_id: "le", scheduled_arrival: new Date(Date.parse(start) + 68 * 60000).toISOString() },
    { id: `${id}-se`, stop_id: "se", scheduled_arrival: new Date(Date.parse(start) + 77 * 60000).toISOString() },
  ].map((stop) => ({ ...stop, status: "SERVED", service_effect: id === "trip-3" ? "CANCELLED" : undefined })),
});

function stub(changeTrip = (trip) => trip, occupancy = {}) {
  const fetch = vi.fn(async (url) => {
    if (url === "/api/stops") return Response.json(stops);
    const reading = /^\/ticketing\/api\/occupancy\/(trip-\d)$/.exec(url);
    if (reading) {
      const value = occupancy[reading[1]];
      if (value === "down") return new Response("unavailable", { status: 503 });
      if (!value) return new Response(null, { status: 404 });
      return Response.json({ trip_instance_id: reading[1], current_occupancy: value[0], max_capacity: 80, status: value[1] });
    }
    // Spec 026: lines for the stop picker (L4 under construction).
    if (url === "/api/lines") {
      return Response.json([{ id: "l1", code: "L1", name: "Linha Azul", is_active: true }, { id: "l4", code: "L4", name: "Linha do Hospital", is_active: false }]);
    }
    if (url === "/api/lines/l1/stops") return Response.json(stops.map((stop, i) => ({ ...stop, sequence_order: i + 1 })));
    const timetable = /^\/api\/stops\/(\w+)\/schedules\?(.*)$/.exec(url);
    if (timetable) {
      const date = new URLSearchParams(timetable[2]).get("date");
      return Response.json({ stop_id: timetable[1], service_date: date, available_dates: [date], is_demo: false,
        schedules: date === "2026-12-09" ? departures : [] });
    }
    const trip = /^\/api\/trips\/(trip-\d)\/stop-schedules$/.exec(url);
    if (trip) return Response.json(changeTrip(tripStops(trip[1], departures[Number(trip[1].at(-1))].scheduled_departure)));
    return new Response(null, { status: 404 });
  });
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

function Planner({ date, time = "", onOpenTrip = () => {} }) {
  const [query, setQuery] = useState({ originId: "", destinationId: "", date, time, submitted: null });
  return <TripFinder query={query} onQueryChange={setQuery} onOpenTrip={onOpenTrip} />;
}

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe("Trip planner (SH-15)", () => {
  it("starts on Coimbra-B → Lousã - Estação and shows the next trips with arrival and duration", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-09T07:10:00Z"));
    stub();
    const onOpenTrip = vi.fn();
    render(<Planner date="2026-12-09" onOpenTrip={onOpenTrip} />);

    const list = await screen.findByRole("list", { name: "Direct departures" });
    expect(await screen.findByLabelText("From stop")).toHaveTextContent("Coimbra-B");
    expect(await screen.findByLabelText("To stop")).toHaveTextContent("Lousã - Estação");
    expect(screen.getByText("Next departures")).toBeVisible();
    // 06:30 and 07:00 have left; the next three are listed first.
    const options = within(list).getAllByRole("button");
    expect(options).toHaveLength(3);
    expect(await within(options[0]).findByText("07:30 → 08:38")).toBeVisible();
    expect(options[0]).toHaveTextContent("Blue Line · towards Serpins");
    expect(options[0]).toHaveTextContent("68 min");
    expect(await within(options[1]).findByText(/Cancelled/)).toBeVisible();
    expect(options[1]).toHaveTextContent("Route unavailable");
    expect(options[1]).not.toHaveTextContent("68 min");

    fireEvent.click(screen.getByRole("button", { name: "Show more (1 left)" }));
    expect(within(list).getAllByRole("button")).toHaveLength(4);
    fireEvent.click(options[2]);
    expect(onOpenTrip).toHaveBeenCalledWith("trip-4");
  });

  it.each([
    { omitted: ["cb"], warning: "Origin stop not served" },
    { omitted: ["le"], warning: "Destination stop not served" },
    { omitted: ["cb", "le"], warning: "Origin stop not served · Destination stop not served" },
  ])("marks a diversion omitting $omitted as unavailable while keeping tracking accessible (FR8, AM-11)", async ({ omitted, warning }) => {
    stub((trip) => ({ ...trip, status: "DIVERTED", stops: trip.stops.map((stop) => ({
      ...stop, service_effect: omitted.includes(stop.stop_id) ? "NOT_SERVED" : undefined,
    })) }));
    const onOpenTrip = vi.fn();
    render(<Planner date="2026-12-09" time="07:30" onOpenTrip={onOpenTrip} />);

    const option = within(await screen.findByRole("list", { name: "Direct departures" })).getAllByRole("button")[0];
    expect(await within(option).findByText(`${warning} · Route unavailable`)).toBeVisible();
    expect(option).toHaveTextContent("Diverted");
    expect(option).not.toHaveTextContent("68 min");
    fireEvent.click(option);
    expect(onOpenTrip).toHaveBeenCalledWith("trip-2");
  });

  it.each([
    { status: "DIVERTED", effect: "NOT_SERVED", label: "Diverted" },
    { status: "CANCELLED", effect: "CANCELLED", label: "Cancelled" },
    { status: "DELAYED", effect: undefined, label: "Delayed" },
  ])("keeps a $label trip usable when the selected stops are still served (FR5, FR7, FR8)", async ({ status, effect, label }) => {
    stub((trip) => ({ ...trip, status, stops: trip.stops.map((stop) => ({
      ...stop, service_effect: stop.stop_id === "se" ? effect : undefined,
    })) }));
    render(<Planner date="2026-12-09" time="07:30" />);

    const option = within(await screen.findByRole("list", { name: "Direct departures" })).getAllByRole("button")[0];
    expect(await within(option).findByText(`· ${label}`)).toBeVisible();
    expect(option).toHaveTextContent("68 min");
    expect(option).not.toHaveTextContent("Route unavailable");
  });

  it("uses the exact departure occurrence and a served destination later on the trip (FR8)", async () => {
    stub((trip) => ({ ...trip, status: "DIVERTED", stops: [
      { ...trip.stops[1], id: "previous-destination", service_effect: "NOT_SERVED" },
      ...trip.stops.map((stop) => ({ ...stop, service_effect: undefined })),
    ] }));
    render(<Planner date="2026-12-09" time="07:30" />);

    const option = within(await screen.findByRole("list", { name: "Direct departures" })).getAllByRole("button")[0];
    expect(await within(option).findByText("68 min")).toBeVisible();
    expect(option).not.toHaveTextContent("Route unavailable");
  });

  it("lists departures from the chosen time (SH-16)", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-09T07:10:00Z"));
    stub();
    render(<Planner date="2026-12-09" />);
    await screen.findByText("Next departures");
    // An earlier time today still lists those departures.
    pickTime("Leave at", "06:45");
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    expect(await screen.findByText("From 06:45, Wednesday 9 December")).toBeVisible();
    const options = within(screen.getByRole("list", { name: "Direct departures" })).getAllByRole("button");
    expect(await within(options[0]).findByText("07:00 → 08:08")).toBeVisible();

    pickTime("Leave at", "09:30");
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    expect(await screen.findByText("No direct departures after 09:30 on this date.")).toBeVisible();
    fireEvent.click(screen.getByRole("button", { name: "See tomorrow" }));
    expect(screen.getByLabelText("Date")).toHaveAttribute("data-value", "2026-12-10");
    expect(screen.getByLabelText("Leave at")).toHaveAttribute("data-value", "");
  });

  it("opens with the departures closest to the prefilled time on another date (SH-16)", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-08T23:30:00Z"));
    stub();
    render(<Planner date="2026-12-09" time="08:10" />);
    expect(await screen.findByText("From 08:10, Wednesday 9 December")).toBeVisible();
    const options = within(screen.getByRole("list", { name: "Direct departures" })).getAllByRole("button");
    expect(options).toHaveLength(2);
    expect(await within(options[0]).findByText("08:30 → 09:38")).toBeVisible();
  });

  it("searches again when the route is swapped", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-09T07:10:00Z"));
    const fetch = stub();
    render(<Planner date="2026-12-09" />);
    await screen.findByRole("list", { name: "Direct departures" });
    fireEvent.click(screen.getByRole("button", { name: "Swap origin and destination" }));
    expect(await screen.findByLabelText("From stop")).toHaveTextContent("Lousã - Estação");
    await screen.findByRole("list", { name: "Direct departures" });
    expect(fetch).toHaveBeenCalledWith("/api/stops/le/schedules?date=2026-12-09&destination_stop_id=cb", expect.any(Object));
  });

  it("says when a date has no direct trips", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-01T10:00:00Z"));
    stub();
    render(<Planner date="2026-12-08" />);
    expect(await screen.findByText("No direct departures found for these stops on this date.")).toBeVisible();
  });

  it("moves the opening search to the next day when today's trips are over", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-08T23:30:00Z"));
    stub();
    render(<Planner date="2026-12-08" />);
    expect(await screen.findByText("No more trips today; showing the next day.")).toBeVisible();
    expect(screen.getByLabelText("Date")).toHaveAttribute("data-value", "2026-12-09");
    expect(screen.getByText("Departures on Wednesday 9 December")).toBeVisible();
    expect(within(screen.getByRole("list", { name: "Direct departures" })).getAllByRole("button")).toHaveLength(3);
  });

  it("offers the next day when a search finds today's trips are over", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-09T22:00:00Z"));
    stub();
    render(<Planner date="2026-12-09" />);
    expect(await screen.findByText("No direct departures found for these stops on this date.")).toBeVisible();
    expect(screen.getByLabelText("Date")).toHaveAttribute("data-value", "2026-12-10");
    // A search the passenger makes is not moved automatically.
    pickDate("Date", "2026-12-09");
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    fireEvent.click(await screen.findByRole("button", { name: "See tomorrow" }));
    expect(screen.getByLabelText("Date")).toHaveAttribute("data-value", "2026-12-10");
  });

  // Spec 030 (PO-01…PO-04): each row shows its own trip's capacity, with text.
  it("shows each departure's occupancy and Unavailable when Ticketing fails", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-09T07:10:00Z"));
    const fetch = stub(undefined, { "trip-2": [25, "LOW"], "trip-3": [50, "MEDIUM"], "trip-4": "down" });
    render(<Planner date="2026-12-09" />);
    const list = await screen.findByRole("list", { name: "Direct departures" });
    const rows = within(list).getAllByRole("button");
    expect(await within(rows[0]).findByLabelText("Capacity: Low Occupancy")).toBeVisible();
    expect(await within(rows[1]).findByLabelText("Capacity: Medium Occupancy")).toBeVisible();
    expect(await within(rows[2]).findByLabelText("Capacity: Unavailable")).toBeVisible();
    expect(rows[0]).not.toHaveTextContent("25/80");
    expect(rows[2]).toHaveTextContent("68 min");
    // PO-04: only the rows on screen are read.
    const reads = () => fetch.mock.calls.map(([url]) => url).filter((url) => url.startsWith("/ticketing/"));
    expect(reads()).toEqual(["/ticketing/api/occupancy/trip-2", "/ticketing/api/occupancy/trip-3", "/ticketing/api/occupancy/trip-4"]);
    fireEvent.click(screen.getByRole("button", { name: /Show more/ }));
    await within(list).findAllByLabelText(/Capacity:/);
    expect(reads()).toContain("/ticketing/api/occupancy/trip-5");
  });
});

import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import App from "../../App.jsx";
import { pick } from "../../test/pickers.js";

const today = "2026-07-14";
const tomorrow = "2026-07-15";
const nextDay = "2026-07-16";
const blue = { id: "blue", code: "L1", name: "Linha Azul", is_active: true };
const red = { id: "red", code: "L2", name: "Linha Vermelha", is_active: true };
const green = { id: "green", code: "L3", name: "Linha Verde", is_active: true };
const hospital = { id: "hospital", code: "L4", name: "Linha do Hospital", is_active: false };
const stop = { id: "shared", name: "Aeminium", lines: [blue, red, green] };
const coimbra = { id: "coimbra", code: "CB", name: "Coimbra-B", lines: [blue, green] };
const serpins = { id: "serpins", name: "Serpins" };
const republica = { id: "republica", name: "Praça da República" };
const path = "/api/stops/shared/schedules";

function json(body, status = 200) {
  return new Response(JSON.stringify(body), { status });
}

function schedule(date, schedules = [], selected = stop) {
  return json({ stop_id: selected.id, service_date: date, available_dates: [today, tomorrow, nextDay],
    is_demo: true, schedules });
}

function passage(id, arrival, departure, line = blue) {
  return {
    id, line_code: line.code, line_id: line.id, direction: "OUTBOUND",
    scheduled_arrival: arrival, scheduled_departure: departure,
  };
}

function demoFetch(timetable, coimbraTimetable = (date) => schedule(date, [], coimbra)) {
  return vi.fn((input, { signal } = {}) => {
    const url = new URL(input, "http://localhost");
    switch (url.pathname) {
      case "/health":
        return Promise.resolve(json({ status: "ok" }));
      case "/api/hello":
        return Promise.resolve(json({ message: "hi" }));
      case "/api/auth/session":
        return Promise.resolve(json({ error: "unauthenticated" }, 401));
      case "/api/lines":
        return Promise.resolve(json([blue, red, green, hospital]));
      case "/api/lines/blue/stops":
        return Promise.resolve(json([coimbra, stop, serpins].map((item, index) => ({ ...item, sequence_order: index + 1 }))));
      case "/api/lines/red/stops":
        return Promise.resolve(json([republica, stop, serpins].map((item, index) => ({ ...item, sequence_order: index + 1 }))));
      case "/api/lines/green/stops":
        return Promise.resolve(json([coimbra, stop, republica].map((item, index) => ({ ...item, sequence_order: index + 1 }))));
      case "/api/stops":
        return Promise.resolve(json([coimbra, stop, serpins, republica]));
      case "/api/stops/shared":
        return Promise.resolve(json(stop));
      case "/api/stops/coimbra":
        return Promise.resolve(json(coimbra));
      case "/api/stops/coimbra/schedules":
        return Promise.resolve(coimbraTimetable(url.searchParams.get("date")));
      case path:
        return Promise.resolve(timetable(url.searchParams.get("date"), signal));
      default:
        return Promise.reject(new Error("Service unavailable"));
    }
  });
}

function openNetwork(fetch) {
  vi.stubGlobal("fetch", fetch);
  render(<App />);
  fireEvent.click(screen.getByRole("button", { name: "Network" }));
}

async function openStop(fetch) {
  openNetwork(fetch);
  fireEvent.change(screen.getByRole("searchbox", { name: "Find a stop" }), { target: { value: "aemin" } });
  fireEvent.click(await screen.findByRole("button", { name: "Aeminium" }));
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(new Date(`${today}T10:00:00Z`));
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe("Network (FR2–FR4)", () => {
  it("opens the first catalogue stop without moving focus and lets the user expand its timetable", async () => {
    openNetwork(demoFetch((date) => schedule(date), (date) => schedule(date, Array.from({ length: 7 }, (_, index) => {
      const time = `${date}T${String(8 + index).padStart(2, "0")}:00:00Z`;
      return passage(`coimbra-${index}`, time, time);
    }), coimbra)));

    const table = await screen.findByRole("table", { name: "Scheduled services" });
    expect(screen.getByRole("heading", { name: "Coimbra-B" })).not.toHaveFocus();
    expect(screen.getByRole("button", { name: "Coimbra-B" })).toHaveAttribute("aria-current", "true");
    expect(within(table).getAllByRole("rowheader")).toHaveLength(5);
    fireEvent.click(screen.getByRole("button", { name: "Show all 7 services" }));
    expect(within(table).getAllByRole("rowheader")).toHaveLength(7);
    fireEvent.click(screen.getByRole("button", { name: "Show fewer services" }));
    expect(within(table).getAllByRole("rowheader")).toHaveLength(5);
  });

  it("looks up a stop directly and shows the remaining stops in each available direction", async () => {
    openNetwork(demoFetch((date) => schedule(date)));
    const search = screen.getByRole("searchbox", { name: "Find a stop" });
    fireEvent.change(search, { target: { value: "zzzz" } });
    expect(await screen.findByText("No matching stops.")).toBeInTheDocument();
    fireEvent.change(search, { target: { value: "praca da republica" } });
    expect(screen.getByRole("button", { name: "Praça da República" })).toBeInTheDocument();
    fireEvent.change(search, { target: { value: "Coimbra B" } });
    fireEvent.click(screen.getByRole("button", { name: "Coimbra-B" }));
    expect(await screen.findByRole("heading", { name: "Coimbra-B" })).toHaveFocus();
    expect(search).toHaveValue("");
    expect(screen.getByRole("button", { name: "Coimbra-B" })).toHaveAttribute("aria-current", "true");
    const routes = screen.getByRole("region", { name: "Where can I go?" });
    const terminal = await within(routes).findByText("Serpins", { selector: "summary strong" });
    expect(terminal.closest("summary")).toHaveTextContent("Towards Serpins");
    fireEvent.click(terminal.closest("summary"));
    const expanded = terminal.closest("details");
    expect(within(expanded).getByText("Starting stop")).toHaveTextContent("Starting stop Coimbra-B");
    const stops = within(expanded).getByRole("list", { name: "Next stops" });
    expect(within(stops).getAllByRole("listitem").map((item) => item.textContent)).toEqual(["Aeminium", "Serpins"]);
    expect(within(routes).queryByText("Coimbra-B", { selector: "summary strong" })).toBeNull();
    expect(await screen.findByLabelText("Service date")).toHaveAttribute("data-value", today);
  });

  it("shows other active lines on shared stops and opens a stop with the previously chosen date", async () => {
    const fetch = demoFetch((date) => schedule(date));
    openNetwork(fetch);
    // Spec 017: the main navigation also has a "Lines" page, so look inside the page content.
    fireEvent.click(within(screen.getByRole("main")).getByRole("button", { name: "Lines", exact: true }));
    const line = await screen.findByRole("region", { name: "Blue Line stops" });
    const orderedStops = await within(line).findAllByRole("button");
    expect(orderedStops.map((item) => item.firstElementChild.textContent)).toEqual(["Coimbra-B", "Aeminium", "Serpins"]);
    expect(await within(orderedStops[0]).findByRole("img", { name: "Change to Green Line (L3)" })).toBeVisible();
    expect(within(orderedStops[0]).getAllByRole("img")).toHaveLength(1);
    expect(within(orderedStops[1]).getAllByRole("img").map((badge) => badge.textContent)).toEqual(["L2", "L3"]);
    expect(fetch.mock.calls.some(([url]) => url === "/api/lines/hospital/stops")).toBe(false);
    fireEvent.click(orderedStops[0]);
    expect(screen.getByRole("button", { name: "Stops", exact: true })).toHaveAttribute("aria-pressed", "true");
    pick(await screen.findByLabelText("Service date"), tomorrow);
    fireEvent.change(screen.getByRole("searchbox"), { target: { value: "aemin" } });
    fireEvent.click(screen.getByRole("button", { name: "Aeminium" }));
    expect(await screen.findByLabelText("Service date")).toHaveAttribute("data-value", tomorrow);
  });

  it("opens a public stop with connections and formats after-midnight passages in Lisbon", async () => {
    const fetch = demoFetch((date) => schedule(date, [
      passage("night", `${today}T22:59:00Z`, `${today}T23:04:00Z`),
    ]));
    await openStop(fetch);
    expect(await screen.findByText("Demo timetable")).toBeInTheDocument();
    const connections = screen.getByRole("list", { name: "Lines serving this stop" });
    expect(within(connections).getByText("Green Line")).toBeInTheDocument();
    const routes = screen.getByRole("region", { name: "Where can I go?" });
    const blueRoute = (await within(routes).findByText("Blue Line")).closest("li");
    const terminal = await within(blueRoute).findByText("Coimbra-B", { selector: "summary strong" });
    expect(terminal.closest("summary")).toHaveTextContent("Towards Coimbra-B");
    expect(screen.getByRole("rowheader", { name: "L1 Towards Serpins" })).toBeVisible();
    expect(screen.getByText("23:59")).toBeInTheDocument();
    expect(screen.getByText(/00:04 .*15 July/)).toBeInTheDocument();
    expect(screen.getByLabelText("Service date")).toHaveAttribute("data-value", today);
    // Spec 017: the home page asks for the public fares; the Network page itself never calls Ticketing.
    expect(fetch.mock.calls.some(([url]) =>
      String(url).startsWith("/api/ticketing/") && url !== "/api/ticketing/ticket-types")).toBe(false);
  });

  it("ignores an earlier date that returns after the current date", async () => {
    let resolveOlder;
    let olderSignal;
    const fetch = demoFetch((date, signal) => {
      if (date === tomorrow) {
        olderSignal = signal;
        return new Promise((resolve) => { resolveOlder = resolve; });
      }
      if (date === nextDay) return schedule(date, [
        passage("later", `${nextDay}T09:00:00Z`, `${nextDay}T09:05:00Z`, green),
      ]);
      return schedule(date);
    });
    await openStop(fetch);
    expect(await screen.findByText("No demo services at this stop on the selected day.")).toBeInTheDocument();
    const selector = screen.getByLabelText("Service date");
    pick(selector, tomorrow);
    expect(screen.getByRole("status")).toHaveTextContent("Loading the timetable");
    pick(selector, nextDay);
    expect(await screen.findByText("10:05")).toBeInTheDocument();
    expect(olderSignal.aborted).toBe(true);
    await act(async () => resolveOlder(schedule(tomorrow, [
      passage("stale", `${tomorrow}T06:00:00Z`, `${tomorrow}T06:05:00Z`),
    ])));
    expect(screen.getByText("10:05")).toBeInTheDocument();
    expect(screen.queryByText("07:05")).toBeNull();
    expect(selector).toHaveAttribute("data-value", nextDay);
  });

  it("recovers from a timeout and preserves the selected day", async () => {
    let available = false;
    const fetch = demoFetch((date) => {
      if (date === tomorrow && !available) throw new DOMException("Timed out", "TimeoutError");
      return schedule(date);
    });
    await openStop(fetch);
    const selector = await screen.findByLabelText("Service date");
    pick(selector, tomorrow);
    expect(await screen.findByRole("alert")).toHaveTextContent("Could not load the timetable");
    expect(selector).toHaveAttribute("data-value", tomorrow);
    available = true;
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("No demo services at this stop on the selected day.")).toBeInTheDocument();
    expect(selector).toHaveAttribute("data-value", tomorrow);
  });
});

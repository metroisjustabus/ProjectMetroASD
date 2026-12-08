import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import App from "../../App.jsx";
import { expireSession } from "../../auth.js";
import { loginAs } from "../../test/helpers.js";

const stopTime = "2026-07-14T08:00:00Z";
const trip = "trip/2026-07-14";
const occupancyPath = "/ticketing/api/occupancy/";

function response(value) {
  return new Response(JSON.stringify(value));
}

function reading(tripId, count, updatedAt = stopTime) {
  return response({
    trip_instance_id: tripId,
    current_occupancy: count,
    max_capacity: 80,
    remaining: 80 - count,
    status: "LOW",
    manual_adjustment: 0,
    updated_at: updatedAt,
  });
}

async function setup(occupancy, history = []) {
  vi.useFakeTimers();
  await loginAs("STAFF");
  vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
  vi.stubGlobal("fetch", vi.fn(async (url, options) => {
    if (url === "/api/auth/session") return response({ user_id: "user-a", role: "STAFF" });
    if (url.startsWith(occupancyPath)) {
      return occupancy(decodeURIComponent(url.slice(occupancyPath.length)), options);
    }
    if (url.includes("/validations?")) {
      return typeof history === "function" ? history(url, options) : response(history);
    }
    return response({ message: "Ready", status: "ok" });
  }));
  window.history.replaceState(null, "", "/#/staff/inspection");
  render(<App />);
}

function selectTripMode() {
  fireEvent.change(screen.getByRole("combobox", { name: "Search by" }), {
    target: { value: "trip_instance_id" },
  });
}

async function search(label, value) {
  await act(async () => {
    fireEvent.change(screen.getByRole("textbox", { name: label }), { target: { value } });
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
  });
}

function panel() {
  return within(screen.getByRole("region", { name: "Trip occupancy" }));
}

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

it("loads an encoded trip immediately and shows the updated reading after five seconds", async () => {
  const occupancy = vi.fn().mockImplementationOnce(() => reading(trip, 12))
    .mockImplementationOnce(() => reading(trip, 18, "2026-07-14T08:00:05Z"));
  await setup(occupancy);
  selectTripMode();
  await search("Trip instance ID", trip);

  expect(fetch).toHaveBeenCalledWith(
    `${occupancyPath}trip%2F2026-07-14`,
    expect.objectContaining({ headers: { Accept: "application/json" } }),
  );
  expect(panel().getByText("12 / 80 passengers")).toBeVisible();
  expect(panel().getByText("68")).toBeVisible();
  expect(panel().getByText(/09:00/)).toHaveAttribute("datetime", stopTime);
  await act(() => vi.advanceTimersByTimeAsync(4999));
  expect(occupancy).toHaveBeenCalledTimes(1);
  await act(() => vi.advanceTimersByTimeAsync(1));
  expect(panel().getByText("18 / 80 passengers")).toBeVisible();
  expect(panel().getByText("62")).toBeVisible();
  expect(fetch.mock.calls.filter(([url]) => url.includes("/validations?"))).toHaveLength(1);
});

it.each([
  ["recorded zero", stopTime, "0 / 80 passengers"],
  ["no observation", null, "No occupancy data yet"],
])("distinguishes a %s", async (_label, time, text) => {
  await setup(() => reading(trip, 0, time));
  selectTripMode();
  await search("Trip instance ID", trip);
  expect(panel().getByText(text)).toBeVisible();
  if (time === null) expect(panel().queryByText("0 / 80 passengers")).toBeNull();
});

it("waits for explicit trip selection in ticket mode and stops when cleared", async () => {
  const occupancy = vi.fn(() => reading(trip, 2));
  await setup(occupancy, [{
    id: "validation-1", ticket_id: "ticket-1", trip_instance_id: trip,
    validation_timestamp: stopTime, status: "ACCEPTED",
  }]);
  await search("Ticket ID", "ticket-1");
  expect(occupancy).not.toHaveBeenCalled();
  await act(async () => {
    fireEvent.change(screen.getByRole("combobox", { name: "Trip for occupancy" }), { target: { value: trip } });
  });
  expect(panel().getByText("2 / 80 passengers")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: "Clear" }));
  await act(() => vi.advanceTimersByTimeAsync(10000));
  expect(screen.queryByRole("region", { name: "Trip occupancy" })).toBeNull();
  expect(occupancy).toHaveBeenCalledTimes(1);
});

it("stops the old refresh and ignores its pending response when switching trips", async () => {
  let complete;
  const occupancy = vi.fn()
    .mockImplementationOnce(() => new Promise((resolve) => { complete = resolve; }))
    .mockImplementation((id) => reading(id, 8));
  await setup(occupancy);
  selectTripMode();
  await search("Trip instance ID", trip);
  const oldSignal = occupancy.mock.calls[0][1].signal;
  await search("Trip instance ID", "trip-b");
  expect(oldSignal.aborted).toBe(true);
  await act(async () => complete(reading(trip, 12)));
  expect(panel().getByText("8 / 80 passengers")).toBeVisible();
  expect(panel().queryByText("12 / 80 passengers")).toBeNull();
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(occupancy.mock.calls.map(([id]) => id)).toEqual([trip, "trip-b", "trip-b"]);
});

it.each(["navigation", "access loss"])("aborts pending occupancy and stops refresh on %s", async (cause) => {
  const occupancy = vi.fn(() => new Promise(() => {}));
  await setup(occupancy);
  selectTripMode();
  await search("Trip instance ID", trip);
  const signal = occupancy.mock.calls[0][1].signal;
  if (cause === "navigation") {
    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Home" })));
  } else {
    act(() => expireSession());
  }
  expect(signal.aborted).toBe(true);
  await act(() => vi.advanceTimersByTimeAsync(10000));
  expect(occupancy).toHaveBeenCalledTimes(1);
  expect(screen.queryByRole("region", { name: "Trip occupancy" })).toBeNull();
});

function historyRecord(tripId) {
  return {
    id: `validation-${tripId}`,
    ticket_id: `ticket-${tripId}`,
    trip_instance_id: tripId,
    validation_timestamp: stopTime,
    status: "ACCEPTED",
  };
}

it("keeps history and occupancy for trip B when both trip A responses arrive late", async () => {
  let finishOccupancy;
  let finishHistory;
  await setup(
    (id) => id === trip
      ? new Promise((resolve) => { finishOccupancy = resolve; })
      : reading(id, 8),
    (url) => new URLSearchParams(url.split("?")[1]).get("trip_instance_id") === trip
      ? new Promise((resolve) => { finishHistory = resolve; })
      : response([historyRecord("trip-b")]),
  );
  selectTripMode();
  await search("Trip instance ID", trip);
  await search("Trip instance ID", "trip-b");
  await act(async () => {
    finishHistory(response([historyRecord(trip)]));
    finishOccupancy(reading(trip, 12));
  });

  const history = within(screen.getByRole("region", { name: "Validation history" }));
  expect(history.getByText("ticket-trip-b")).toBeVisible();
  expect(history.queryByText(`ticket-${trip}`)).toBeNull();
  expect(panel().getByText("8 / 80 passengers")).toBeVisible();
  expect(panel().queryByText("12 / 80 passengers")).toBeNull();
});

it("retains history and the last occupancy observation after a timeout, then recovers on retry", async () => {
  const occupancy = vi.fn()
    .mockImplementationOnce(() => reading(trip, 6))
    .mockImplementationOnce((_id, { signal }) => new Promise((_resolve, reject) => {
      signal.addEventListener("abort", () => reject(signal.reason), { once: true });
    }))
    .mockImplementationOnce(() => reading(trip, 9));
  await setup(occupancy, [historyRecord(trip)]);
  selectTripMode();
  await search("Trip instance ID", trip);
  await act(() => vi.advanceTimersByTimeAsync(5000 + 2000));

  expect(occupancy.mock.calls[1][1].signal.aborted).toBe(true);
  expect(panel().getByRole("alert")).toHaveTextContent("Showing the last available observation");
  expect(panel().getByText("6 / 80 passengers")).toBeVisible();
  expect(screen.getByRole("region", { name: "Validation history" })).toBeVisible();

  await act(async () => fireEvent.click(panel().getByRole("button", { name: "Retry occupancy" })));
  expect(panel().getByText("9 / 80 passengers")).toBeVisible();
  expect(panel().queryByRole("alert")).toBeNull();
  expect(fetch.mock.calls.filter(([url]) => url.includes("/validations?"))).toHaveLength(1);
});

it("keeps valid occupancy during a history 503 and recovers when history is retried", async () => {
  const history = vi.fn().mockResolvedValueOnce(new Response(null, { status: 503 }))
    .mockResolvedValueOnce(response([historyRecord(trip)]));
  const occupancy = vi.fn(() => reading(trip, 7));
  await setup(occupancy, history);
  selectTripMode();
  await search("Trip instance ID", trip);
  expect(screen.getByRole("alert")).toHaveTextContent("Could not load validation history");
  expect(panel().getByText("7 / 80 passengers")).toBeVisible();

  await act(async () => fireEvent.click(screen.getByRole("button", { name: "Search" })));
  expect(screen.getByRole("region", { name: "Validation history" })).toBeVisible();
  expect(screen.queryByRole("alert")).toBeNull();
  expect(panel().getByText("7 / 80 passengers")).toBeVisible();
  expect(occupancy).toHaveBeenCalledTimes(1);
});

it.each([[401, "Sign in"], [403, "Access denied"]])(
  "clears both panels and aborts occupancy on history %i",
  async (status, message) => {
    const history = vi.fn().mockResolvedValueOnce(response([historyRecord(trip)]))
      .mockResolvedValueOnce(new Response(null, { status }));
    const occupancy = vi.fn().mockImplementationOnce(() => reading(trip, 7))
      .mockImplementationOnce(() => new Promise(() => {}));
    await setup(occupancy, history);
    selectTripMode();
    await search("Trip instance ID", trip);
    expect(screen.getByRole("region", { name: "Validation history" })).toBeVisible();
    expect(panel().getByText("7 / 80 passengers")).toBeVisible();
    await act(() => vi.advanceTimersByTimeAsync(5000));

    await act(async () => fireEvent.click(screen.getByRole("button", { name: "Search" })));
    expect(screen.getByRole("alert")).toHaveTextContent(message);
    expect(screen.queryByRole("region", { name: "Trip occupancy" })).toBeNull();
    expect(screen.queryByRole("region", { name: "Validation history" })).toBeNull();
    expect(occupancy.mock.calls[1][1].signal.aborted).toBe(true);
    await act(() => vi.advanceTimersByTimeAsync(10000));
    expect(occupancy).toHaveBeenCalledTimes(2);
  },
);

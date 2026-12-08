import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "./App.jsx";

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

const stops = [
  { id: "origin-stop", name: "Casa do Sal" },
  { id: "destination-stop", name: "Açude" },
];
const tripId = "trip-2026-12-02-L1-0805";

function jsonResponse(data, status = 200) {
  return Promise.resolve(new Response(JSON.stringify(data), { status }));
}

describe("App (WS-05, NFR1)", () => {
  it("keeps the rest of the app working when Ticketing is down", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    vi.stubGlobal(
      "fetch",
      vi.fn((url) => {
        if (url === "/api/stops") return jsonResponse(stops);
        if (String(url).startsWith("/api/ticketing")) {
          return Promise.reject(new TypeError("Failed to fetch"));
        }
        return jsonResponse({ status: "ok", message: "hi" });
      }),
    );
    render(<App />);
    fireEvent.click(screen.getByRole("button", { name: "Tickets" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Tickets are temporarily unavailable");
    fireEvent.click(screen.getByRole("button", { name: "Home", exact: true }));
    expect(await screen.findByText("hi")).toBeInTheDocument();
  });

  it("finds a direct trip by origin, destination and date and preserves those fields on return", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    const timetablePath = "/api/stops/origin-stop/schedules?date=2026-12-02&destination_stop_id=destination-stop";
    const fetchMock = vi.fn((url) => {
      if (url === "/api/stops") return jsonResponse(stops);
      if (url === timetablePath) {
        return jsonResponse({
          stop_id: "origin-stop", service_date: "2026-12-02", available_dates: ["2026-12-02"], is_demo: false,
          schedules: [{ id: "origin-occurrence", trip_instance_id: tripId, line_code: "L1", scheduled_departure: "2026-12-02T08:07:00Z" }],
        });
      }
      if (url === `/api/trips/${tripId}`) {
        return jsonResponse({ id: tripId, line_id: "L1", status: "ON_TIME", disruption: null, stops: [] });
      }
      if (String(url).endsWith(`/api/occupancy/${tripId}`)) {
        return jsonResponse({ trip_instance_id: tripId, current_occupancy: 12, max_capacity: 80, status: "LOW" });
      }
      if (url === "/api/auth/session") return jsonResponse({}, 401);
      return jsonResponse({ status: "ok", message: "hi" });
    });
    vi.stubGlobal("fetch", fetchMock);

    render(<App />);
    fireEvent.change(await screen.findByLabelText("Service date"), { target: { value: "2026-12-02" } });
    fireEvent.change(screen.getByLabelText("Origin stop"), { target: { value: "origin-stop" } });
    expect(screen.queryByLabelText("Line")).not.toBeInTheDocument();
    fireEvent.change(screen.getByLabelText("Destination stop"), { target: { value: "destination-stop" } });
    const departure = await screen.findByRole("option", { name: "08:07 · L1" });
    expect(fetchMock).toHaveBeenCalledWith(timetablePath, expect.any(Object));
    expect(screen.getByRole("button", { name: "Track trip" })).toBeDisabled();
    fireEvent.change(screen.getByLabelText("Departure from origin"), { target: { value: departure.value } });
    fireEvent.click(screen.getByRole("button", { name: "Track trip" }));
    expect(await screen.findByRole("heading", { name: "Live trip tracking" })).toBeInTheDocument();
    expect(await screen.findByText("Capacity: Low Occupancy")).toBeInTheDocument();
    expect(window.location.pathname).toBe(`/trips/${tripId}`);

    fireEvent.click(screen.getByRole("button", { name: "← Back" }));
    expect(await screen.findByLabelText("Origin stop")).toHaveValue("origin-stop");
    expect(screen.getByLabelText("Destination stop")).toHaveValue("destination-stop");
    expect(screen.getByLabelText("Service date")).toHaveValue("2026-12-02");
  });

  it("allows retrying a failed lookup and keeps an empty result on the chosen date", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    let attempts = 0;
    vi.stubGlobal("fetch", vi.fn((url) => {
      if (url === "/api/stops") return jsonResponse(stops);
      if (typeof url === "string" && url.includes("/schedules?")) {
        return ++attempts === 1 ? jsonResponse({}, 503) : jsonResponse({
          stop_id: "origin-stop", service_date: "2026-12-02", available_dates: ["2026-12-03"], is_demo: false, schedules: [],
        });
      }
      return jsonResponse({}, 503);
    }));

    render(<App />);
    fireEvent.change(await screen.findByLabelText("Service date"), { target: { value: "2026-12-02" } });
    fireEvent.change(screen.getByLabelText("Origin stop"), { target: { value: "origin-stop" } });
    fireEvent.change(screen.getByLabelText("Destination stop"), { target: { value: "destination-stop" } });
    expect(await screen.findByRole("alert")).toHaveTextContent("Could not load departures");
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("No direct departures found for these stops on this date.")).toBeInTheDocument();
    expect(attempts).toBe(2);
  });
});

describe("Staff inspection route (S18-01)", () => {
  const route = "#/staff/inspection";

  function sessionResponse(role) {
    return role ? Response.json({ user_id: "staff-test", role }) : new Response(null, { status: 401 });
  }

  function mockStaffSession(fetch = () => Response.json({ status: "ok", message: "hi" })) {
    vi.stubGlobal("fetch", vi.fn(async (url, options) =>
      url === "/api/auth/session" ? sessionResponse("STAFF") :
        url === "/api/stops" ? jsonResponse(stops) : fetch(url, options),
    ));
  }

  function openDirectLink() {
    window.history.replaceState(null, "", route);
  }

  it("offers a direct link to Staff and opens it through navigation", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    mockStaffSession();
    render(<App />);
    await screen.findByText("hi");
    const link = await screen.findByRole("link", { name: "Staff inspection" });
    expect(link).toHaveAttribute("href", route);
    fireEvent.click(link);
    expect(await screen.findByRole("heading", { name: "Staff inspection" })).toBeVisible();
    expect(link).toHaveAttribute("aria-current", "page");
    fireEvent.click(screen.getByRole("button", { name: "Home" }));
    expect(await screen.findByText("hi")).toBeVisible();
  });

  it("opens Staff inspection from a tracking URL and leaves both routes through home", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    window.history.replaceState(null, "", "/trips/trip-1");
    mockStaffSession((url) => Response.json(
      String(url).startsWith("/api/trips/")
        ? { id: "trip-1", line_id: "L1", status: "ON_TIME", disruption: null, stops: [] }
        : { status: "ok", message: "hi" },
    ));
    render(<App />);
    expect(await screen.findByRole("heading", { name: "Live trip tracking" })).toBeVisible();

    fireEvent.click(screen.getByRole("link", { name: "Staff inspection" }));
    expect(await screen.findByRole("heading", { name: "Staff inspection" })).toBeVisible();
    expect(screen.queryByRole("heading", { name: "Live trip tracking" })).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Home" }));
    expect(await screen.findByRole("heading", { name: "Find a trip" })).toBeVisible();
    expect(window.location.pathname).toBe("/");
    expect(window.location.hash).toBe("");
  });

  it("opens the direct URL for Staff", async () => {
    mockStaffSession();
    openDirectLink();
    render(<App />);
    expect(await screen.findByRole("heading", { name: "Staff inspection" })).toBeVisible();
  });

  it.each([
    ["PASSENGER", "PASSENGER", /Access denied/],
    ["missing", null, /Sign in/],
    ["expired", null, /Sign in/],
  ])("blocks a %s session without a history request", async (_label, role, message) => {
    openDirectLink();
    const request = vi.fn(async () => sessionResponse(role));
    vi.stubGlobal("fetch", request);
    render(<App />);
    await screen.findByRole("alert");
    expect(screen.queryByRole("link", { name: "Staff inspection" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "Staff inspection" })).toBeNull();
    expect(screen.getByRole("alert")).toHaveTextContent(message);
    expect(request.mock.calls.map(([url]) => url)).toEqual(["/api/auth/session"]);
  });

  it("closes the protected area and hides its link when Core reports expiry", async () => {
    let role = "STAFF";
    vi.stubGlobal("fetch", vi.fn(async () => sessionResponse(role)));
    openDirectLink();
    render(<App />);
    expect(await screen.findByRole("heading", { name: "Staff inspection" })).toBeVisible();
    role = null;
    await act(async () => window.dispatchEvent(new Event("focus")));
    expect(screen.queryByRole("heading", { name: "Staff inspection" })).toBeNull();
    expect(screen.queryByRole("link", { name: "Staff inspection" })).toBeNull();
    expect(screen.getByRole("alert")).toHaveTextContent("Sign in");
  });
});

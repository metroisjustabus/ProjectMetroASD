import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "./App.jsx";
import { pickDate, pickStop, pickTime } from "./test/pickers.js";

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

const stops = [
  { id: "origin-stop", name: "Casa do Sal" },
  { id: "destination-stop", name: "Açude" },
];
// Spec 026: the stop picker lists lines first; L4 is under construction.
const lines = [
  { id: "l1", code: "L1", name: "Linha Azul", is_active: true },
  { id: "l4", code: "L4", name: "Linha do Hospital", is_active: false },
];
function networkResponse(url) {
  if (url === "/api/lines") return jsonResponse(lines);
  if (url === "/api/lines/l1/stops") return jsonResponse(stops.map((stop, i) => ({ ...stop, sequence_order: i + 1 })));
  return null;
}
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
        if (url === "/api/auth/session") return jsonResponse({ user_id: "passenger-1", role: "PASSENGER" });
        if (url === "/api/stops") return jsonResponse(stops);
        if (String(url).startsWith("/api/ticketing")) {
          return Promise.reject(new TypeError("Failed to fetch"));
        }
        return jsonResponse({ status: "ok", message: "hi" });
      }),
    );
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Tickets" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Tickets are temporarily unavailable");
    fireEvent.click(screen.getByRole("button", { name: "Home", exact: true }));
    expect(await screen.findByRole("heading", { name: /Coimbra to Lousã/ })).toBeInTheDocument();
  });

  it("finds a direct trip by origin, destination and date and preserves those fields on return", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    const timetablePath = "/api/stops/origin-stop/schedules?date=2026-12-02&destination_stop_id=destination-stop";
    const fetchMock = vi.fn((url) => {
      if (url === "/api/stops") return jsonResponse(stops);
      if (networkResponse(url)) return networkResponse(url);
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
    // SH-13: From ⇅ To, then Date + Search; results open the trip tracking.
    pickDate(await screen.findByLabelText("Date"), "2026-12-02");
    // SH-16: "Leave at" starts at the current Lisbon time; cleared, the whole day is listed.
    expect(screen.getByLabelText("Leave at").dataset.value).toMatch(/^\d{2}:\d{2}$/);
    pickTime("Leave at", "");
    await screen.findByLabelText("From line");
    pickStop("From", "destination-stop");
    pickStop("To", "origin-stop");
    expect(screen.queryByLabelText("Line")).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Swap origin and destination" }));
    expect(screen.getByLabelText("From stop")).toHaveAttribute("data-value", "origin-stop");
    expect(screen.getByLabelText("To stop")).toHaveAttribute("data-value", "destination-stop");
    expect(fetchMock).not.toHaveBeenCalledWith(timetablePath, expect.any(Object));
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    const departures = await screen.findByRole("list", { name: "Direct departures" });
    expect(fetchMock).toHaveBeenCalledWith(timetablePath, expect.any(Object));
    const departure = within(departures).getByRole("button", { name: /08:07.*Blue Line · leaves Casa do Sal/ });
    fireEvent.click(departure);
    expect(await screen.findByRole("heading", { name: "Live trip tracking" })).toBeInTheDocument();
    expect(await screen.findByText("Capacity: Low Occupancy")).toBeInTheDocument();
    expect(window.location.pathname).toBe(`/trips/${tripId}`);

    fireEvent.click(screen.getByRole("button", { name: "← Back" }));
    expect(await screen.findByLabelText("From stop")).toHaveAttribute("data-value", "origin-stop");
    expect(screen.getByLabelText("To stop")).toHaveAttribute("data-value", "destination-stop");
    expect(screen.getByLabelText("Date")).toHaveAttribute("data-value", "2026-12-02");
    expect(await screen.findByRole("list", { name: "Direct departures" })).toBeInTheDocument();
  });

  it("allows retrying a failed lookup and keeps an empty result on the chosen date", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    let attempts = 0;
    vi.stubGlobal("fetch", vi.fn((url) => {
      if (url === "/api/stops") return jsonResponse(stops);
      if (networkResponse(url)) return networkResponse(url);
      if (typeof url === "string" && url.includes("/schedules?")) {
        return ++attempts === 1 ? jsonResponse({}, 503) : jsonResponse({
          stop_id: "origin-stop", service_date: "2026-12-02", available_dates: ["2026-12-03"], is_demo: false, schedules: [],
        });
      }
      return jsonResponse({}, 503);
    }));

    render(<App />);
    pickDate(await screen.findByLabelText("Date"), "2026-12-02");
    pickTime("Leave at", "");
    await screen.findByLabelText("From line");
    pickStop("From", "origin-stop");
    pickStop("To", "destination-stop");
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    expect(await screen.findByText("Could not load departures.")).toBeInTheDocument();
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
    const link = await screen.findByRole("link", { name: "Staff inspection" });
    expect(link).toHaveAttribute("href", route);
    fireEvent.click(link);
    expect(await screen.findByRole("heading", { name: "Staff inspection" })).toBeVisible();
    expect(link).toHaveAttribute("aria-current", "page");
    fireEvent.click(screen.getByRole("button", { name: "Home" }));
    expect(await screen.findByRole("heading", { name: "Where are you going today?" })).toBeVisible();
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
    expect(await screen.findByRole("heading", { name: "Where are you going today?" })).toBeVisible();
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

describe("Site chrome and role-aware navigation (spec 017, SH-04..06, SH-09)", () => {
  function stubSession(role) {
    let current = role;
    vi.stubGlobal("fetch", vi.fn(async (url) => {
      if (url === "/api/auth/session") {
        return current ? Response.json({ user_id: `${current}-1`, role: current }) : new Response(null, { status: 401 });
      }
      return Response.json([]);
    }));
    return { end: () => { current = null; } };
  }
  const nav = () => within(screen.getByRole("navigation", { name: "Main" }));
  const footer = () => within(screen.getByRole("contentinfo"));

  it("shows the design hero with the trip search and no M1 placeholder", async () => {
    stubSession(null);
    render(<App />);
    expect(screen.getByRole("heading", { level: 1, name: /Coimbra to Lousã/ })).toBeVisible();
    expect(await screen.findByRole("heading", { name: "Where are you going today?" })).toBeVisible();
    expect(screen.queryByText(/Backend says/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "See the lines" }));
    expect(await screen.findByRole("heading", { name: "The lines, stop by stop" })).toBeVisible();
  });

  it("shows guests the public pages and sign-in actions for tickets (SR-01)", async () => {
    stubSession(null);
    render(<App />);
    await nav().findByRole("button", { name: "Sign in" });
    for (const page of ["Home", "Lines", "Map", "Network"]) {
      expect(nav().getByRole("button", { name: page, exact: true })).toBeVisible();
    }
    for (const page of ["Tickets", "Wallet"]) {
      expect(nav().queryByRole("button", { name: page })).toBeNull();
    }
    expect(await nav().findByRole("button", { name: "Buy ticket" })).toBeVisible();
    expect(screen.queryByRole("link", { name: "Staff inspection" })).toBeNull();
    expect(footer().getByRole("link", { name: "Fares" })).toHaveAttribute("href", "/sign-in?return=tickets");
    expect(footer().getByRole("link", { name: "My tickets" })).toHaveAttribute("href", "/sign-in?return=wallet");
    expect(footer().getByRole("link", { name: "Sign in or sign up" })).toBeVisible();
  });

  it("adds the ticket pages for a passenger and marks the current page", async () => {
    stubSession("PASSENGER");
    render(<App />);
    fireEvent.click(await nav().findByRole("button", { name: "Buy ticket" }));
    expect(nav().getByRole("button", { name: "Tickets" })).toHaveAttribute("aria-current", "page");
    expect(nav().getByRole("button", { name: "Home" })).not.toHaveAttribute("aria-current");
    expect(nav().getByRole("button", { name: "Wallet" })).toBeVisible();
    expect(screen.queryByRole("link", { name: "Staff inspection" })).toBeNull();
    fireEvent.click(footer().getByRole("link", { name: "My tickets" }));
    expect(nav().getByRole("button", { name: "Wallet" })).toHaveAttribute("aria-current", "page");
  });

  it("returns home and hides the ticket pages when the passenger session ends", async () => {
    const session = stubSession("PASSENGER");
    render(<App />);
    fireEvent.click(await nav().findByRole("button", { name: "Wallet" }));
    session.end();
    await act(async () => window.dispatchEvent(new Event("focus")));
    expect(nav().queryByRole("button", { name: "Wallet" })).toBeNull();
    expect(nav().getByRole("button", { name: "Home" })).toHaveAttribute("aria-current", "page");
    expect(screen.getByRole("heading", { level: 1, name: /Coimbra to Lousã/ })).toBeVisible();
  });

  it("shows Staff inspection but not the ticket pages to staff", async () => {
    stubSession("STAFF");
    render(<App />);
    expect(await screen.findByRole("link", { name: "Staff inspection" })).toBeVisible();
    expect(nav().queryByRole("button", { name: "Tickets" })).toBeNull();
    expect(nav().queryByRole("button", { name: "Buy ticket" })).toBeNull();
    expect(footer().getByRole("link", { name: "Validations" })).toBeVisible();
  });

  it("toggles the mobile menu and closes it after choosing a page", async () => {
    stubSession(null);
    render(<App />);
    const menu = screen.getByRole("button", { name: "Menu" });
    expect(menu).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(menu);
    expect(menu).toHaveAttribute("aria-expanded", "true");
    expect(document.getElementById("main-links")).toHaveClass("open");
    fireEvent.click(nav().getByRole("button", { name: "Map" }));
    expect(menu).toHaveAttribute("aria-expanded", "false");
    expect(await screen.findByRole("heading", { name: "Network map" })).toBeVisible();
  });
});

describe("Sign-in return (SR-01–SR-05)", () => {
  const fares = [
    { id: "single", name: "Bilhete Simples", price_cents: 150, validity_hours: 2, max_journeys: 1 },
    { id: "monthly", name: "Passe Mensal", price_cents: 3000, validity_hours: 720, max_journeys: null },
  ];

  function stub({ initial = null, loginRole = "PASSENGER", rejectFirst = false } = {}) {
    let role = initial;
    let rejected = false;
    const fetchMock = vi.fn(async (url) => {
      if (url === "/api/auth/session") return role ? Response.json({ user_id: "session-user", role }) : new Response(null, { status: 401 });
      if (url === "/api/auth/csrf") return Response.json({ csrf_token: "test" });
      if (url === "/api/auth/login") {
        if (rejectFirst && !rejected) {
          rejected = true;
          return Response.json({ error: "invalid_credentials" }, { status: 401 });
        }
        role = loginRole;
        return Response.json({ user_id: "session-user", role });
      }
      if (url === "/api/ticketing/ticket-types") return Response.json(fares);
      return Response.json([]);
    });
    vi.stubGlobal("fetch", fetchMock);
    return fetchMock;
  }

  async function login() {
    const form = await screen.findByRole("region", { name: "Sign in" });
    fireEvent.change(within(form).getByLabelText("Email address"), { target: { value: "p@example.test" } });
    fireEvent.change(within(form).getByLabelText("Password"), { target: { value: "local test password" } });
    fireEvent.click(within(form).getByRole("button", { name: "Sign in" }));
  }

  it("resumes the chosen fare after a failed sign-in without purchasing it", async () => {
    const fetchMock = stub({ rejectFirst: true });
    render(<App />);
    const fare = (await screen.findByRole("heading", { name: "Monthly Pass" })).closest("li");
    fireEvent.click(within(fare).getByRole("button", { name: "Sign in to buy" }));
    expect(window.location.pathname + window.location.search).toBe("/sign-in?return=tickets&ticket_type_id=monthly");
    await login();
    expect(await screen.findByRole("alert")).toHaveTextContent("incorrect");
    expect(window.location.search).toContain("ticket_type_id=monthly");
    await login();
    const selected = await screen.findByText("Selected ticket");
    expect(selected.closest("li")).toHaveTextContent("Monthly Pass");
    expect(window.location.pathname + window.location.search).toBe("/tickets?ticket_type_id=monthly");
    expect(fetchMock.mock.calls.some(([path]) => path === "/api/ticketing/tickets")).toBe(false);
  });

  it("takes a visitor from My tickets to Wallet after login", async () => {
    stub();
    render(<App />);
    fireEvent.click(await screen.findByRole("link", { name: "My tickets" }));
    expect(window.location.search).toBe("?return=wallet");
    await login();
    expect(await screen.findByRole("heading", { name: "My wallet" })).toBeVisible();
    expect(window.location.pathname).toBe("/wallet");
  });

  it("restores a saved selection on reload without another login", async () => {
    stub({ initial: "PASSENGER" });
    window.history.replaceState(null, "", "/sign-in?return=tickets&ticket_type_id=single");
    render(<App />);
    expect((await screen.findByText("Selected ticket")).closest("li")).toHaveTextContent("Single Ticket");
    expect(window.location.pathname).toBe("/tickets");
  });

  it("does not enter the ticket store when a staff member signs in", async () => {
    stub({ loginRole: "STAFF" });
    window.history.replaceState(null, "", "/sign-in?return=tickets&ticket_type_id=monthly");
    render(<App />);
    await login();
    expect(await screen.findByText("Signed in as a staff member.")).toBeVisible();
    expect(screen.getByRole("alert")).toHaveTextContent("passenger account");
    expect(window.location.pathname).toBe("/account");
    expect(screen.queryByText("Selected ticket")).toBeNull();
  });

  it("ignores a return destination outside the allowed pages", async () => {
    stub({ initial: "PASSENGER" });
    window.history.replaceState(null, "", "/sign-in?return=https%3A%2F%2Fexample.test");
    render(<App />);
    expect(await screen.findByText("Signed in as a passenger.")).toBeVisible();
    expect(window.location.pathname).toBe("/account");
  });
});

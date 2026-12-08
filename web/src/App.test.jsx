import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "./App.jsx";

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

describe("App (WS-05, NFR1)", () => {
  it("keeps the rest of the app working when Ticketing is down", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    vi.stubGlobal(
      "fetch",
      vi.fn((url) =>
        String(url).startsWith("/api/ticketing")
          ? Promise.reject(new TypeError("Failed to fetch"))
          : Promise.resolve(new Response(JSON.stringify({ status: "ok", message: "hi" }))),
      ),
    );
    render(<App />);
    fireEvent.click(screen.getByRole("button", { name: "Tickets" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Tickets are temporarily unavailable");
    fireEvent.click(screen.getByRole("button", { name: "Home", exact: true }));
    expect(await screen.findByText("hi")).toBeInTheDocument();
  });

  it("navigates to TripTrackingPage from the Live Trip Tracking form and returns home", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    vi.stubGlobal(
      "fetch",
      vi.fn((url) => {
        const s = String(url);
        if (s.includes("/api/trips/")) {
          return Promise.resolve(
            new Response(
              JSON.stringify({
                id: "trip-2026-12-02-L1-0805",
                line_id: "L1",
                status: "ON_TIME",
                disruption: null,
                stops: [],
              }),
              { status: 200, headers: { "Content-Type": "application/json" } },
            ),
          );
        }
        if (s.includes("/api/occupancy/")) {
          return Promise.resolve(
            new Response(
              JSON.stringify({
                trip_instance_id: "trip-2026-12-02-L1-0805",
                current_occupancy: 12,
                max_capacity: 80,
                status: "LOW",
              }),
              { status: 200, headers: { "Content-Type": "application/json" } },
            ),
          );
        }
        return Promise.resolve(new Response(JSON.stringify({ status: "ok", message: "hi" })));
      }),
    );

    render(<App />);
    fireEvent.change(screen.getByLabelText("Trip Instance ID"), {
      target: { value: "trip-2026-12-02-L1-0805" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Track Trip" }));

    expect(await screen.findByRole("heading", { name: "Trip trip-2026-12-02-L1-0805" })).toBeInTheDocument();
    expect(screen.getByTestId("capacity-badge")).toHaveTextContent("Capacity: Low Occupancy");

    fireEvent.click(screen.getByRole("button", { name: "← Back" }));
    expect(await screen.findByRole("heading", { name: "Live Trip Tracking" })).toBeInTheDocument();
  });
});

describe("Staff inspection route (S18-01)", () => {
  const route = "#/staff/inspection";

  function sessionResponse(role) {
    return role ? Response.json({ user_id: "staff-test", role }) : new Response(null, { status: 401 });
  }

  function mockStaffSession(fetch = () => Response.json({ status: "ok", message: "hi" })) {
    vi.stubGlobal("fetch", vi.fn(async (url, options) =>
      url === "/api/auth/session" ? sessionResponse("STAFF") : fetch(url, options),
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
    expect(await screen.findByRole("heading", { name: "Trip trip-1" })).toBeVisible();

    fireEvent.click(screen.getByRole("link", { name: "Staff inspection" }));
    expect(await screen.findByRole("heading", { name: "Staff inspection" })).toBeVisible();
    expect(screen.queryByRole("heading", { name: "Trip trip-1" })).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Home" }));
    expect(await screen.findByRole("heading", { name: "Live Trip Tracking" })).toBeVisible();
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

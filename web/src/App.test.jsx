import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "./App.jsx";

afterEach(() => vi.unstubAllGlobals());

describe("App (WS-05, NFR1)", () => {
  it("keeps the rest of the app working when Ticketing is down", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    vi.stubGlobal(
      "fetch",
      vi.fn((url) =>
        String(url).startsWith("/ticketing")
          ? Promise.reject(new TypeError("Failed to fetch"))
          : Promise.resolve(new Response(JSON.stringify({ status: "ok", message: "hi" }))),
      ),
    );
    render(<App />);
    fireEvent.click(screen.getByRole("button", { name: "Bilhetes" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Bilhetes temporariamente indisponíveis");
    fireEvent.click(screen.getByRole("button", { name: "Início" }));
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
                tripInstanceId: "trip-2026-12-02-L1-0805",
                lineId: "L1",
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
                tripInstanceId: "trip-2026-12-02-L1-0805",
                currentOccupancy: 12,
                maxCapacity: 80,
                occupancyPercentage: 15,
                capacityStatus: "LOW",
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

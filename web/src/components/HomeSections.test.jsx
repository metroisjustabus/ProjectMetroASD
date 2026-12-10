import { fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { lineStatus } from "../lineSchedule.js";
import HomeSections from "./HomeSections.jsx";

// Spec 017 (SH-14): home sections fed by the public Core API.
const lines = [
  { id: "l1", code: "L1", name: "Linha Azul", is_active: true },
  { id: "l2", code: "L2", name: "Linha Vermelha", is_active: true },
  { id: "l4", code: "L4", name: "Linha do Hospital", is_active: false },
];
const stops = (a, b) => [{ id: a, code: a, name: a, zone: "Z1", sequence_order: 1 }, { id: b, code: b, name: b, zone: "Z1", sequence_order: 2 }];
const trip = (time, status = "NORMAL") => ({ departure_time: `${time}:00`, direction: "OUTBOUND", status });
const tripsByLine = {
  l1: [trip("06:30"), trip("07:00"), trip("07:30")],
  l2: [trip("07:00", "DELAYED"), trip("08:00", "CANCELLED"), trip("09:00")],
};
const fares = [{ id: "t1", name: "Bilhete Simples", price_cents: 150, validity_hours: 2, max_journeys: 1 }];

function stub({ fares: fareResponse = fares } = {}) {
  vi.stubGlobal("fetch", vi.fn(async (url) => {
    if (url === "/api/lines") return Response.json(lines);
    const lineStops = /^\/api\/lines\/(\w+)\/stops$/.exec(url);
    if (lineStops) return Response.json(lineStops[1] === "l4" ? stops("República", "Pediátrico") : stops("Coimbra-B", "Serpins"));
    if (url.startsWith("/api/trips?")) return Response.json(tripsByLine[new URLSearchParams(url.split("?")[1]).get("line_id")]);
    if (url === "/api/ticketing/ticket-types") return fareResponse ? Response.json(fareResponse) : new Response(null, { status: 503 });
    return new Response(null, { status: 404 });
  }));
}

afterEach(() => vi.unstubAllGlobals());

describe("lineStatus (FR5, FR7, FR8)", () => {
  it("reports cancellations first, then delays, and always as text", () => {
    expect(lineStatus(lines[1], tripsByLine.l2)).toEqual({ tone: "bad", label: "1 trip cancelled", detail: "1 trip delayed" });
    expect(lineStatus(lines[0], tripsByLine.l1)).toEqual({ tone: "ok", label: "Running", detail: "Every 30 min" });
    expect(lineStatus(lines[2], undefined).label).toBe("Under construction");
    expect(lineStatus(lines[0], []).label).toBe("No service today");
    expect(lineStatus(lines[0], null).label).toBe("Status unavailable");
  });
});

describe("Home sections (SH-14)", () => {
  it("shows the status of every line from today's trips", async () => {
    stub();
    render(<HomeSections session={null} onSelectPage={() => {}} date="2026-12-09" />);
    const ribbon = await screen.findByRole("region", { name: "Line status today" });
    expect(await within(ribbon).findByText("Running")).toBeVisible();
    expect(ribbon).toHaveTextContent("Blue Line · Every 30 min");
    expect(ribbon).toHaveTextContent("1 trip cancelledRed Line · 1 trip delayed");
    expect(ribbon).toHaveTextContent("Under constructionHospital Line · Not in service yet");
  });

  it("opens the Lines page on the chosen line", async () => {
    stub();
    const onSelectPage = vi.fn();
    render(<HomeSections session={null} onSelectPage={onSelectPage} date="2026-12-09" />);
    const card = await screen.findByRole("button", { name: /Red Line/ });
    expect(card).toHaveTextContent("Coimbra-B ⟷ Serpins");
    fireEvent.click(card);
    expect(onSelectPage).toHaveBeenCalledWith("lines", { line: "L2" });
  });

  it("explains how it works and offers the fares by role", async () => {
    stub();
    const onSelectPage = vi.fn();
    const { rerender } = render(<HomeSections session={null} onSelectPage={onSelectPage} date="2026-12-09" />);
    expect(screen.getByRole("heading", { name: "How it works" })).toBeVisible();
    expect(screen.getAllByRole("heading", { level: 3 }).map((h) => h.textContent)).toEqual(
      expect.arrayContaining(["Buy on your phone", "Validate when you board", "Follow your bus"]));
    fireEvent.click(await screen.findByRole("button", { name: "Sign in to buy" }));
    expect(onSelectPage).toHaveBeenCalledWith("tickets", { ticketTypeId: "t1" });

    rerender(<HomeSections session={{ userId: "p", role: "PASSENGER" }} onSelectPage={onSelectPage} date="2026-12-09" />);
    fireEvent.click(await screen.findByRole("button", { name: "Buy" }));
    expect(onSelectPage).toHaveBeenCalledWith("tickets", { ticketTypeId: "t1" });

    rerender(<HomeSections session={{ userId: "s", role: "STAFF" }} onSelectPage={onSelectPage} date="2026-12-09" />);
    expect(screen.queryByRole("button", { name: /Buy/ })).toBeNull();
  });

  it("keeps the home working when Ticketing is down (NFR1)", async () => {
    stub({ fares: null });
    render(<HomeSections session={null} onSelectPage={() => {}} date="2026-12-09" />);
    expect(await screen.findByText("Fares are temporarily unavailable.")).toBeVisible();
    expect(await screen.findByRole("region", { name: "Line status today" })).toBeVisible();
  });
});

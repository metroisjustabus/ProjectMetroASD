import { fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { departureSummary } from "../../lineSchedule.js";
import LinesPage from "./LinesPage.jsx";
import NetworkMapPage from "./NetworkMapPage.jsx";

// Spec 017 (SH-10, SH-11): lines and map read from the Core API.
const stop = (code, name, zone = "Z1") => ({ id: code.toLowerCase(), code, name, zone });
const lines = [
  { id: "l1", code: "L1", name: "Linha Azul", is_active: true },
  { id: "l3", code: "L3", name: "Linha Verde", is_active: true },
  { id: "l4", code: "L4", name: "Linha do Hospital", is_active: false },
];
const stopsByLine = {
  l1: [stop("STOP_01", "Coimbra-B"), stop("STOP_05", "Aeminium"), stop("STOP_06", "Portagem"), stop("STOP_33", "Serpins", "Z3")],
  l3: [stop("STOP_01", "Coimbra-B"), stop("STOP_05", "Aeminium"), stop("STOP_37", "República")],
  l4: [stop("STOP_37", "República"), stop("STOP_38", "Sereia"), stop("STOP_99", "Unmapped")],
};
const trips = [
  { departure_time: "06:30:00", direction: "OUTBOUND" },
  { departure_time: "07:00:00", direction: "OUTBOUND" },
  { departure_time: "07:30:00", direction: "OUTBOUND" },
  { departure_time: "22:30:00", direction: "OUTBOUND" },
  { departure_time: "05:00:00", direction: "INBOUND" },
];

function stubCore({ failLines = false } = {}) {
  const fetch = vi.fn(async (url) => {
    if (url === "/api/lines") return failLines ? new Response(null, { status: 503 }) : Response.json(lines);
    const lineStops = /^\/api\/lines\/(\w+)\/stops$/.exec(url);
    if (lineStops) return Response.json(stopsByLine[lineStops[1]].map((s, i) => ({ ...s, sequence_order: i + 1 })));
    if (url.startsWith("/api/trips?")) return Response.json(trips);
    return new Response(null, { status: 404 });
  });
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

afterEach(() => vi.unstubAllGlobals());

describe("departureSummary", () => {
  it("uses outbound trips for first, last and the most common interval", () => {
    expect(departureSummary(trips)).toEqual({ first: "06:30", last: "22:30", interval: 30 });
    expect(departureSummary([])).toBeNull();
  });
});

describe("Lines page (SH-10)", () => {
  it("shows one tab per line and the diagram data of the selected line", async () => {
    const fetch = stubCore();
    render(<LinesPage date="2026-12-09" />);
    const tabs = await screen.findByRole("tablist", { name: "Lines" });
    expect(within(tabs).getAllByRole("tab").map((t) => t.textContent)).toEqual(["L1Blue Line", "L3Green Line", "L4Hospital Line"]);
    const panel = screen.getByRole("tabpanel", { name: "Blue Line" });
    expect(panel).toHaveTextContent("Coimbra-B ⟷ Serpins");
    expect(panel).toHaveTextContent("4stops");
    expect(await within(panel).findByText("06:30–22:30")).toBeVisible();
    expect(panel).toHaveTextContent("30 minbetween buses");
    const list = within(panel).getByRole("list", { name: "Stops of the Blue Line" });
    expect(within(list).getAllByRole("listitem").map((li) => li.textContent)).toEqual([
      "Coimbra-B, Zone 1, change to L3",
      "Aeminium, Zone 1, change to L3",
      "Portagem, Zone 1",
      "Serpins, Zone 3",
    ]);
    expect(fetch).toHaveBeenCalledWith("/api/trips?date=2026-12-09&line_id=l1", expect.anything());
  });

  it("marks an inactive line as under construction without asking for its trips", async () => {
    const fetch = stubCore();
    render(<LinesPage date="2026-12-09" />);
    fireEvent.click(await screen.findByRole("tab", { name: /Hospital Line/ }));
    expect(screen.getByRole("tab", { name: /Hospital Line/ })).toHaveAttribute("aria-selected", "true");
    expect(screen.getByRole("tabpanel", { name: "Hospital Line" })).toHaveTextContent("Under construction");
    expect(fetch).not.toHaveBeenCalledWith(expect.stringContaining("line_id=l4"), expect.anything());
  });

  it("shows an error with a retry when the Core is unavailable", async () => {
    stubCore({ failLines: true });
    render(<LinesPage date="2026-12-09" />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Could not load the lines.");
    stubCore();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByRole("tablist", { name: "Lines" })).toBeVisible();
  });
});

describe("Network map (SH-11)", () => {
  it("draws every mapped stop of the API lines and keeps the full list for screen readers", async () => {
    stubCore();
    const { container } = render(<NetworkMapPage />);
    expect(await screen.findByRole("img", { name: "Schematic map of lines L1, L3, L4" })).toBeVisible();
    const drawn = [...container.querySelectorAll("[data-stop]")].map((g) => g.dataset.stop).sort();
    expect(drawn).toEqual(["STOP_01", "STOP_05", "STOP_06", "STOP_33", "STOP_37", "STOP_38"]);
    expect(within(screen.getByRole("region", { name: "Hospital Line" })).getByText("Unmapped")).toBeInTheDocument();
    expect(container.querySelector(".map-legend").parentElement.parentElement).toHaveTextContent("L4 Hospital Line (future)");
  });
});

it("preserves an edited line name and lists new stops without fabricating schematic positions", async () => {
  const newStop = { id: "new", code: "NEW_A", name: "New interchange", sequence_order: 2, zone: "Z1" };
  vi.stubGlobal("fetch", vi.fn(async url => {
    if (url === "/api/lines") return Response.json([{id:"new-line",code:"L5",name:"New route",color:"#123456",is_active:true}]);
    if (url === "/api/lines/new-line/stops") return Response.json([{id:"hub",code:"STOP_05",name:"Aeminium",sequence_order:1,zone:"Z1"},newStop]);
    return Response.json([]);
  }));
  const {container}=render(<NetworkMapPage/>);
  const other=await screen.findByRole("region",{name:"Stops not shown on the schematic"});
  expect(other).toHaveTextContent("New route");
  expect(other).toHaveTextContent("New interchange");
  expect(container.querySelector('[data-stop="NEW_A"]')).toBeNull();
});

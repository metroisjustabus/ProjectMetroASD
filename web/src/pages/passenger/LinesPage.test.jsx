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

function stubCore({ failLines = false, routes = stopsByLine } = {}) {
  const fetch = vi.fn(async (url) => {
    if (url === "/api/lines") return failLines ? new Response(null, { status: 503 }) : Response.json(lines);
    const lineStops = /^\/api\/lines\/(\w+)\/stops$/.exec(url);
    if (lineStops) return Response.json(routes[lineStops[1]].map((s, i) => ({ ...s, sequence_order: i + 1 })));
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

const newStop = stop("NEW_A", "New interchange");
const effectiveRoutes = {
  ...stopsByLine,
  l1: stopsByLine.l1.map(s => s.code === "STOP_05" ? { ...s, name: "Aeminium Centre" } : s),
  l3: [stopsByLine.l3[0], newStop, { ...stopsByLine.l3[1], name: "Aeminium Centre" }],
};

function marker(container, code) {
  return container.querySelector(`[data-stop="${code}"]`);
}

describe("Network map (SH-11)", () => {
  it("uses fresh routes for markers, labels, connections and the accessible list", async () => {
    stubCore();
    const before = render(<NetworkMapPage />);
    const mapName = "Schematic map of lines L1, L3, L4";
    await screen.findByRole("img", { name: mapName });
    expect(marker(before.container, "STOP_37").querySelector("rect")).toBeInTheDocument();
    expect(marker(before.container, "STOP_05")).toHaveTextContent("Aeminium");
    expect(marker(before.container, "NEW_A")).toBeNull();
    before.unmount();

    const fetch = stubCore({ routes: effectiveRoutes });
    const { container } = render(<NetworkMapPage />);
    const map = await screen.findByRole("img", { name: mapName });
    const newMark = marker(map, "NEW_A");
    expect(newMark.querySelector("text")).toHaveTextContent("New interchange");
    const circle = newMark.querySelector("circle");
    const newPoint = `${circle.getAttribute("cx")},${circle.getAttribute("cy")}`;
    const route = map.querySelector('polyline[data-line="L3"]');
    expect(route.getAttribute("points").split(" ")).toEqual(["80,90", newPoint, "400,200"]);
    expect(marker(map, "STOP_05").querySelector("text")).toHaveTextContent("Aeminium Centre");
    expect(marker(map, "STOP_01").querySelector("rect")).toHaveAttribute("x", "69");
    expect(marker(map, "STOP_37").querySelector("circle")).toHaveAttribute("stroke", "var(--L4)");
    const hospitalPath = map.querySelector('polyline[data-line="L4"]');
    expect(hospitalPath.getAttribute("points").split(" ")).toContain("330,480");
    expect(marker(map, "STOP_99").querySelector("circle")).toBeInTheDocument();
    const green = within(screen.getByRole("region", { name: "Green Line" }));
    expect(green.getAllByRole("listitem").map(item => item.textContent)).toEqual([
      "Coimbra-B", "New interchange", "Aeminium Centre",
    ]);
    const hospital = within(screen.getByRole("region", { name: "Hospital Line" }));
    expect(hospital.getByText("República")).toBeInTheDocument();
    expect(hospital.getByText("Unmapped")).toBeInTheDocument();
    expect(container.querySelector(".map-legend").parentElement.parentElement).toHaveTextContent("L4 Hospital Line (future)");
    expect(fetch).toHaveBeenCalledWith("/api/lines/l3/stops", expect.objectContaining({ cache: "no-store" }));
  });

  it("routes around a removed marker even when it lies on the straight segment", async () => {
    const hub = stop("STOP_05", "Aeminium");
    const shared = stop("STOP_34", "Loja do Cidadão");
    const next = stop("STOP_35", "Câmara");
    stubCore({ routes: { l1: [hub, shared, next], l3: [hub, next], l4: [] } });
    render(<NetworkMapPage />);
    const map = await screen.findByRole("img", { name: /Schematic map/ });
    expect(marker(map, "STOP_34").querySelector("circle")).toHaveAttribute("cy", "290");
    expect(map.querySelector('[data-line="L1"]')).toHaveAttribute("points", "400,200 400,290 400,350");
    expect(map.querySelector('[data-line="L3"]')).toHaveAttribute("points", "400,200 364,290 400,350");
  });

  it("draws an entirely new route with no schematic anchors", async () => {
    const nextStop = stop("NEW_B", "New terminal");
    vi.stubGlobal("fetch", vi.fn(async url => Response.json(url === "/api/lines"
      ? [{ id: "new-line", code: "L5", name: "New route", color: "#123456", is_active: true }]
      : [newStop, nextStop].map((s, i) => ({ ...s, sequence_order: i + 1 })))));
    render(<NetworkMapPage />);
    const map = await screen.findByRole("img", { name: "Schematic map of lines L5" });
    const points = [newStop, nextStop].map(s => {
      const group = marker(map, s.code);
      expect(group.querySelector("text")).toHaveTextContent(s.name);
      const circle = group.querySelector("circle");
      expect(circle).toHaveAttribute("stroke", "#123456");
      return `${circle.getAttribute("cx")},${circle.getAttribute("cy")}`;
    });
    expect(map.querySelector("polyline")).toHaveAttribute("points", points.join(" "));
    expect(within(screen.getByRole("region", { name: "New route" })).getAllByRole("listitem")).toHaveLength(2);
  });
});

it("reads the effective route independently in the line diagram and accessible list", async () => {
  stubCore();
  const before = render(<LinesPage initialLine="L3" />);
  const old = await screen.findByRole("tabpanel", { name: "Green Line" });
  expect(marker(old, "STOP_37").querySelector("rect")).toBeInTheDocument();
  expect(marker(old, "NEW_A")).toBeNull();
  before.unmount();

  const fetch = stubCore({ routes: effectiveRoutes });
  render(<LinesPage initialLine="L3" />);
  const green = await screen.findByRole("tabpanel", { name: "Green Line" });
  const diagram = green.querySelector(".strip svg");
  const mark = marker(diagram, "NEW_A");
  expect(mark.querySelector("text")).toHaveTextContent("New interchange");
  expect(marker(diagram, "STOP_05").querySelector("text")).toHaveTextContent("Aeminium Centre");
  expect(marker(diagram, "STOP_37")).toBeNull();
  const track = diagram.querySelector('line[data-line="L3"]');
  const circle = mark.querySelector("circle");
  expect(circle.getAttribute("cy")).toBe(track.getAttribute("y1"));
  expect(Number(circle.getAttribute("cx"))).toBeGreaterThan(Number(track.getAttribute("x1")));
  expect(Number(circle.getAttribute("cx"))).toBeLessThan(Number(track.getAttribute("x2")));
  const list = within(green).getByRole("list", { name: "Stops of the Green Line" });
  expect(within(list).getAllByRole("listitem").map(item => item.textContent)).toEqual([
    "Coimbra-B, Zone 1, change to L1",
    "New interchange, Zone 1",
    "Aeminium Centre, Zone 1, change to L1",
  ]);
  fireEvent.click(screen.getByRole("tab", { name: /Hospital Line/ }));
  const hospital = screen.getByRole("tabpanel", { name: "Hospital Line" });
  expect(marker(hospital, "STOP_37").querySelector("circle")).toBeInTheDocument();
  expect(within(hospital).getByRole("list")).toHaveTextContent("República, Zone 1Sereia");
  expect(fetch).toHaveBeenCalledWith("/api/lines/l3/stops", expect.objectContaining({ cache: "no-store" }));
});

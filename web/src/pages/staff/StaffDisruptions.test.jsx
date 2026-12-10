import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "../../App.jsx";

// Spec 028 (SD-01…SD-08).
const lines = [
  { id: "l1", code: "L1", name: "Blue Line" },
  { id: "l2", code: "L2", name: "Yellow Line" },
];
const stops = [
  { id: "s1", name: "Coimbra-B" }, { id: "s2", name: "Aeminium" }, { id: "s3", name: "Portagem" },
];
const at = (minutes) => new Date(Date.UTC(2026, 11, 9, 8, minutes)).toISOString().replace(".000", "");
const trip = (status = "NORMAL", delay = 0, effect) => ({
  trip_instance_id: "trip-1", status, delay_minutes: delay,
  stops: ["s1", "s2", "s3"].map((stop, i) => ({
    id: `occ-${i + 1}`, stop_id: stop, sequence_order: i + 1, status: "SERVED",
    scheduled_arrival: at(30 + i * 10),
    estimated_arrival: at(30 + i * 10 + delay),
    ...(effect && i >= 1 ? { service_effect: effect } : {}),
  })),
});
const history = (disruptions = [], current = "") => ({ trip_instance_id: "trip-1", current_disruption_id: current, disruptions });
const cancellation = (extra = {}) => ({
  id: "d-1", type: "CANCELLATION", status: "ACTIVE", trip_instance_id: "trip-1", first_stop_schedule_id: "occ-2",
  description: "Road closed", start_time: "2026-12-09T08:00:00Z", ...extra,
});

function stubCore(state) {
  const calls = [];
  const fetch = vi.fn(async (url, options = {}) => {
    calls.push({ url, method: options.method ?? "GET", body: options.body && JSON.parse(options.body), headers: options.headers });
    if (url === "/api/auth/session") return Response.json({ user_id: "staff-1", role: "STAFF" });
    if (url === "/api/auth/csrf") return Response.json({ csrf_token: "csrf-1" });
    if (url === "/api/lines") return Response.json(lines);
    if (url === "/api/stops") return Response.json(stops);
    if (url.startsWith("/api/trips?")) {
      return Response.json([{ id: "trip-1", line_id: "l1", departure_time: "08:30", direction: "OUTBOUND", status: state.trip.status }]);
    }
    if (url === "/api/trips/trip-1/stop-schedules") return Response.json(state.trip);
    if (url === "/api/trips/trip-1/disruptions" && options.method !== "POST") return Response.json(state.history);
    if (options.method === "POST") return state.write(url, JSON.parse(options.body));
    return new Response(null, { status: 404 });
  });
  vi.stubGlobal("fetch", fetch);
  return calls;
}

async function openTrip() {
  window.history.replaceState(null, "", "/#/staff/disruptions");
  render(<App />);
  await screen.findByRole("heading", { name: "Disruptions" });
  const tripSelect = await screen.findByRole("combobox", { name: "Trip" });
  await waitFor(() => expect(tripSelect).not.toBeDisabled());
  fireEvent.change(tripSelect, { target: { value: "trip-1" } });
  return screen.findByRole("region", { name: /L1 trip/ });
}

const posts = (calls) => calls.filter((call) => call.method === "POST" && call.url !== "/api/auth/csrf");

afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

describe("Staff disruptions (spec 028)", () => {
  it("is linked for staff and shows the trip stops, state and history", async () => {
    stubCore({ trip: trip(), history: history() });
    const region = await openTrip();
    const nav = within(screen.getByRole("navigation", { name: "Main" }));
    expect(nav.getByRole("link", { name: "Disruptions" })).toHaveAttribute("aria-current", "page");
    expect(nav.getByRole("link", { name: "Staff inspection" })).not.toHaveAttribute("aria-current");
    expect(within(region).getByRole("heading", { name: "L1 trip · On time" })).toBeVisible();
    const rows = within(region).getAllByRole("row");
    expect(rows[1]).toHaveTextContent("1Coimbra-B08:3008:30Served");
    expect(within(region).getByText("No disruptions recorded for this trip.")).toBeVisible();
    const actions = within(region).getByRole("group", { name: "Actions" });
    expect(within(actions).getAllByRole("button").map((b) => b.textContent)).toEqual(["Delay", "Cancel", "Divert"]);
  });

  it("records a delay with the CSRF token and reloads the trip (SD-05, SD-06)", async () => {
    const state = { trip: trip(), history: history() };
    state.write = (url, body) => {
      state.trip = trip("DELAYED", body.delay_minutes);
      return Response.json({ trip_status: "DELAYED", delay_minutes: body.delay_minutes }, { status: 201 });
    };
    const calls = stubCore(state);
    const region = await openTrip();
    fireEvent.click(within(region).getByRole("button", { name: "Delay" }));
    const form = within(region).getByRole("form", { name: "Delay trip" });
    fireEvent.change(within(form).getByLabelText("From stop"), { target: { value: "occ-2" } });
    fireEvent.change(within(form).getByLabelText("Total delay (minutes)"), { target: { value: "10" } });
    fireEvent.change(within(form).getByLabelText("Message to passengers"), { target: { value: "Heavy traffic" } });
    fireEvent.click(within(form).getByRole("button", { name: "Save delay" }));

    expect(await within(region).findByText("Delay saved.")).toBeVisible();
    expect(await within(region).findByRole("heading", { name: "L1 trip · Delayed · 10 min late" })).toBeVisible();
    const [post] = posts(calls);
    expect(post.url).toBe("/api/trips/trip-1/delays");
    expect(post.body).toEqual({ first_stop_schedule_id: "occ-2", delay_minutes: 10, description: "Heavy traffic" });
    expect(new Headers(post.headers).get("X-CSRF-Token")).toBe("csrf-1");
  });

  it("blocks the other actions and the trip choice while a change is saved (SD-09)", async () => {
    const state = { trip: trip(), history: history() };
    let answer;
    state.write = () => new Promise((resolve) => { answer = resolve; });
    const calls = stubCore(state);
    const region = await openTrip();
    fireEvent.click(within(region).getByRole("button", { name: "Delay" }));
    fireEvent.change(within(region).getByLabelText("Message to passengers"), { target: { value: "Traffic" } });
    fireEvent.change(within(region).getByLabelText("Total delay (minutes)"), { target: { value: "5" } });
    fireEvent.click(within(region).getByRole("button", { name: "Save delay" }));

    const controls = () => [
      ...["Delay", "Cancel", "Divert"].map((name) => within(region).getByRole("button", { name })),
      screen.getByRole("combobox", { name: "Line" }), screen.getByRole("combobox", { name: "Trip" }), screen.getByLabelText("Date"),
    ];
    await waitFor(() => expect(answer).toBeDefined());
    for (const control of controls()) expect(control).toBeDisabled();
    fireEvent.click(within(region).getByRole("button", { name: "Cancel" }));
    expect(within(region).queryByRole("form", { name: "Cancel trip" })).toBeNull();

    answer(Response.json({ error: "disruption_conflict", message: "conflict" }, { status: 409 }));
    expect(await within(region).findByRole("alert")).toHaveTextContent("conflict");
    for (const control of controls()) expect(control).toBeEnabled();
    expect(posts(calls)).toHaveLength(1);
  });

  it("diverts to another line with the chosen stops not served (SD-05)", async () => {
    const state = { trip: trip(), history: history() };
    state.write = () => Response.json({}, { status: 201 });
    const calls = stubCore(state);
    const region = await openTrip();
    fireEvent.click(within(region).getByRole("button", { name: "Divert" }));
    const form = within(region).getByRole("form", { name: "Divert trip" });
    const target = within(form).getByLabelText("Diverted to line");
    expect(within(target).queryByRole("option", { name: /L1/ })).toBeNull();
    fireEvent.change(target, { target: { value: "l2" } });
    fireEvent.click(within(form).getByRole("checkbox", { name: "Portagem" }));
    fireEvent.change(within(form).getByLabelText("Message to passengers"), { target: { value: "Works" } });
    fireEvent.click(within(form).getByRole("button", { name: "Save divert" }));
    await within(region).findByText("Divert saved.");
    expect(posts(calls)[0]).toMatchObject({
      url: "/api/trips/trip-1/disruptions",
      body: { type: "DIVERSION", first_stop_schedule_id: "occ-1", description: "Works", destination_line_id: "l2", omitted_stop_schedule_ids: ["occ-3"] },
    });
  });

  it("only offers Resolve for an active cancellation and then Resume (MI-04)", async () => {
    const state = { trip: trip("CANCELLED", 0, "CANCELLED"), history: history([cancellation()], "d-1") };
    state.write = (url, body) => {
      if (url.endsWith("/resolve")) state.history = history([cancellation({ status: "RESOLVED", resolution_outcome: body.outcome, end_time: "2026-12-09T08:20:00Z" })], "d-1");
      return Response.json({});
    };
    const calls = stubCore(state);
    const region = await openTrip();
    expect(within(region).getByText("Road closed")).toBeVisible();
    const actions = within(region).getByRole("group", { name: "Actions" });
    expect(within(actions).getAllByRole("button").map((b) => b.textContent)).toEqual(["Resolve"]);
    fireEvent.click(within(actions).getByRole("button", { name: "Resolve" }));
    fireEvent.click(within(region).getByRole("button", { name: "Save resolve" }));
    await within(region).findByText("Resolve saved.");
    expect(posts(calls)[0]).toMatchObject({ url: "/api/disruptions/d-1/resolve", body: { outcome: "AWAITING_RESUME" } });

    const resume = await within(region).findByRole("button", { name: "Resume" });
    fireEvent.click(resume);
    const form = within(region).getByRole("form", { name: "Resume trip" });
    expect(within(within(form).getByLabelText("First stop still to serve")).getAllByRole("option")).toHaveLength(2);
    fireEvent.change(within(form).getByLabelText("Total delay (minutes)"), { target: { value: "5" } });
    fireEvent.click(within(form).getByRole("button", { name: "Save resume" }));
    await within(region).findByText("Resume saved.");
    expect(posts(calls)[1]).toMatchObject({ url: "/api/disruptions/d-1/resume", body: { first_stop_schedule_id: "occ-2", delay_minutes: 5 } });
  });

  it("shows no action once the outcome is kept", async () => {
    stubCore({ trip: trip("CANCELLED", 0, "CANCELLED"), history: history([cancellation({ status: "RESOLVED", resolution_outcome: "KEEP_OUTCOME" })], "d-1") });
    const region = await openTrip();
    expect(within(region).getByText("No action available: the outcome of this trip is final.")).toBeVisible();
  });

  it("shows the Core message on a conflict and the access message on 403 (SD-01, SD-06)", async () => {
    const state = { trip: trip(), history: history() };
    state.write = () => Response.json({ error: "disruption_conflict", message: "the trip or occurrence does not allow this action" }, { status: 409 });
    stubCore(state);
    let region = await openTrip();
    fireEvent.click(within(region).getByRole("button", { name: "Cancel" }));
    fireEvent.change(within(region).getByLabelText("Message to passengers"), { target: { value: "x" } });
    fireEvent.click(within(region).getByRole("button", { name: "Save cancel" }));
    expect(await within(region).findByRole("alert")).toHaveTextContent("the trip or occurrence does not allow this action");

    state.write = () => Response.json({ error: "forbidden", message: "staff only" }, { status: 403 });
    fireEvent.click(within(region).getByRole("button", { name: "Save cancel" }));
    expect(await screen.findByText("Access denied. A staff account is required.")).toBeVisible();
    region = screen.queryByRole("region", { name: /L1 trip/ });
    expect(region).toBeNull();
  });
});

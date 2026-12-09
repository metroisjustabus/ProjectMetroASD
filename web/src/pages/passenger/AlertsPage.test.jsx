import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "../../App.jsx";
import FollowButton from "../../components/FollowButton.jsx";
import { refreshSession } from "../../auth.js";

// Spec 021 (NP-03…NP-08).
const LINE = "11111111-1111-4111-8111-111111111111";
const STOP = "22222222-2222-4222-8222-222222222222";
const TRIP = "33333333-3333-4333-8333-333333333333";
const lines = [{ id: LINE, code: "L1", name: "Linha Azul", is_active: true }];
const stops = [{ id: STOP, name: "Aeminium" }];

// In-memory Notification behind the Core proxy: one active subscription per target (NFR3).
function stubNotification({ down = false, role = "PASSENGER", notices = [] } = {}) {
  const state = {
    down,
    notices,
    noticesDown: false,
    subs: [{ id: "sub-trip", target_type: "TRIP_INSTANCE", target_id: TRIP, created_at: "2026-12-09T08:00:00Z" }],
    prefs: { notify_delays: true, notify_cancellations: true, notify_diversions: true, channel: "EMAIL", is_default: true },
    writes: [],
  };
  vi.stubGlobal("fetch", vi.fn(async (url, options = {}) => {
    const method = options.method ?? "GET";
    const body = options.body && JSON.parse(options.body);
    if (url === "/api/auth/session") return Response.json({ user_id: "p-1", role });
    if (url === "/api/auth/csrf") return Response.json({ csrf_token: "csrf-1" });
    if (url === "/api/lines") return Response.json(lines);
    if (url === "/api/stops") return Response.json(stops);
    if (url === `/api/trips/${TRIP}`) {
      return Response.json({ id: TRIP, line_id: LINE, stops: [{ name: "Coimbra-B", scheduled_arrival_utc: "2026-12-09T08:30:00Z" }] });
    }
    if (url.startsWith("/api/notification/")) {
      if (state.down) return Response.json({ error: "notification_unavailable" }, { status: 503 });
      if (url === "/api/notification/notifications") {
        if (state.noticesDown) return Response.json({ error: "notification_unavailable" }, { status: 503 });
        return Response.json(state.notices);
      }
      if (method !== "GET") state.writes.push({ method, url, body, csrf: new Headers(options.headers).get("X-CSRF-Token") });
      if (url === "/api/notification/subscriptions" && method === "GET") return Response.json(state.subs);
      if (url === "/api/notification/subscriptions") {
        const existing = state.subs.find((s) => s.target_type === body.target_type && s.target_id === body.target_id);
        if (existing) return Response.json(existing);
        const created = { id: `sub-${state.subs.length + 1}`, ...body, created_at: "2026-12-09T09:00:00Z" };
        state.subs.push(created);
        return Response.json(created, { status: 201 });
      }
      if (url.startsWith("/api/notification/subscriptions/")) {
        state.subs = state.subs.filter((s) => !url.endsWith(s.id));
        return new Response(null, { status: 204 });
      }
      if (url === "/api/notification/preferences" && method === "GET") return Response.json(state.prefs);
      state.prefs = { ...body, is_default: false };
      return Response.json(state.prefs);
    }
    return Response.json([]);
  }));
  return state;
}

async function openAlerts() {
  render(<App />);
  const nav = within(screen.getByRole("navigation", { name: "Main" }));
  fireEvent.click(await nav.findByRole("button", { name: "Alerts" }));
  return screen.findByRole("region", { name: "Alerts" });
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("Alerts page (spec 021)", () => {
  it("lists followed targets by name, follows a stop and unfollows a trip (NP-03, NP-07)", async () => {
    const state = stubNotification();
    const page = await openAlerts();
    const list = await within(page).findByRole("list");
    expect(await within(list).findByText(/L1 · Coimbra-B 08:30/)).toBeVisible();

    fireEvent.change(within(page).getByLabelText("Follow a"), { target: { value: "STOP" } });
    fireEvent.change(within(page).getByLabelText("Stop"), { target: { value: STOP } });
    fireEvent.click(within(page).getByRole("button", { name: "Follow" }));
    expect(await within(page).findByText("Aeminium")).toBeVisible();

    fireEvent.click(within(page).getByRole("button", { name: /Unfollow L1 · Coimbra-B/ }));
    await waitFor(() => expect(within(page).queryByText(/Coimbra-B 08:30/)).toBeNull());
    expect(state.writes.map((w) => [w.method, w.url, w.csrf])).toEqual([
      ["POST", "/api/notification/subscriptions", "csrf-1"],
      ["DELETE", "/api/notification/subscriptions/sub-trip", "csrf-1"],
    ]);
    expect(state.writes[0].body).toEqual({ target_type: "STOP", target_id: STOP });
  });

  it("saves the three kinds of notice together (NP-04)", async () => {
    const state = stubNotification();
    const page = await openAlerts();
    const prefs = await within(page).findByRole("form", { name: "What should we tell you?" });
    fireEvent.click(within(prefs).getByRole("checkbox", { name: "Cancellations" }));
    fireEvent.click(within(prefs).getByRole("button", { name: "Save preferences" }));
    expect(await within(prefs).findByText("Preferences saved.")).toBeVisible();
    expect(state.writes[0]).toMatchObject({
      method: "PUT", url: "/api/notification/preferences",
      body: { notify_delays: true, notify_cancellations: false, notify_diversions: true, channel: "EMAIL" },
    });
    expect(within(prefs).getByRole("checkbox", { name: "Cancellations" })).not.toBeChecked();
  });

  it("shows a recoverable message when Notification is down (NP-06, NFR1)", async () => {
    const state = stubNotification({ down: true });
    const page = await openAlerts();
    const alerts = await within(page).findAllByRole("alert");
    expect(alerts.map((a) => a.textContent).join(" ")).toContain("Alerts are temporarily unavailable");
    state.down = false;
    for (const button of within(page).getAllByRole("button", { name: "Try again" })) fireEvent.click(button);
    expect(await within(page).findByText("You follow")).toBeVisible();
  });
});

describe("Follow button (NP-05)", () => {
  it("follows and unfollows a line for a passenger", async () => {
    const state = stubNotification();
    await refreshSession();
    render(<FollowButton targetType="LINE" targetId={LINE} label="line" />);
    fireEvent.click(await screen.findByRole("button", { name: "Follow line" }));
    const following = await screen.findByRole("button", { name: "Following line ✓" });
    expect(following).toHaveAttribute("aria-pressed", "true");
    fireEvent.click(following);
    await screen.findByRole("button", { name: "Follow line" });
    expect(state.writes.map((w) => w.method)).toEqual(["POST", "DELETE"]);
  });

  it("is hidden for staff and says when alerts are unavailable", async () => {
    stubNotification({ role: "STAFF" });
    await refreshSession();
    const { container, unmount } = render(<FollowButton targetType="LINE" targetId={LINE} label="line" />);
    expect(container).toBeEmptyDOMElement();
    unmount();
    stubNotification({ down: true });
    await refreshSession();
    render(<FollowButton targetType="LINE" targetId={LINE} label="line" />);
    expect(await screen.findByText("Alerts unavailable")).toBeVisible();
  });
});

// Spec 025 (PN-01…PN-05): the passenger's notices on the Alerts page.
describe("Your notices (spec 025)", () => {
  const delayed = {
    id: "n-1", disruption_id: "d-1", title: "Trip delayed", channel: "IN_APP", status: "SENT",
    message: "The 08:30 trip on 2026-12-09 is running 10 minutes late.", created_at: "2026-12-09T08:20:00Z",
  };
  const cancelled = { ...delayed, id: "n-2", title: "Trip cancelled", message: "The 09:00 trip is cancelled.", created_at: "2026-12-09T07:00:00Z" };

  it("shows a notification generated for the passenger with its type, message and Lisbon time", async () => {
    stubNotification({ notices: [delayed, cancelled] });
    const page = await openAlerts();
    const notices = within(await within(page).findByRole("region", { name: "Your notices" }));
    const items = await notices.findAllByRole("listitem");
    expect(items).toHaveLength(2);
    expect(items[0]).toHaveTextContent("Trip delayed");
    expect(items[0]).toHaveTextContent("running 10 minutes late");
    expect(items[0]).toHaveTextContent("09/12/2026, 08:20");
    expect(items[1]).toHaveTextContent("Trip cancelled");
  });

  it("says when there are no notices yet", async () => {
    stubNotification();
    const page = await openAlerts();
    const notices = within(await within(page).findByRole("region", { name: "Your notices" }));
    expect(await notices.findByText(/No notices yet/)).toBeVisible();
  });

  it("keeps the rest of the page when the notices cannot be read, and retries", async () => {
    const state = stubNotification({ notices: [delayed] });
    state.noticesDown = true;
    const page = await openAlerts();
    const notices = within(await within(page).findByRole("region", { name: "Your notices" }));
    expect(await notices.findByRole("alert")).toHaveTextContent("Your notices are temporarily unavailable");
    expect(await within(page).findByText("You follow")).toBeVisible();
    state.noticesDown = false;
    fireEvent.click(notices.getByRole("button", { name: "Try again" }));
    expect(await notices.findByText("Trip delayed")).toBeVisible();
  });
});

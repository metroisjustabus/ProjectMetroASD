import { render, screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../../api/notification.js", async (importOriginal) => ({
  ...(await importOriginal()),
  listMyNotifications: vi.fn(),
}));

import { ApiError, listMyNotifications, ServiceUnavailableError } from "../../api/notification.js";
import click from "../../test/click.js";
import { TOKEN_KEY } from "../../auth.js";
import { fakeToken, loginAs } from "../../test/helpers.js";
import Notifications from "./Notifications.jsx";

// Item shaped as GET /api/notifications in contracts/openapi/notification.yaml (spec 013 + 015).
const DELAY = {
  id: "5b1f8c2e-1a2b-4c3d-8e9f-0a1b2c3d4e5f",
  disruption_id: "9d8c7b6a-5f4e-4d3c-8b2a-1f0e9d8c7b6a",
  type: "DELAY",
  title: "Trip delayed",
  message: "The 08:30 trip on 2026-12-11 is running 10 minutes late.",
  channel: "IN_APP",
  status: "SENT",
  created_at: "2026-12-11T08:21:00Z",
};

beforeEach(() => {
  listMyNotifications.mockReset();
});

describe("Notifications page (spec 015, issue #62)", () => {
  // Issue #62 criterion 4: a notification generated for the passenger appears in the Web App.
  it("shows the passenger's notification with type, title, message and Lisbon date (WN-03)", async () => {
    loginAs("PASSENGER");
    listMyNotifications.mockResolvedValue([DELAY]);
    render(<Notifications />);
    const item = (await screen.findAllByRole("listitem"))[0];
    expect(within(item).getByText("Delay")).toBeInTheDocument();
    expect(within(item).getByRole("heading", { name: "Trip delayed" })).toBeInTheDocument();
    expect(within(item).getByText(DELAY.message)).toBeInTheDocument();
    // 08:21 UTC on 11 December = 08:21 in Lisbon (winter time, UTC+0).
    expect(within(item).getByText(/11\/12\/2026.*08:21/)).toBeInTheDocument();
  });

  it("labels every type, in the order the API returns them", async () => {
    loginAs("PASSENGER");
    const items = ["RESOLVED", "CANCELLATION", "DIVERSION", "DELAY", "SOMETHING_NEW"].map((type, i) => ({
      ...DELAY,
      id: `n${i}`,
      type,
      created_at: "2026-07-01T10:00:00Z",
    }));
    listMyNotifications.mockResolvedValue(items);
    render(<Notifications />);
    const rows = await screen.findAllByRole("listitem");
    expect(rows.map((r) => r.querySelector(".notif-type").textContent)).toEqual([
      "Resolved",
      "Cancellation",
      "Diversion",
      "Delay",
      "Notice",
    ]);
    // 10:00 UTC in July = 11:00 in Lisbon (summer time, MI-09).
    expect(within(rows[0]).getByText(/01\/07\/2026.*11:00/)).toBeInTheDocument();
  });

  it("asks to log in and sends no request without a passenger session (WN-04)", () => {
    render(<Notifications />);
    expect(screen.getByText(/Log in as a passenger/)).toBeInTheDocument();
    expect(listMyNotifications).not.toHaveBeenCalled();
  });

  it("does not load for a STAFF session", () => {
    loginAs("STAFF");
    render(<Notifications />);
    expect(screen.getByText(/Log in as a passenger/)).toBeInTheDocument();
    expect(listMyNotifications).not.toHaveBeenCalled();
  });

  it("shows the loading state, then the empty state", async () => {
    loginAs("PASSENGER");
    let resolve;
    listMyNotifications.mockReturnValue(new Promise((r) => (resolve = r)));
    render(<Notifications />);
    expect(screen.getByText(/Loading notifications/)).toBeInTheDocument();
    resolve([]);
    expect(await screen.findByText("You have no notifications yet.")).toBeInTheDocument();
  });

  it("shows unavailable when Notification is down and retries (NFR1)", async () => {
    loginAs("PASSENGER");
    listMyNotifications.mockRejectedValueOnce(new ServiceUnavailableError()).mockResolvedValueOnce([DELAY]);
    render(<Notifications />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Notifications are temporarily unavailable");
    click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("Trip delayed")).toBeInTheDocument();
    expect(listMyNotifications).toHaveBeenCalledTimes(2);
  });

  it("asks to log in again when the server rejects the token (401/403)", async () => {
    loginAs("PASSENGER");
    listMyNotifications.mockRejectedValue(new ApiError(401, "unauthorized"));
    render(<Notifications />);
    expect(await screen.findByText(/Log in as a passenger/)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Refresh" })).not.toBeInTheDocument();
  });

  // Review fix: after a rejected token the page must recover once the passenger logs in again.
  it("reloads by itself when a new token is stored after a 401", async () => {
    window.localStorage.setItem(TOKEN_KEY, fakeToken({ sub: "old" }));
    listMyNotifications.mockRejectedValueOnce(new ApiError(401, "unauthorized")).mockResolvedValueOnce([DELAY]);
    const { rerender } = render(<Notifications />);
    expect(await screen.findByText(/Log in as a passenger/)).toBeInTheDocument();
    window.localStorage.setItem(TOKEN_KEY, fakeToken({ sub: "new" }));
    rerender(<Notifications />);
    expect(await screen.findByText("Trip delayed")).toBeInTheDocument();
  });

  it("offers Try again after a 401 with the same token", async () => {
    loginAs("PASSENGER");
    listMyNotifications.mockRejectedValueOnce(new ApiError(403, "forbidden")).mockResolvedValueOnce([DELAY]);
    render(<Notifications />);
    await screen.findByText(/Log in as a passenger/);
    click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("Trip delayed")).toBeInTheDocument();
  });

  // Review fix: a bad date must not crash the page (an error in render unmounts the whole app).
  it("shows a fallback for a missing or invalid date instead of crashing", async () => {
    loginAs("PASSENGER");
    listMyNotifications.mockResolvedValue([
      { ...DELAY, id: "bad", created_at: "not-a-date" },
      { ...DELAY, id: "missing", created_at: undefined },
    ]);
    render(<Notifications />);
    const rows = await screen.findAllByRole("listitem");
    expect(within(rows[0]).getByText("not-a-date")).toBeInTheDocument();
    expect(within(rows[1]).getByText("—")).toBeInTheDocument();
  });

  it("reloads the list with Refresh", async () => {
    loginAs("PASSENGER");
    listMyNotifications.mockResolvedValueOnce([]).mockResolvedValueOnce([DELAY]);
    render(<Notifications />);
    await screen.findByText("You have no notifications yet.");
    click(screen.getByRole("button", { name: "Refresh" }));
    expect(await screen.findByText("Trip delayed")).toBeInTheDocument();
  });
});

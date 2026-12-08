import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import App from "../../App.jsx";

const accepted = {
  id: "validation-1",
  ticket_id: "ticket+1",
  trip_instance_id: "trip/2026-07-14",
  status: "ACCEPTED",
  stop_id: "stop-1",
  remaining_journeys: null,
  validation_timestamp: "2026-07-14T08:00:00Z",
};

function historyResponse(records) {
  return new Response(JSON.stringify(records));
}

async function openInspection(fetch) {
  vi.stubGlobal("fetch", (url, options) =>
    url === "/api/auth/session"
      ? Promise.resolve(Response.json({ user_id: "staff-test", role: "STAFF" }))
      : fetch(url, options),
  );
  window.history.replaceState(null, "", "/#/staff/inspection");
  render(<App />);
  await screen.findByRole("heading", { name: "Staff inspection" });
}

function search(label, value) {
  fireEvent.change(screen.getByRole("textbox", { name: label }), { target: { value } });
  fireEvent.click(screen.getByRole("button", { name: "Search" }));
}

afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

it("requests ticket history with one encoded filter and shows usage newest first", async () => {
  const newest = {
    ...accepted,
    id: "validation-2",
    status: "DUPLICATE",
    stop_id: null,
    remaining_journeys: 0,
    validation_timestamp: "2026-07-14T08:01:00Z",
  };
  const fetch = vi.fn(async () => historyResponse([newest, accepted]));
  await openInspection(fetch);
  search("Ticket ID", "  ticket+1  ");

  const history = await screen.findByRole("region", { name: "Validation history" });
  expect(fetch).toHaveBeenCalledTimes(1);
  expect(fetch).toHaveBeenCalledWith(
    "/api/ticketing/validations?ticket_id=ticket%2B1",
    expect.objectContaining({ method: "GET", credentials: "same-origin" }),
  );
  const [first, second] = within(history).getAllByRole("listitem");
  expect(first).toHaveTextContent("DUPLICATE");
  expect(first).toHaveTextContent("Journeys left0");
  expect(within(first).queryByText("Stop ID")).toBeNull();
  expect(second).toHaveTextContent("ACCEPTED");
  expect(second).toHaveTextContent("stop-1");
  expect(second).toHaveTextContent("Unlimited");
  expect(second.querySelector("time")).toHaveTextContent("09:00");
});

it("requests the dated trip and keeps every outcome in history", async () => {
  const rejected = { ...accepted, id: "validation-2", status: "REJECTED" };
  const duplicate = { ...accepted, id: "validation-3", status: "DUPLICATE" };
  const fetch = vi.fn(async () => historyResponse([duplicate, rejected, accepted]));
  await openInspection(fetch);
  fireEvent.change(screen.getByRole("combobox", { name: "Search by" }), {
    target: { value: "trip_instance_id" },
  });
  search("Trip instance ID", accepted.trip_instance_id);

  const history = await screen.findByRole("region", { name: "Validation history" });
  expect(fetch.mock.calls.filter(([url]) => url.includes("/validations?"))).toHaveLength(1);
  expect(fetch).toHaveBeenCalledWith(
    "/api/ticketing/validations?trip_instance_id=trip%2F2026-07-14",
    expect.anything(),
  );
  for (const status of ["ACCEPTED", "REJECTED", "DUPLICATE"]) {
    expect(within(history).getByText(status)).toBeVisible();
  }
  const acceptedView = screen.getByRole("region", { name: "Accepted validations for this trip" });
  expect(within(acceptedView).getAllByRole("listitem")).toHaveLength(1);
  expect(within(acceptedView).getByText("ACCEPTED")).toBeVisible();
});

it("rejects empty identifiers, shows empty history and clears the result", async () => {
  const fetch = vi.fn(async () => historyResponse([]));
  await openInspection(fetch);
  search("Ticket ID", "  ");
  expect(screen.getByRole("button", { name: "Search" })).toBeDisabled();
  expect(fetch).not.toHaveBeenCalled();

  search("Ticket ID", "unknown");
  expect(await screen.findByText("No validation history found.")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: "Clear" }));
  expect(screen.getByRole("textbox", { name: "Ticket ID" })).toHaveValue("");
  expect(screen.queryByRole("region", { name: "Validation history" })).toBeNull();
});

it("discards a pending response after changing the filter", async () => {
  let complete;
  const fetch = vi.fn(() => new Promise((resolve) => { complete = resolve; }));
  await openInspection(fetch);
  search("Ticket ID", accepted.ticket_id);
  expect(screen.getByText("Loading validation history…")).toBeVisible();

  fireEvent.change(screen.getByRole("combobox", { name: "Search by" }), {
    target: { value: "trip_instance_id" },
  });
  expect(fetch.mock.calls[0][1].signal.aborted).toBe(true);
  await act(async () => complete(historyResponse([accepted])));
  expect(screen.getByRole("textbox", { name: "Trip instance ID" })).toHaveValue("");
  expect(screen.queryByRole("region", { name: "Validation history" })).toBeNull();
});

it.each([[401, "Sign in"], [403, "Access denied"]])(
  "returns control to the Staff gate on Ticketing %i",
  async (status, message) => {
    await openInspection(vi.fn()
      .mockResolvedValueOnce(historyResponse([accepted]))
      .mockResolvedValueOnce(new Response(null, { status })));
    search("Ticket ID", accepted.ticket_id);
    expect(await screen.findByText("ACCEPTED")).toBeVisible();

    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(message);
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.queryByText("ACCEPTED")).toBeNull();
  },
);

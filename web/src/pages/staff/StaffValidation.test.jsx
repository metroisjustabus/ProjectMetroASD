import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import App from "../../App.jsx";

const ticket = "a527e1a5-1672-4c1e-9222-c3f510d9024e";
const reply = { id: "validation", ticket_id: ticket, trip_instance_id: "trip", status: "ACCEPTED", remaining_journeys: 1, trip_full: false };

afterEach(() => { vi.unstubAllGlobals(); history.replaceState(null, "", "/"); });

async function open(status = "ACCEPTED", reason = null, role = "STAFF", httpStatus = 201) {
  const fetch = vi.fn(async (url, options) => {
    if (url === "/api/auth/session") return Response.json({user_id: "staff", role});
    if (url === "/api/auth/csrf") return Response.json({csrf_token: "csrf"});
    if (url === "/api/lines") return Response.json([{id: "line", code: "L1", name: "Blue"}]);
    if (url.startsWith("/api/trips?")) return Response.json([{id: "trip", departure_time: "09:00", direction: "OUTBOUND"}]);
    if (url === "/api/ticketing/validations") return Response.json(httpStatus < 400 ? {...reply, status, reason} : {error:"fixture"}, {status: httpStatus});
    if (url.startsWith("/api/ticketing/validations?")) return Response.json([]);
    if (url.includes("/api/occupancy/")) return Response.json({trip_instance_id: "trip", current_occupancy: 1, max_capacity: 80, remaining: 79, updated_at: "2026-12-09T10:00:00Z"});
    throw Error(options?.method);
  });
  vi.stubGlobal("fetch", fetch);
  history.replaceState(null, "", "/#/staff/validation");
  render(<App />);
  if (role === "STAFF") {
    await screen.findByRole("option", {name: "L1 · Blue"});
    fireEvent.change(screen.getByLabelText("Line"), {target: {value: "line"}});
    const trip = screen.getByRole("button", {name: /^Trip /});
    await waitFor(() => expect(trip).toBeEnabled());
    fireEvent.click(trip);
    fireEvent.click(await screen.findByRole("option", {name: /09:00.*Outbound/}));
    fireEvent.change(screen.getByLabelText("Ticket ID"), {target: {value: ticket}});
  }
  return fetch;
}

it.each([
  ["ACCEPTED", null, "Valid"],
  ["DUPLICATE", null, "Already validated (duplicate)"],
  ["REJECTED", "EXPIRED", "Expired"],
  ["REJECTED", "NO_JOURNEYS_LEFT", "No journeys left"],
])("confirms %s only after pressing Validate and refreshes the trip's occupancy/history", async (status, reason, label) => {
  const fetch = await open(status, reason);
  expect(fetch.mock.calls.filter(([url]) => url === "/api/ticketing/validations")).toHaveLength(0);
  fireEvent.click(screen.getByRole("button", {name: "Validate ticket"}));
  expect(await screen.findByRole("heading", {name: label})).toBeVisible();
  expect(await screen.findByText("1 / 80 passengers")).toBeVisible();
  expect(await screen.findByText("No validation history found.")).toBeVisible();
  const request = fetch.mock.calls.find(([url]) => url === "/api/ticketing/validations")[1];
  expect(JSON.parse(request.body)).toEqual({ticket_id: ticket, trip_instance_id: "trip"});
  expect(request.headers.get("Idempotency-Key")).toBeTruthy();
  expect(request.headers.get("X-CSRF-Token")).toBe("csrf");
});

it("clears trip when the date changes and leaves manual input usable when camera is unavailable", async () => {
  const fetch = await open();
  fireEvent.click(screen.getByRole("button", {name: "Scan QR"}));
  await screen.findByText("Camera unavailable. Enter the ticket ID manually.");
  fireEvent.click(screen.getByRole("button", {name: "Stop camera"}));
  // The service date defaults to today in Lisbon. Always choose a different day.
  const serviceDate = screen.getByLabelText("Service date");
  const next = new Date(serviceDate.value + "T12:00:00Z");
  next.setUTCDate(next.getUTCDate() + 1);
  fireEvent.change(serviceDate, {target: {value: next.toISOString().slice(0, 10)}});
  await waitFor(() => expect(screen.getByRole("button", {name: /^Trip /})).toHaveAttribute("data-value", ""));
  expect(screen.getByLabelText("Ticket ID")).toHaveValue(ticket);
  expect(screen.getByRole("button", {name: "Validate ticket"})).toBeDisabled();
  expect(fetch.mock.calls.filter(([url]) => url === "/api/ticketing/validations")).toHaveLength(0);
});

it("denies the route to passengers", async () => {
  await open("ACCEPTED", null, "PASSENGER");
  expect(await screen.findByText(/Access denied/)).toBeVisible();
  expect(screen.queryByLabelText("Ticket ID")).toBeNull();
});

it.each([[404,"Ticket not found."],[422,"Trip not found."],[409,"Validation key conflict."],[503,"Could not confirm validation."]])("shows HTTP %d without a simulated result",async (status,message)=>{
  await open("ACCEPTED",null,"STAFF",status);
  fireEvent.click(screen.getByRole("button",{name:"Validate ticket"}));
  expect(await screen.findByRole("alert")).toHaveTextContent(message);
  expect(screen.queryByRole("heading",{name:"Valid"})).toBeNull();
});
it.each([401,403])("clears the protected subtree on HTTP %d",async status=>{
  await open("ACCEPTED",null,"STAFF",status);
  fireEvent.click(screen.getByRole("button",{name:"Validate ticket"}));
  expect(await screen.findByText(status===401?/Sign in with a staff account/:/Access denied/)).toBeVisible();
  expect(screen.queryByLabelText("Ticket ID")).toBeNull();
});

import { render, screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../../api/ticketing.js", async (importOriginal) => ({
  ...(await importOriginal()),
  listMyTickets: vi.fn(),
}));

import { listMyTickets, ServiceUnavailableError } from "../../api/ticketing.js";
import { loginAs } from "../../test/helpers.js";
import TicketWallet from "./TicketWallet.jsx";

const TICKETS = [
  { id: "00000000-0000-4000-8000-000000000001", ticket_type_name: "Pack 10 Viagens", purchase_timestamp: "2026-07-01T10:00:00Z", valid_until: "2026-07-31T10:00:00Z", remaining_journeys: 7, status: "ACTIVE", remaining_seconds: 5400 },
  { id: "00000000-0000-4000-8000-000000000002", ticket_type_name: "Passe Diário", purchase_timestamp: "2026-06-01T08:00:00Z", valid_until: "2026-06-02T08:00:00Z", remaining_journeys: null, status: "EXPIRED", remaining_seconds: 0 },
];

beforeEach(() => {
  listMyTickets.mockReset();
});

describe("TicketWallet (WS-04)", () => {
  it("asks to log in without a passenger session", () => {
    render(<TicketWallet />);
    expect(screen.getByText(/Sign in as a passenger/)).toBeInTheDocument();
    expect(listMyTickets).not.toHaveBeenCalled();
  });

  it("splits active and expired tickets and shows Lisbon times", async () => {
    await loginAs("PASSENGER");
    listMyTickets.mockResolvedValue(TICKETS);
    render(<TicketWallet />);
    const active = await screen.findByRole("region", { name: "Active" });
    const expired = screen.getByRole("region", { name: "Expired" });
    expect(within(active).getByText("10-Journey Pack")).toBeInTheDocument();
    expect(within(active).getByText("7 journeys")).toBeInTheDocument();
    expect(within(active).getByText("1 h 30 min")).toBeInTheDocument();
    expect(within(active).getByText(/01\/07\/2026.*11:00/)).toBeInTheDocument(); // 10:00 UTC = 11:00 Lisbon
    expect(within(expired).getByText("Day Pass")).toBeInTheDocument();
    expect(within(expired).getByText("Unlimited")).toBeInTheDocument();
  });

  it("shows the unavailable message when Ticketing is down (WS-05)", async () => {
    await loginAs("PASSENGER");
    listMyTickets.mockRejectedValue(new ServiceUnavailableError());
    render(<TicketWallet />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Tickets are temporarily unavailable");
  });

  it("shows a distinct QR and selectable ID for each active or expired ticket (WQ-01, WQ-02)", async () => {
    await loginAs("PASSENGER");
    listMyTickets.mockResolvedValue(TICKETS);
    render(<TicketWallet />);
    const first = await screen.findByRole("img", { name: `QR code for ticket ${TICKETS[0].id}` });
    const second = screen.getByRole("img", { name: `QR code for ticket ${TICKETS[1].id}` });
    expect(screen.getByText(TICKETS[0].id)).toBeVisible();
    expect(screen.getByText(TICKETS[1].id)).toBeVisible();
    expect(first.querySelector("path:last-child")?.getAttribute("d")).not.toBe(second.querySelector("path:last-child")?.getAttribute("d"));
    expect(within(screen.getByRole("region", { name: "Expired" })).getByRole("img")).toBe(second);
  });

  it("keeps ticket information and does not create a QR for an invalid identifier", async () => {
    await loginAs("PASSENGER");
    listMyTickets.mockResolvedValue([{ ...TICKETS[0], id: "invalid-ticket" }]);
    render(<TicketWallet />);
    expect(await screen.findByText("Ticket ID unavailable.")).toBeVisible();
    expect(screen.getByText("10-Journey Pack")).toBeVisible();
    expect(screen.queryByRole("img")).toBeNull();
  });

  it("does not request a personal wallet for staff", async () => {
    await loginAs("STAFF");
    render(<TicketWallet />);
    expect(screen.getByText(/Sign in as a passenger/)).toBeVisible();
    expect(listMyTickets).not.toHaveBeenCalled();
  });
});

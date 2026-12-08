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
  { id: "a", ticket_type_name: "Pack 10 Viagens", purchase_timestamp: "2026-07-01T10:00:00Z", valid_until: "2026-07-31T10:00:00Z", remaining_journeys: 7, status: "ACTIVE", remaining_seconds: 5400 },
  { id: "b", ticket_type_name: "Passe Diário", purchase_timestamp: "2026-06-01T08:00:00Z", valid_until: "2026-06-02T08:00:00Z", remaining_journeys: null, status: "EXPIRED", remaining_seconds: 0 },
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
});

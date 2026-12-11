import { render, screen, waitFor } from "@testing-library/react";
import userEventLike from "../../test/click.js";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../../api/ticketing.js", async (importOriginal) => ({
  ...(await importOriginal()),
  listTicketTypes: vi.fn(),
  purchaseTicket: vi.fn(),
}));

import { listTicketTypes, purchaseTicket, ServiceUnavailableError } from "../../api/ticketing.js";
import { loginAs } from "../../test/helpers.js";
import TicketStore from "./TicketStore.jsx";

const TYPES = [
  { id: "t1", code: "T1", name: "Bilhete Simples", price_cents: 150, validity_hours: 2, max_journeys: 1, conditions: "1 viagem" },
  { id: "t4", code: "T4", name: "Passe Mensal", price_cents: 3000, validity_hours: 720, max_journeys: null, conditions: null },
];

beforeEach(() => {
  listTicketTypes.mockReset();
  purchaseTicket.mockReset();
});

describe("TicketStore", () => {
  it("lists prices in euros and unlimited journeys (WS-02)", async () => {
    listTicketTypes.mockResolvedValue(TYPES);
    render(<TicketStore />);
    expect(await screen.findByText("Single Ticket")).toBeInTheDocument();
    expect(screen.getByText((t) => t.replace(/\s/g, " ") === "€1.50")).toBeInTheDocument();
    expect(screen.getByText("Unlimited")).toBeInTheDocument();
    expect(screen.getByText("30 days")).toBeInTheDocument();
  });

  it("asks to log in and disables buying without a passenger session", async () => {
    listTicketTypes.mockResolvedValue(TYPES);
    render(<TicketStore />);
    await screen.findByText("Single Ticket");
    expect(screen.getByText(/Sign in as a passenger/)).toBeInTheDocument();
    screen.getAllByRole("button", { name: "Buy ticket" }).forEach((b) => expect(b).toBeDisabled());
  });

  it("buys once on a double click (WS-03)", async () => {
    await loginAs("PASSENGER");
    listTicketTypes.mockResolvedValue(TYPES);
    let resolve;
    purchaseTicket.mockReturnValue(new Promise((r) => (resolve = r)));
    render(<TicketStore />);
    const [buy] = await screen.findAllByRole("button", { name: "Buy ticket" });
    userEventLike(buy);
    userEventLike(buy);
    expect(purchaseTicket).toHaveBeenCalledTimes(1);
    resolve({ id: "x", ticket_type_name: "Bilhete Simples" });
    expect(await screen.findByRole("status")).toHaveTextContent("Ticket purchased: Single Ticket");
  });

  it("highlights the selected type without purchasing it (SR-02)", async () => {
    await loginAs("PASSENGER");
    listTicketTypes.mockResolvedValue(TYPES);
    render(<TicketStore selectedTypeId="t4" />);
    expect((await screen.findByText("Selected ticket")).closest("li")).toHaveTextContent("Monthly Pass");
    expect(purchaseTicket).not.toHaveBeenCalled();
  });

  it("shows the catalogue when the selected type is unavailable (SR-02)", async () => {
    await loginAs("PASSENGER");
    listTicketTypes.mockResolvedValue(TYPES);
    render(<TicketStore selectedTypeId="missing" />);
    expect(await screen.findByText(/selected ticket is no longer available/)).toBeVisible();
    expect(screen.getByText("Single Ticket")).toBeVisible();
  });

  it("shows the unavailable message when Ticketing is down (WS-05)", async () => {
    listTicketTypes.mockRejectedValue(new ServiceUnavailableError());
    render(<TicketStore />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Tickets are temporarily unavailable");
    listTicketTypes.mockResolvedValue(TYPES);
    userEventLike(screen.getByRole("button", { name: "Try again" }));
    await waitFor(() => expect(screen.getByText("Monthly Pass")).toBeInTheDocument());
  });

  // PR #53 review: a non-JSON answer must not leave the store stuck on "Loading tickets…".
  it("shows the unavailable message when the answer is not JSON", async () => {
    const real = await vi.importActual("../../api/ticketing.js");
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response("<!doctype html>", { status: 200 })));
    listTicketTypes.mockImplementation(real.listTicketTypes);
    render(<TicketStore />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Tickets are temporarily unavailable");
    vi.unstubAllGlobals();
  });
});

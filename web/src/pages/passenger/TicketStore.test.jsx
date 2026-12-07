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
    expect(await screen.findByText("Bilhete Simples")).toBeInTheDocument();
    expect(screen.getByText((t) => t.replace(/\s/g, " ") === "1,50 €")).toBeInTheDocument();
    expect(screen.getByText("Ilimitado")).toBeInTheDocument();
    expect(screen.getByText("30 dias")).toBeInTheDocument();
  });

  it("asks to log in and disables buying without a passenger session", async () => {
    listTicketTypes.mockResolvedValue(TYPES);
    render(<TicketStore />);
    await screen.findByText("Bilhete Simples");
    expect(screen.getByText(/Inicie sessão como passageiro/)).toBeInTheDocument();
    screen.getAllByRole("button", { name: "Comprar" }).forEach((b) => expect(b).toBeDisabled());
  });

  it("buys once on a double click (WS-03)", async () => {
    loginAs("PASSENGER");
    listTicketTypes.mockResolvedValue(TYPES);
    let resolve;
    purchaseTicket.mockReturnValue(new Promise((r) => (resolve = r)));
    render(<TicketStore />);
    const [buy] = await screen.findAllByRole("button", { name: "Comprar" });
    userEventLike(buy);
    userEventLike(buy);
    expect(purchaseTicket).toHaveBeenCalledTimes(1);
    resolve({ id: "x", ticket_type_name: "Bilhete Simples" });
    expect(await screen.findByRole("status")).toHaveTextContent("Bilhete comprado");
  });

  it("shows the unavailable message when Ticketing is down (WS-05)", async () => {
    listTicketTypes.mockRejectedValue(new ServiceUnavailableError());
    render(<TicketStore />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Bilhetes temporariamente indisponíveis");
    listTicketTypes.mockResolvedValue(TYPES);
    userEventLike(screen.getByRole("button", { name: "Tentar de novo" }));
    await waitFor(() => expect(screen.getByText("Passe Mensal")).toBeInTheDocument());
  });

  // PR #53 review: a non-JSON answer must not leave the store stuck on "A carregar bilhetes…".
  it("shows the unavailable message when the answer is not JSON", async () => {
    const real = await vi.importActual("../../api/ticketing.js");
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response("<!doctype html>", { status: 200 })));
    listTicketTypes.mockImplementation(real.listTicketTypes);
    render(<TicketStore />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Bilhetes temporariamente indisponíveis");
    vi.unstubAllGlobals();
  });
});

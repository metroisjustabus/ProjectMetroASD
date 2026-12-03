import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, listTicketTypes, purchaseTicket, ServiceUnavailableError } from "./ticketing.js";
import { loginAs } from "../test/helpers.js";

function jsonResponse(status, body) {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

afterEach(() => vi.unstubAllGlobals());

describe("ticketing client", () => {
  it("returns the ticket types", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(200, [{ id: "t1" }])));
    await expect(listTicketTypes()).resolves.toEqual([{ id: "t1" }]);
    expect(fetch).toHaveBeenCalledWith("/ticketing/api/ticket-types", expect.anything());
  });

  it("times out and reports the service as unavailable (WS-01, WS-05)", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn((_url, { signal }) => new Promise((_resolve, reject) => signal.addEventListener("abort", () => reject(new DOMException("aborted", "AbortError"))))),
    );
    await expect(listTicketTypes({ timeoutMs: 10 })).rejects.toBeInstanceOf(ServiceUnavailableError);
  });

  it("treats network errors and 5xx as unavailable", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")));
    await expect(listTicketTypes()).rejects.toBeInstanceOf(ServiceUnavailableError);
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(503, { status: "unavailable" })));
    await expect(listTicketTypes()).rejects.toBeInstanceOf(ServiceUnavailableError);
  });

  it("sends the token and the Idempotency-Key on purchase", async () => {
    loginAs("PASSENGER");
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(201, { id: "x" })));
    await purchaseTicket("type-1", "key-1");
    const [url, init] = fetch.mock.calls[0];
    expect(url).toBe("/ticketing/api/tickets");
    expect(init.method).toBe("POST");
    expect(init.headers["Idempotency-Key"]).toBe("key-1");
    expect(init.headers.Authorization).toMatch(/^Bearer /);
    expect(JSON.parse(init.body)).toEqual({ ticket_type_id: "type-1" });
  });

  it("turns 4xx into ApiError with the error code", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(409, { error: "idempotency_conflict", message: "used" })));
    const err = await purchaseTicket("type-1", "k").catch((e) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(409);
    expect(err.code).toBe("idempotency_conflict");
  });
});

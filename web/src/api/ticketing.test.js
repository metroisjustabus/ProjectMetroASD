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

  // PR #53 review: the current deploy answers 200 with HTML for /ticketing/api/ticket-types.
  it("treats a success that is not JSON as unavailable", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(new Response("<!doctype html><html></html>", { status: 200, headers: { "Content-Type": "text/html" } })),
    );
    await expect(listTicketTypes()).rejects.toBeInstanceOf(ServiceUnavailableError);
  });

  // PR #53 review: the timeout stays active until the body has been read.
  it("times out when the headers arrive but the body is slow", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn((_url, { signal }) => {
        const body = new ReadableStream({
          start(controller) {
            signal.addEventListener("abort", () => controller.error(new DOMException("aborted", "AbortError")));
          },
        });
        return Promise.resolve(new Response(body, { status: 200, headers: { "Content-Type": "application/json" } }));
      }),
    );
    await expect(listTicketTypes({ timeoutMs: 20 })).rejects.toBeInstanceOf(ServiceUnavailableError);
  });
});

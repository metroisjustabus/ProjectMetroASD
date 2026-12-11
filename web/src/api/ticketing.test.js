import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, listTicketTypes, purchaseTicket, ServiceUnavailableError } from "./ticketing.js";

function jsonResponse(status, body) {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

afterEach(() => vi.unstubAllGlobals());

describe("ticketing client", () => {
  it("returns the ticket types", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(200, [{ id: "t1" }])));
    await expect(listTicketTypes()).resolves.toEqual([{ id: "t1" }]);
    expect(fetch).toHaveBeenCalledWith("/api/ticketing/ticket-types", expect.anything());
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

  it("sends CSRF and the Idempotency-Key to the Core with the session cookie", async () => {
    vi.stubGlobal("fetch", vi.fn()
      .mockResolvedValueOnce(jsonResponse(200, { csrf_token: "session-csrf" }))
      .mockResolvedValueOnce(jsonResponse(201, { id: "x" })));
    await purchaseTicket("type-1", "key-1");
    const [url, init] = fetch.mock.calls[1];
    expect(url).toBe("/api/ticketing/tickets");
    expect(init.method).toBe("POST");
    expect(init.credentials).toBe("same-origin");
    expect(init.headers.get("Idempotency-Key")).toBe("key-1");
    expect(init.headers.get("X-CSRF-Token")).toBe("session-csrf");
    expect(init.headers.has("Authorization")).toBe(false);
    expect(JSON.parse(init.body)).toEqual({ ticket_type_id: "type-1" });
  });

  it("turns 4xx into ApiError with the error code", async () => {
    vi.stubGlobal("fetch", vi.fn()
      .mockResolvedValueOnce(jsonResponse(200, { csrf_token: "session-csrf" }))
      .mockResolvedValueOnce(jsonResponse(409, { error: "idempotency_conflict", message: "used" })));
    const err = await purchaseTicket("type-1", "k").catch((e) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(409);
    expect(err.code).toBe("idempotency_conflict");
  });

  // PR #53 review: a fallback HTML page must not be interpreted as a successful service response.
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

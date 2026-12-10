import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, listMyNotifications, ServiceUnavailableError } from "./notification.js";

function jsonResponse(status, body) {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

afterEach(() => vi.unstubAllGlobals());

describe("notification client (spec 015 + 025)", () => {
  // Spec 025: the browser only talks to the Core; the session cookie identifies the passenger.
  it("reads the notifications through the Core with the session cookie and no user id (WN-05)", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(200, [{ id: "n1" }])));
    await expect(listMyNotifications()).resolves.toEqual([{ id: "n1" }]);
    const [url, init] = fetch.mock.calls[0];
    expect(url).toBe("/api/notification/notifications");
    expect(init.credentials).toBe("same-origin");
    expect(init.headers.get("Authorization")).toBeNull();
    expect(url).not.toMatch(/user/);
  });

  it("reports the service as unavailable when the request is aborted (timeout)", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn((_url, { signal }) => new Promise((_resolve, reject) => signal.addEventListener("abort", () => reject(new DOMException("aborted", "AbortError"))))),
    );
    const controller = new AbortController();
    const pending = listMyNotifications(controller.signal);
    controller.abort();
    await expect(pending).rejects.toBeInstanceOf(ServiceUnavailableError);
  });

  it("treats network errors, 5xx and non-JSON successes as unavailable", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")));
    await expect(listMyNotifications()).rejects.toBeInstanceOf(ServiceUnavailableError);
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(503, { status: "unavailable" })));
    await expect(listMyNotifications()).rejects.toBeInstanceOf(ServiceUnavailableError);
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(new Response("<!doctype html><html></html>", { status: 200, headers: { "Content-Type": "text/html" } })),
    );
    await expect(listMyNotifications()).rejects.toBeInstanceOf(ServiceUnavailableError);
  });

  it("turns 401 and 403 into ApiError with the status", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(401, { error: "unauthorized", message: "missing token" })));
    const err = await listMyNotifications().catch((e) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(401);
    expect(err.code).toBe("unauthorized");
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(403, { error: "forbidden" })));
    await expect(listMyNotifications()).rejects.toMatchObject({ status: 403 });
  });
});

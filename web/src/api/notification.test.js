import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, listMyNotifications, ServiceUnavailableError } from "./notification.js";
import { loginAs } from "../test/helpers.js";

function jsonResponse(status, body) {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

afterEach(() => vi.unstubAllGlobals());

describe("notification client (spec 015)", () => {
  it("reads /api/notifications through the /notification proxy with the token and no user id (WN-05, WN-07)", async () => {
    loginAs("PASSENGER");
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(jsonResponse(200, [{ id: "n1" }])));
    await expect(listMyNotifications()).resolves.toEqual([{ id: "n1" }]);
    const [url, init] = fetch.mock.calls[0];
    expect(url).toBe("/notification/api/notifications");
    expect(init.headers.Authorization).toMatch(/^Bearer /);
    expect(url).not.toMatch(/user/);
  });

  it("times out and reports the service as unavailable", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn((_url, { signal }) => new Promise((_resolve, reject) => signal.addEventListener("abort", () => reject(new DOMException("aborted", "AbortError"))))),
    );
    await expect(listMyNotifications({ timeoutMs: 10 })).rejects.toBeInstanceOf(ServiceUnavailableError);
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

import assert from "node:assert/strict";
import { afterEach, test, vi } from "vitest";
import { expireSession, getSession, refreshSession, signIn, signOut } from "./auth.js";
import { listMyTickets, purchaseTicket } from "./api/ticketing.js";

afterEach(() => vi.unstubAllGlobals());

const reply = (data, status = 200) => Response.json(data, { status });

test("session and purchase requests use cookies and the CSRF token for their own session", async () => {
  expireSession();
  const calls = [];
  let login = false;
  vi.stubGlobal("fetch", async (path, options) => {
    calls.push({ path, options });
    if (path === "/api/auth/csrf") return reply({ csrf_token: login ? "session" : "pre-session" });
    if (path === "/api/auth/login") {
      login = true;
      return reply({ user_id: "passenger", role: "PASSENGER" });
    }
    if (path === "/api/auth/session") return reply({ user_id: "passenger", role: "PASSENGER" });
    if (path === "/api/ticketing/tickets") return reply({ id: "ticket" }, 201);
    if (path === "/api/auth/logout") return new Response(null, { status: 204 });
    throw new Error(`Unexpected request ${path}`);
  });

  await signIn({ email: "passenger@example.test", password: "a local test password" });
  expireSession();
  await refreshSession();
  assert.deepEqual(getSession(), { userId: "passenger", role: "PASSENGER" });
  assert.deepEqual(await purchaseTicket("ticket-type", "purchase-key"), { id: "ticket" });
  await signOut();

  const loginRequest = calls.find(({ path }) => path === "/api/auth/login").options;
  const purchase = calls.find(({ path }) => path === "/api/ticketing/tickets").options;
  const logout = calls.find(({ path }) => path === "/api/auth/logout").options;
  assert.equal(loginRequest.headers.get("X-CSRF-Token"), "pre-session");
  assert.equal(purchase.headers.get("X-CSRF-Token"), "session");
  assert.equal(purchase.headers.get("Idempotency-Key"), "purchase-key");
  assert.equal(purchase.headers.has("Authorization"), false);
  assert.equal(purchase.credentials, "same-origin");
  assert.equal(logout.headers.get("X-CSRF-Token"), "session");
  assert.equal(getSession(), null);
});

test("a protected response of 401 clears the browser session", async () => {
  vi.stubGlobal("fetch", async (path) => path === "/api/auth/session"
    ? reply({ user_id: "passenger", role: "PASSENGER" })
    : reply({ error: "unauthenticated", message: "Sign in to continue" }, 401));
  await refreshSession();
  await assert.rejects(listMyTickets(), { status: 401 });
  assert.equal(getSession(), null);
});

test("a rejected CSRF token is renewed on the next manual purchase attempt", async () => {
  expireSession();
  const attempts = [];
  let tokens = 0;
  vi.stubGlobal("fetch", async (path, options) => {
    if (path === "/api/auth/csrf") return reply({ csrf_token: `csrf-${++tokens}` });
    attempts.push(options.headers.get("X-CSRF-Token"));
    if (attempts.length === 1) return reply({ error: "invalid_csrf" }, 403);
    return reply({ id: "ticket" }, 201);
  });
  await assert.rejects(purchaseTicket("type", "purchase-key"), { code: "invalid_csrf" });
  assert.deepEqual(attempts, ["csrf-1"]);
  await purchaseTicket("type", "purchase-key");
  assert.deepEqual(attempts, ["csrf-1", "csrf-2"]);
});

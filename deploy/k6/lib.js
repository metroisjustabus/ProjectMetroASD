// Shared helpers for the k6 tests of spec 031 (issue #92, NFR3).
// Requests take the real path: Caddy (HTTPS) -> Core -> Ticketing, with the browser session and CSRF
// (spec 017). No credentials live here: the staff account comes from the environment and the
// passenger is created with a random email and password.
import http from "k6/http";
import { fail } from "k6";

export const BASE = __ENV.BASE_URL || "https://localhost:8443";
// AUTH_WEB_ORIGIN of deploy/docker-compose.local.yml: the Core rejects sign-in from other origins.
export const ORIGIN = __ENV.ORIGIN || "https://localhost:8443";
export const COOKIE = "__Host-metro_session";
export const VUS = Number(__ENV.VUS || 20); // MI-08: demo scale

export function randomId() {
  // Version-4 style UUID; also used as Idempotency-Key.
  return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx".replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0;
    return (c === "x" ? r : (r & 0x3) | 0x8).toString(16);
  });
}

function must(res, label, statuses = [200]) {
  if (!statuses.includes(res.status)) {
    fail(`${label}: HTTP ${res.status} ${String(res.body).slice(0, 200)}`);
  }
  return res;
}

function csrf(jar) {
  const res = must(http.get(`${BASE}/api/auth/csrf`, { jar }), "csrf");
  return res.json("csrf_token");
}

function post(jar, path, body, token, extra = {}) {
  return http.post(`${BASE}${path}`, JSON.stringify(body), {
    jar,
    headers: { "Content-Type": "application/json", Origin: ORIGIN, "X-CSRF-Token": token, ...extra },
  });
}

// Signs in (optionally signing up first) and returns what the virtual users need to act in that
// same session: the cookie value, a CSRF token bound to it and the account id.
export function signIn(email, password, { signUp = false } = {}) {
  const jar = new http.CookieJar();
  if (signUp) {
    must(post(jar, "/api/auth/signup", { email, password }, csrf(jar)), "signup");
  }
  const login = must(post(jar, "/api/auth/login", { email, password }, csrf(jar)), "login");
  const token = csrf(jar); // the pre-session token is invalidated by login
  const cookie = jar.cookiesForURL(BASE)[COOKIE];
  if (!cookie || !cookie.length) fail("login: no session cookie");
  return { cookie: cookie[0], token, userId: login.json("user_id"), role: login.json("role") };
}

export function newPassenger() {
  const email = `k6-${randomId()}@example.test`;
  return signIn(email, `k6-${randomId()}`, { signUp: true });
}

// Request parameters for one session, without a cookie jar, so every VU shares the setup session.
export function sessionParams(s, extraHeaders = {}) {
  return {
    jar: null,
    headers: {
      "Content-Type": "application/json",
      Origin: ORIGIN,
      "X-CSRF-Token": s.token,
      Cookie: `${COOKIE}=${s.cookie}`,
      ...extraHeaders,
    },
  };
}

export function getJSON(s, path) {
  return must(http.get(`${BASE}${path}`, sessionParams(s)), `GET ${path}`).json();
}

// Service date in Europe/Lisbon (MI-09). k6 has no Intl, so apply the EU rule by hand: UTC+1 from the
// last Sunday of March 01:00 UTC to the last Sunday of October 01:00 UTC, UTC+0 otherwise.
export function lisbonToday(now = new Date()) {
  const lastSunday = (year, month) => {
    const d = new Date(Date.UTC(year, month + 1, 0, 1)); // last day of the month, 01:00 UTC
    d.setUTCDate(d.getUTCDate() - d.getUTCDay());
    return d;
  };
  const y = now.getUTCFullYear();
  const summer = now >= lastSunday(y, 2) && now < lastSunday(y, 9);
  return new Date(now.getTime() + (summer ? 3600000 : 0)).toISOString().slice(0, 10);
}

export function ticketType(s, code) {
  const type = getJSON(s, "/api/ticketing/ticket-types").find((t) => t.code === code);
  if (!type) fail(`ticket type ${code} not found`);
  return type;
}

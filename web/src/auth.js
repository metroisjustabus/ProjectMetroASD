import { requestCore, ServiceUnavailableError } from "./api/core.js";

let session;
let csrfToken;
let pendingCSRF;
let revision = 0;
const listeners = new Set();

export function getSession() {
  return session;
}

export function isPassenger(value = getSession()) {
  return value?.role === "PASSENGER";
}

export function subscribeSession(listener) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function setSession(value) {
  session = value;
  csrfToken = undefined;
  pendingCSRF = undefined;
  revision += 1;
  for (const listener of listeners) listener();
}

export function expireSession(expected = session) {
  if (session === expected) setSession(null);
}

function sessionProfile(data) {
  if (typeof data?.user_id !== "string" || !data.user_id || !["PASSENGER", "STAFF"].includes(data.role)) {
    throw new ServiceUnavailableError();
  }
  // Keep the WebApp's account key so pending purchases stay scoped to the passenger (WS-03).
  return { userId: data.user_id, role: data.role };
}

export async function refreshSession() {
  const expected = revision;
  try {
    const current = await requestCore("/api/auth/session");
    if (expected === revision) setSession(sessionProfile(current));
  } catch (error) {
    if (expected === revision) setSession(null);
    if (error.status !== 401) throw error;
  }
}

async function currentCSRFToken() {
  if (csrfToken) return csrfToken;
  if (!pendingCSRF) {
    const request = requestCore("/api/auth/csrf").then((data) => {
      if (!data?.csrf_token) throw new Error("Could not load form protection. Try again.");
      if (request === pendingCSRF) csrfToken = data.csrf_token;
      return data.csrf_token;
    }).finally(() => {
      if (request === pendingCSRF) pendingCSRF = undefined;
    });
    pendingCSRF = request;
  }
  return pendingCSRF;
}

export function protectedWrite(path, body, options = {}) {
  return protectedRequest("POST", path, body, options);
}

// Spec 021: a CSRF-protected write with another method (PUT, DELETE).
export async function protectedRequest(method, path, body, options = {}) {
  const token = await currentCSRFToken();
  try {
    return await requestCore(path, {
      ...options,
      method,
      body,
      headers: { ...options.headers, "X-CSRF-Token": token },
    });
  } catch (error) {
    if (error.code === "invalid_csrf") csrfToken = undefined;
    throw error;
  }
}

export function signUp(credentials) {
  return protectedWrite("/api/auth/signup", credentials);
}

export async function signIn(credentials) {
  const current = sessionProfile(await protectedWrite("/api/auth/login", credentials));
  setSession(current);
  return current;
}

export async function signOut() {
  try {
    await protectedWrite("/api/auth/logout");
  } catch (error) {
    if (error.status !== 401) throw error;
  }
  expireSession();
}

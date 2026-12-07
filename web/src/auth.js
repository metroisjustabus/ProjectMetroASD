// Session helper: reads the JWT issued by the Core Backend (FR1). Task 14 (login) stores the
// token; until then a token can be put in localStorage under TOKEN_KEY for manual tests.
// The role shown here only decides what the UI offers: the server always checks it (AGENTS.md §6).

export const TOKEN_KEY = "metro.token";

export function getToken() {
  try {
    return window.localStorage.getItem(TOKEN_KEY);
  } catch {
    return null;
  }
}

function decodePayload(token) {
  const part = token.split(".")[1];
  if (!part) return null;
  const base64 = part.replace(/-/g, "+").replace(/_/g, "/");
  const padded = base64 + "=".repeat((4 - (base64.length % 4)) % 4);
  try {
    return JSON.parse(atob(padded));
  } catch {
    return null;
  }
}

// getSession returns the UI session for a present, unexpired token, otherwise null.
export function getSession(now = Date.now(), token = getToken()) {
  if (!token) return null;
  const payload = decodePayload(token);
  if (!payload || !payload.sub || !payload.role) return null;
  const expiresAt = typeof payload.exp === "number" ? payload.exp * 1000 : null;
  if (expiresAt !== null && expiresAt <= now) return null;
  return { userId: payload.sub, role: payload.role, expiresAt };
}

export function isPassenger(session = getSession()) {
  return session?.role === "PASSENGER";
}

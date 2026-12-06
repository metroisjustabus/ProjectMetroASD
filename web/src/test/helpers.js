import { TOKEN_KEY } from "../auth.js";

// fakeToken builds an unsigned JWT-shaped token; only the payload is read by the web app.
export function fakeToken({ sub = "user-a", role = "PASSENGER", exp = Math.floor(Date.now() / 1000) + 3600 } = {}) {
  const enc = (o) => btoa(JSON.stringify(o)).replace(/=+$/, "").replace(/\+/g, "-").replace(/\//g, "_");
  return `${enc({ alg: "HS256", typ: "JWT" })}.${enc({ sub, role, exp })}.signature`;
}

export function loginAs(role = "PASSENGER") {
  window.localStorage.setItem(TOKEN_KEY, fakeToken({ role }));
}

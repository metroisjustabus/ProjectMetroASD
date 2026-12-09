import { expireSession, getSession, protectedWrite } from "../auth.js";
import { requestCore } from "./core.js";

async function withStaffSession(action) {
  const session = getSession();
  try { return await action(); }
  catch (error) {
    if (error.status === 401) expireSession(session);
    throw error;
  }
}

const base = "/api/staff/network";
export function getNetworkResource(path, signal) {
  return withStaffSession(() => requestCore(base + path, { signal }));
}
export function saveNetworkResource(path, payload, method) {
  return withStaffSession(() => protectedWrite(base + path, payload, { method, timeoutMs: 11000 }));
}

import { refreshSession } from "../auth.js";

export async function loginAs(role = "PASSENGER", userId = "user-a") {
  const originalFetch = globalThis.fetch;
  globalThis.fetch = async () => Response.json({ user_id: userId, role });
  try {
    await refreshSession();
  } finally {
    globalThis.fetch = originalFetch;
  }
}

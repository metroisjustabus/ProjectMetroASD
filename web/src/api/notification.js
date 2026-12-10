// Spec 029 (FR18, FR19): subscriptions and preferences of the signed-in passenger. The WebApp calls
// the Core, which checks the session and forwards to Notification (contracts/openapi/core.yaml).
import { protectedRequest, protectedWrite } from "../auth.js";
import { requestCore, ServiceUnavailableError } from "./core.js";

export { ApiError, ServiceUnavailableError } from "./core.js";

export const TARGET = { LINE: "LINE", STOP: "STOP", TRIP_INSTANCE: "TRIP_INSTANCE" };

export async function listSubscriptions(signal) {
  const list = await requestCore("/api/notification/subscriptions", { signal });
  if (!Array.isArray(list)) throw new ServiceUnavailableError();
  return list;
}

// Following the same target again returns the existing subscription (no duplicate, NFR3).
export function follow(targetType, targetId) {
  return protectedWrite("/api/notification/subscriptions", { target_type: targetType, target_id: targetId });
}

// NP-09: when the first answer is lost, the retry (the Core's or the passenger's) finds the
// subscription already removed. The passenger asked not to follow it, so that 404 is a success (NFR3).
export async function unfollow(subscriptionId) {
  try {
    return await protectedRequest("DELETE", `/api/notification/subscriptions/${encodeURIComponent(subscriptionId)}`);
  } catch (error) {
    if (error.status === 404 && error.code === "not_found") return null;
    throw error;
  }
}

// Spec 015 + 025 (FR20, issue #62): the signed-in passenger's own notifications, newest first.
// The Core takes the user from the session and forwards to Notification (no user id is sent).
export async function listMyNotifications(signal) {
  const list = await requestCore("/api/notification/notifications", { signal });
  if (!Array.isArray(list)) throw new ServiceUnavailableError();
  return list;
}

export async function getPreferences(signal) {
  const prefs = await requestCore("/api/notification/preferences", { signal });
  if (typeof prefs?.notify_delays !== "boolean") throw new ServiceUnavailableError();
  return prefs;
}

export function savePreferences(prefs) {
  const { notify_delays, notify_cancellations, notify_diversions, channel } = prefs;
  return protectedRequest("PUT", "/api/notification/preferences", { notify_delays, notify_cancellations, notify_diversions, channel });
}

// Client for the Notification service REST API (contracts/openapi/notification.yaml). The
// notifications page must show the feature as unavailable instead of breaking when this service
// is down (NFR1). Same request handling as api/ticketing.js (spec 015 design).

import { getToken } from "../auth.js";

// Base URL of the Notification service. In development Vite proxies /notification to it (WN-07).
export const NOTIFICATION_URL = import.meta.env.VITE_NOTIFICATION_URL ?? "/notification";

export const TIMEOUT_MS = 5000;

// The service did not answer: network error, timeout, 5xx or a non-JSON answer.
export class ServiceUnavailableError extends Error {
  constructor(message = "Notification service unavailable") {
    super(message);
    this.name = "ServiceUnavailableError";
  }
}

// The service answered with a 4xx; code is the "error" field of the body.
export class ApiError extends Error {
  constructor(status, code, message) {
    super(message || code || `HTTP ${status}`);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

async function request(path, { timeoutMs = TIMEOUT_MS } = {}) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  // Only the JWT identifies the passenger: no user id is ever sent (AGENTS.md §6, WN-05).
  const headers = { Accept: "application/json" };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  // The timeout covers the whole exchange, body included.
  let response, text;
  try {
    response = await fetch(`${NOTIFICATION_URL}${path}`, { headers, signal: controller.signal });
    text = await response.text();
  } catch {
    throw new ServiceUnavailableError();
  } finally {
    clearTimeout(timer);
  }
  if (response.status >= 500) throw new ServiceUnavailableError();
  const data = parseJson(text);
  if (!response.ok) throw new ApiError(response.status, data?.error, data?.message);
  // A success that is not JSON is not the Notification service (e.g. a server answering with the
  // web app's HTML): show the feature as unavailable.
  if (data === undefined) throw new ServiceUnavailableError("Notification answered with a non-JSON response");
  return data;
}

// parseJson returns the parsed body, null for an empty body and undefined when it is not JSON.
function parseJson(text) {
  if (!text) return null;
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

// listMyNotifications returns the caller's notifications, newest first (FR20, spec 013 MAT-06).
export function listMyNotifications(options) {
  return request("/api/notifications", options);
}

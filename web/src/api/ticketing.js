// Client for the Ticketing service REST API (contracts/openapi/ticketing.yaml). Ticket pages must
// show the feature as unavailable instead of breaking when this service is down (NFR1, NFR2).

import { getToken } from "../auth.js";

// Base URL of the Ticketing service. In development Vite proxies /ticketing to it.
export const TICKETING_URL = import.meta.env.VITE_TICKETING_URL ?? "/ticketing";

export const TIMEOUT_MS = 5000;
export const OCCUPANCY_TIMEOUT_MS = 2000;

const VALID_CAPACITY_STATUSES = new Set(["LOW", "MEDIUM", "FULL"]);

function getDefaultBaseUrl() {
  return (import.meta.env?.VITE_TICKETING_API_BASE_URL ?? TICKETING_URL).replace(
    /\/$/,
    ""
  );
}

export function createUnavailableOccupancy(tripInstanceId = "") {
  return {
    tripInstanceId,
    currentOccupancy: null,
    maxCapacity: null,
    occupancyPercentage: null,
    capacityStatus: "UNAVAILABLE",
  };
}

/**
 * Fetches live capacity metrics from GET /api/occupancy/{tripInstanceId} (FR16, IN-02).
 * Enforces a strict timeout (default 2s) and isolates all failures into capacityStatus: "UNAVAILABLE" (NFR1, NFR2).
 */
export async function fetchTripOccupancy(
  tripInstanceId,
  { signal, timeoutMs = OCCUPANCY_TIMEOUT_MS, baseUrl } = {}
) {
  const id = typeof tripInstanceId === "string" ? tripInstanceId.trim() : "";
  if (!id || signal?.aborted) {
    return createUnavailableOccupancy(id);
  }

  const controller = new AbortController();
  const onParentAbort = () => controller.abort();
  if (signal) {
    signal.addEventListener("abort", onParentAbort, { once: true });
  }

  const timerId = setTimeout(() => {
    controller.abort();
  }, timeoutMs);

  try {
    const resolvedBase = (baseUrl ?? getDefaultBaseUrl()).replace(/\/$/, "");
    const response = await fetch(
      `${resolvedBase}/api/occupancy/${encodeURIComponent(id)}`,
      {
        signal: controller.signal,
        headers: {
          Accept: "application/json",
        },
      }
    );

    if (!response.ok) {
      return createUnavailableOccupancy(id);
    }

    const payload = await response.json();
    if (
      !VALID_CAPACITY_STATUSES.has(payload?.status) ||
      !Number.isInteger(payload.current_occupancy) ||
      !Number.isInteger(payload.max_capacity) ||
      payload.max_capacity < 1
    ) {
      return createUnavailableOccupancy(id);
    }

    return {
      tripInstanceId: payload.trip_instance_id,
      currentOccupancy: payload.current_occupancy,
      maxCapacity: payload.max_capacity,
      occupancyPercentage: Math.floor((payload.current_occupancy * 100) / payload.max_capacity),
      capacityStatus: payload.status,
    };
  } catch {
    // NFR1, NFR2: timeout, network error, or invalid JSON degrades gracefully to UNAVAILABLE.
    return createUnavailableOccupancy(id);
  } finally {
    clearTimeout(timerId);
    if (signal) {
      signal.removeEventListener("abort", onParentAbort);
    }
  }
}

// The service did not answer: network error, timeout or 5xx (WS-05).
export class ServiceUnavailableError extends Error {
  constructor(message = "Ticketing service unavailable") {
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

async function request(path, { method = "GET", body, headers = {}, auth = false, timeoutMs = TIMEOUT_MS, signal } = {}) {
  const controller = new AbortController();
  const abort = () => controller.abort();
  if (signal?.aborted) abort();
  signal?.addEventListener("abort", abort, { once: true });
  const timer = setTimeout(abort, timeoutMs);
  const allHeaders = { Accept: "application/json", ...headers };
  if (body !== undefined) allHeaders["Content-Type"] = "application/json";
  if (auth) {
    const token = getToken();
    if (token) allHeaders.Authorization = `Bearer ${token}`;
  }
  // The timeout covers the whole exchange, body included: a slow body cannot exceed timeoutMs
  // (PR #53 review).
  let response, text;
  try {
    response = await fetch(`${TICKETING_URL}${path}`, {
      method,
      headers: allHeaders,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: controller.signal,
    });
    text = await response.text();
  } catch {
    throw new ServiceUnavailableError();
  } finally {
    clearTimeout(timer);
    signal?.removeEventListener("abort", abort);
  }
  if (response.status >= 500) throw new ServiceUnavailableError();
  const data = parseJson(text);
  if (!response.ok) throw new ApiError(response.status, data?.error, data?.message);
  // A success that is not JSON is not the Ticketing service (e.g. the deploy answering 200 with
  // the web app's HTML for /ticketing): show the feature as unavailable (WS-05, PR #53 review).
  if (data === undefined) throw new ServiceUnavailableError("Ticketing answered with a non-JSON response");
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

export function listTicketTypes(options) {
  return request("/api/ticket-types", options);
}

// purchaseTicket buys a ticket; the same idempotencyKey must be reused when retrying the same
// attempt, so a retry never creates a second ticket (NFR3, WS-03).
export function purchaseTicket(ticketTypeId, idempotencyKey, options) {
  return request("/api/tickets", {
    ...options,
    method: "POST",
    auth: true,
    headers: { "Idempotency-Key": idempotencyKey },
    body: { ticket_type_id: ticketTypeId },
  });
}

export function listMyTickets(options) {
  return request("/api/tickets/me", { ...options, auth: true });
}

// FR14: send one filter value to the Staff-only history endpoint.
export function listValidations(filter, id, options) {
  const query = new URLSearchParams({ [filter]: id });
  return request(`/api/validations?${query}`, { ...options, auth: true });
}

import { expireSession, getSession, protectedWrite } from "../auth.js";
import { ApiError, requestCore, ServiceUnavailableError } from "./core.js";

export { ApiError, ServiceUnavailableError } from "./core.js";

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

  try {
    const payload = await readTripOccupancy(id, { signal, timeoutMs, baseUrl });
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
  }
}

// FR15/FR16: Staff consumes the observation fields directly. Passenger tracking
// maps this same public read to its existing capacity badge and failure state.
export function readTripOccupancy(id, { timeoutMs = OCCUPANCY_TIMEOUT_MS, baseUrl = getDefaultBaseUrl(), signal } = {}) {
  return request(`/api/occupancy/${encodeURIComponent(id)}`, { timeoutMs, baseUrl, signal });
}

async function request(path, { method = "GET", body, headers = {}, timeoutMs = TIMEOUT_MS, signal, baseUrl = TICKETING_URL } = {}) {
  const controller = new AbortController();
  const abort = () => controller.abort();
  if (signal?.aborted) abort();
  signal?.addEventListener("abort", abort, { once: true });
  const timer = setTimeout(abort, timeoutMs);
  const allHeaders = { Accept: "application/json", ...headers };
  if (body !== undefined) allHeaders["Content-Type"] = "application/json";
  // The timeout covers the whole exchange, body included: a slow body cannot exceed timeoutMs
  // (PR #53 review).
  let response, text;
  try {
    response = await fetch(`${baseUrl.replace(/\/$/, "")}${path}`, {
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

async function withSession(request) {
  const session = getSession();
  try {
    return await request();
  } catch (error) {
    if (error.status === 401) expireSession(session);
    throw error;
  }
}

export function listTicketTypes(options) {
  return requestCore("/api/ticketing/ticket-types", options);
}

export function purchaseTicket(ticketTypeId, idempotencyKey, options) {
  return withSession(() => protectedWrite("/api/ticketing/tickets", { ticket_type_id: ticketTypeId }, {
    ...options,
    headers: { ...options?.headers, "Idempotency-Key": idempotencyKey },
  }));
}

export function listMyTickets(options) {
  return withSession(() => requestCore("/api/ticketing/tickets/me", options));
}

// FR14: use the Core session for the Staff-only validation history.
export function listValidations(filter, id, options) {
  const query = new URLSearchParams({ [filter]: id });
  return withSession(() => requestCore("/api/ticketing/validations?" + query, options));
}

// FR13/NFR3: the Core session authorizes the write; the same key survives retries.
export function validateTicket(ticketId, tripId, idempotencyKey, options) {
  return withSession(() => protectedWrite("/api/ticketing/validations", {
    ticket_id: ticketId, trip_instance_id: tripId,
  }, {
    timeoutMs: 11000,
    ...options,
    headers: { ...options?.headers, "Idempotency-Key": idempotencyKey },
  }));
}

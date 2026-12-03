// Client for the Ticketing service REST API (contracts/openapi/ticketing.yaml). Ticket pages must
// show the feature as unavailable instead of breaking when this service is down (NFR1).

import { getToken } from "../auth.js";

// Base URL of the Ticketing service. In development Vite proxies /ticketing to it.
export const TICKETING_URL = import.meta.env.VITE_TICKETING_URL ?? "/ticketing";

export const TIMEOUT_MS = 5000;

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

async function request(path, { method = "GET", body, headers = {}, auth = false, timeoutMs = TIMEOUT_MS } = {}) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  const allHeaders = { Accept: "application/json", ...headers };
  if (body !== undefined) allHeaders["Content-Type"] = "application/json";
  if (auth) {
    const token = getToken();
    if (token) allHeaders.Authorization = `Bearer ${token}`;
  }
  let response;
  try {
    response = await fetch(`${TICKETING_URL}${path}`, {
      method,
      headers: allHeaders,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: controller.signal,
    });
  } catch {
    throw new ServiceUnavailableError();
  } finally {
    clearTimeout(timer);
  }
  if (response.status >= 500) throw new ServiceUnavailableError();
  const data = await response.json().catch(() => null);
  if (!response.ok) throw new ApiError(response.status, data?.error, data?.message);
  return data;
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

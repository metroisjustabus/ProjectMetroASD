// Client for the Core service REST API (contracts/openapi/core.yaml).

function getDefaultBaseUrl() {
  return (import.meta.env?.VITE_CORE_API_BASE_URL ?? "").replace(/\/$/, "");
}

/**
 * Fetches a projected dated trip instance from GET /api/trips/{trip_instance_id} (FR5, IN-02).
 */
export async function fetchTripById(tripInstanceId, { signal, baseUrl } = {}) {
  const id = typeof tripInstanceId === "string" ? tripInstanceId.trim() : "";
  if (!id) {
    const error = new Error("Trip instance ID is required");
    error.status = 400;
    throw error;
  }

  const resolvedBase = (baseUrl ?? getDefaultBaseUrl()).replace(/\/$/, "");
  const response = await fetch(
    `${resolvedBase}/api/trips/${encodeURIComponent(id)}`,
    {
      signal,
      headers: {
        Accept: "application/json",
      },
    }
  );

  if (!response.ok) {
    let message = `Failed to load trip (${response.status})`;
    try {
      const payload = await response.json();
      if (payload && typeof payload.error === "string" && payload.error.trim()) {
        message = payload.error;
      }
    } catch {
      // Ignore non-JSON error payloads and retain the HTTP status message.
    }
    const error = new Error(message);
    error.status = response.status;
    throw error;
  }

  const trip = await response.json();
  return {
    tripInstanceId: trip.id,
    lineId: trip.line_id,
    status: trip.status,
    disruption: trip.disruption && {
      type: trip.disruption.type,
      delayMinutes: trip.disruption.delay_minutes,
      divertedToLine: trip.disruption.diverted_to_line,
      message: trip.disruption.message,
    },
    stops: trip.stops.map((stop) => ({
      stopId: stop.stop_id,
      name: stop.name,
      scheduledArrivalUtc: stop.scheduled_arrival_utc,
      estimatedArrivalUtc: stop.estimated_arrival_utc,
      stopStatus: stop.stop_status,
      divertedFromLine: stop.diverted_from_line,
    })),
  };
}

export class ServiceUnavailableError extends Error {
  constructor() {
    super("The service is temporarily unavailable.");
    this.name = "ServiceUnavailableError";
  }
}

export class ApiError extends Error {
  constructor(status, code, message, details) {
    super(message || `Request failed (${status}).`);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    // The whole error body, e.g. attempts_left and retry_after_seconds on sign-in (spec 038).
    this.details = details;
  }
}

// FR1 and WS-05: keep the session on the Core origin and apply the timeout to the full response.
export async function requestCore(path, { method = "GET", body, headers, signal, cache, timeoutMs = 5000 } = {}) {
  const requestHeaders = new Headers(headers);
  requestHeaders.set("Accept", "application/json");
  if (body !== undefined) requestHeaders.set("Content-Type", "application/json");
  const controller = new AbortController();
  const cancel = () => controller.abort();
  if (signal?.aborted) cancel();
  signal?.addEventListener("abort", cancel, { once: true });
  const timeout = setTimeout(cancel, timeoutMs);
  try {
    const response = await fetch(path, {
      method,
      credentials: "same-origin",
      cache,
      redirect: "error",
      headers: requestHeaders,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: controller.signal,
    });
    if (response.status >= 500) throw new ServiceUnavailableError();
    if (response.status === 204) return null;
    const data = await response.json().catch(() => undefined);
    if (controller.signal.aborted) throw new ServiceUnavailableError();
    if (!response.ok) throw new ApiError(response.status, data?.error, data?.message, data);
    if (data === undefined) throw new ServiceUnavailableError();
    return data;
  } catch (error) {
    if (error instanceof ApiError) throw error;
    throw new ServiceUnavailableError();
  } finally {
    clearTimeout(timeout);
    signal?.removeEventListener("abort", cancel);
  }
}

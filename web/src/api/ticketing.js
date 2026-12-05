// Client for the Ticketing service REST API (contracts/openapi/ticketing.yaml). Ticket pages must
// show the feature as unavailable instead of breaking when this service is down (NFR1, NFR2).

export const OCCUPANCY_TIMEOUT_MS = 2000;

const VALID_CAPACITY_STATUSES = new Set([
  "LOW",
  "MEDIUM",
  "FULL",
  "UNAVAILABLE",
]);

function getDefaultBaseUrl() {
  return (import.meta.env?.VITE_TICKETING_API_BASE_URL ?? "").replace(/\/$/, "");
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
      !payload ||
      typeof payload.capacityStatus !== "string" ||
      !VALID_CAPACITY_STATUSES.has(payload.capacityStatus)
    ) {
      return createUnavailableOccupancy(id);
    }

    return {
      tripInstanceId: payload.tripInstanceId ?? id,
      currentOccupancy:
        typeof payload.currentOccupancy === "number"
          ? payload.currentOccupancy
          : null,
      maxCapacity:
        typeof payload.maxCapacity === "number" ? payload.maxCapacity : null,
      occupancyPercentage:
        typeof payload.occupancyPercentage === "number"
          ? payload.occupancyPercentage
          : null,
      capacityStatus: payload.capacityStatus,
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

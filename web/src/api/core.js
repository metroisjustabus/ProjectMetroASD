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

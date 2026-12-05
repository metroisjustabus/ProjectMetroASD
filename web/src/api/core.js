// Client for the Core service REST API (contracts/openapi/core.yaml).

function getDefaultBaseUrl() {
  return (import.meta.env?.VITE_CORE_API_BASE_URL ?? "").replace(/\/$/, "");
}

/**
 * Fetches a projected dated trip instance from GET /api/trips/{tripInstanceId} (FR5, IN-02).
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

  return response.json();
}

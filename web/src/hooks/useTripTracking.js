import { useCallback, useEffect, useState } from "react";
import { fetchTripById } from "../api/core";
import {
  OCCUPANCY_TIMEOUT_MS,
  createUnavailableOccupancy,
  fetchTripOccupancy,
} from "../api/ticketing";

// AM-08, FR5.3: Poll every 5 seconds; isolated in a hook so it can be swapped for SSE later.
export const TRIP_POLL_INTERVAL_MS = 5000;

/**
 * Polls trip details (Core) and capacity metrics (Ticketing) every 5 seconds.
 * Occupancy failures are isolated so trip tracking keeps rendering (NFR1, NFR2).
 */
export function useTripTracking(
  tripInstanceId,
  {
    pollIntervalMs = TRIP_POLL_INTERVAL_MS,
    occupancyTimeoutMs = OCCUPANCY_TIMEOUT_MS,
    coreBaseUrl,
    ticketingBaseUrl,
  } = {}
) {
  const normalizedId =
    typeof tripInstanceId === "string" ? tripInstanceId.trim() : "";

  const [state, setState] = useState({
    forTripId: "",
    trip: null,
    occupancy: null,
    error: null,
    lastUpdatedUtc: null,
  });
  const [refreshCounter, setRefreshCounter] = useState(0);

  const refresh = useCallback(() => {
    setRefreshCounter((c) => c + 1);
  }, []);

  useEffect(() => {
    if (!normalizedId) {
      return undefined;
    }

    let cancelled = false;
    let activeController = null;

    const runPoll = () => {
      if (activeController) {
        activeController.abort();
      }
      const controller = new AbortController();
      activeController = controller;

      // Start both requests in parallel so a slow/failing occupancy service never delays Core trip rendering.
      fetchTripById(normalizedId, {
        signal: controller.signal,
        baseUrl: coreBaseUrl,
      })
        .then((tripData) => {
          if (cancelled || controller.signal.aborted) {
            return;
          }
          setState((prev) => ({
            forTripId: normalizedId,
            trip: tripData,
            occupancy:
              prev.forTripId === normalizedId ? prev.occupancy : null,
            error: null,
            lastUpdatedUtc: new Date().toISOString(),
          }));
        })
        .catch((err) => {
          if (
            cancelled ||
            controller.signal.aborted ||
            err?.name === "AbortError"
          ) {
            return;
          }
          setState((prev) => ({
            forTripId: normalizedId,
            trip: prev.forTripId === normalizedId ? prev.trip : null,
            occupancy:
              prev.forTripId === normalizedId ? prev.occupancy : null,
            error: {
              message: err?.message || "Failed to load trip details",
              status: err?.status ?? null,
            },
            lastUpdatedUtc:
              prev.forTripId === normalizedId ? prev.lastUpdatedUtc : null,
          }));
        });

      fetchTripOccupancy(normalizedId, {
        signal: controller.signal,
        timeoutMs: occupancyTimeoutMs,
        baseUrl: ticketingBaseUrl,
      }).then((occupancyData) => {
        if (cancelled || controller.signal.aborted) {
          return;
        }
        setState((prev) => ({
          forTripId: normalizedId,
          trip: prev.forTripId === normalizedId ? prev.trip : null,
          occupancy: occupancyData ?? createUnavailableOccupancy(normalizedId),
          error: prev.forTripId === normalizedId ? prev.error : null,
          lastUpdatedUtc:
            prev.forTripId === normalizedId ? prev.lastUpdatedUtc : null,
        }));
      });
    };

    runPoll();
    const intervalId = setInterval(runPoll, pollIntervalMs);

    return () => {
      cancelled = true;
      clearInterval(intervalId);
      if (activeController) {
        activeController.abort();
      }
    };
  }, [
    normalizedId,
    pollIntervalMs,
    occupancyTimeoutMs,
    coreBaseUrl,
    ticketingBaseUrl,
    refreshCounter,
  ]);

  if (!normalizedId) {
    return {
      trip: null,
      occupancy: null,
      loading: false,
      error: null,
      lastUpdatedUtc: null,
      refresh,
    };
  }

  const isCurrentTrip = state.forTripId === normalizedId;
  const trip = isCurrentTrip ? state.trip : null;
  const occupancy = isCurrentTrip ? state.occupancy : null;
  const error = isCurrentTrip ? state.error : null;
  const lastUpdatedUtc = isCurrentTrip ? state.lastUpdatedUtc : null;
  const loading = !isCurrentTrip || (trip === null && error === null);

  return {
    trip,
    occupancy,
    loading,
    error,
    lastUpdatedUtc,
    refresh,
  };
}

import { act, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import TripTrackingPage from "./TripTrackingPage";

function jsonResponse(body, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

describe("TripTrackingPage (FR5 + FR16)", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("renders an on-time trip in Europe/Lisbon with Low Occupancy (AC-1)", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch").mockImplementation((url) => {
      if (String(url).includes("/api/trips/")) {
        return Promise.resolve(
          jsonResponse({
            tripInstanceId: "trip-2026-07-15-L1-0805",
            lineId: "L1",
            status: "ON_TIME",
            disruption: null,
            stops: [
              {
                stopId: "S01",
                name: "Estação Central",
                scheduledArrivalUtc: "2026-07-15T08:05:00Z",
                estimatedArrivalUtc: "2026-07-15T08:05:00Z",
                stopStatus: "ON_TIME",
              },
            ],
          })
        );
      }
      return Promise.resolve(
        jsonResponse({
          tripInstanceId: "trip-2026-07-15-L1-0805",
          currentOccupancy: 10,
          maxCapacity: 50,
          occupancyPercentage: 20,
          capacityStatus: "LOW",
        })
      );
    });

    render(<TripTrackingPage tripInstanceId="trip-2026-07-15-L1-0805" />);

    await waitFor(() => {
      expect(screen.getByTestId("trip-status-badge")).toHaveTextContent(
        "ON_TIME"
      );
    });

    // Summer UTC 08:05 converts to 09:05 in Europe/Lisbon (WEST, UTC+1).
    const stopRow = screen.getByTestId("stop-row-S01");
    expect(stopRow).toHaveTextContent("Estação Central");
    expect(stopRow).toHaveTextContent("09:05");

    await waitFor(() => {
      expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
        "Capacity: Low Occupancy"
      );
    });
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it("renders a delayed trip with updated times and Full capacity (AC-2)", async () => {
    vi.spyOn(globalThis, "fetch").mockImplementation((url) => {
      if (String(url).includes("/api/trips/")) {
        return Promise.resolve(
          jsonResponse({
            tripInstanceId: "trip-2026-12-02-L12-0805",
            lineId: "L12",
            status: "DELAYED",
            disruption: {
              type: "DELAY",
              delayMinutes: 10,
              divertedToLine: null,
              message: "Traffic congestion on Avenida Central",
            },
            stops: [
              {
                stopId: "S01",
                name: "Estação Central",
                scheduledArrivalUtc: "2026-12-02T08:05:00Z",
                estimatedArrivalUtc: "2026-12-02T08:15:00Z",
                stopStatus: "DELAYED",
              },
            ],
          })
        );
      }
      return Promise.resolve(
        jsonResponse({
          tripInstanceId: "trip-2026-12-02-L12-0805",
          currentOccupancy: 46,
          maxCapacity: 50,
          occupancyPercentage: 92,
          capacityStatus: "FULL",
        })
      );
    });

    render(<TripTrackingPage tripInstanceId="trip-2026-12-02-L12-0805" />);

    await waitFor(() => {
      expect(screen.getByTestId("trip-status-badge")).toHaveTextContent(
        "DELAYED"
      );
    });

    expect(screen.getByTestId("disruption-banner")).toHaveTextContent(
      "Disruption: DELAY (+10 min)"
    );
    expect(screen.getByTestId("disruption-banner")).toHaveTextContent(
      "Traffic congestion on Avenida Central"
    );

    const stopRow = screen.getByTestId("stop-row-S01");
    expect(stopRow).toHaveTextContent("Scheduled: 08:05");
    expect(stopRow).toHaveTextContent("Estimated: 08:15");

    await waitFor(() => {
      expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
        "Capacity: Full"
      );
    });
  });

  it("renders cancelled and diverted stop statuses including Diverted from line X (FR5.2)", async () => {
    vi.spyOn(globalThis, "fetch").mockImplementation((url) => {
      if (String(url).includes("/api/trips/")) {
        return Promise.resolve(
          jsonResponse({
            tripInstanceId: "trip-2026-12-02-L2-1700",
            lineId: "L2",
            status: "DIVERTED",
            disruption: {
              type: "DIVERSION",
              delayMinutes: null,
              divertedToLine: "L1",
              message: "Roadworks on Rua da Sofia",
            },
            stops: [
              {
                stopId: "S02",
                name: "Praça Velha",
                scheduledArrivalUtc: "2026-12-02T17:10:00Z",
                estimatedArrivalUtc: null,
                stopStatus: "NOT_SERVED",
              },
              {
                stopId: "S09",
                name: "Avenida Alternativa",
                scheduledArrivalUtc: "2026-12-02T17:15:00Z",
                estimatedArrivalUtc: "2026-12-02T17:15:00Z",
                stopStatus: "DIVERTED_FROM_LINE",
                divertedFromLine: "L2",
              },
              {
                stopId: "S03",
                name: "Terminal Sul",
                scheduledArrivalUtc: "2026-12-02T17:25:00Z",
                estimatedArrivalUtc: null,
                stopStatus: "CANCELLED",
              },
            ],
          })
        );
      }
      return Promise.resolve(
        jsonResponse({
          tripInstanceId: "trip-2026-12-02-L2-1700",
          currentOccupancy: 25,
          maxCapacity: 80,
          occupancyPercentage: 31,
          capacityStatus: "LOW",
        })
      );
    });

    render(<TripTrackingPage tripInstanceId="trip-2026-12-02-L2-1700" />);

    await waitFor(() => {
      expect(screen.getByTestId("trip-status-badge")).toHaveTextContent(
        "DIVERTED"
      );
    });

    expect(screen.getByTestId("disruption-banner")).toHaveTextContent(
      "Diverted to line L1"
    );
    expect(screen.getByTestId("stop-row-S02")).toHaveTextContent("NOT_SERVED");
    expect(screen.getByTestId("stop-row-S02")).toHaveTextContent("Estimated: —");
    expect(screen.getByTestId("stop-row-S09")).toHaveTextContent(
      "DIVERTED_FROM_LINE"
    );
    expect(screen.getByTestId("stop-row-S09")).toHaveTextContent(
      "Diverted from line L2"
    );
    expect(screen.getByTestId("stop-row-S03")).toHaveTextContent("CANCELLED");
  });

  it("degrades gracefully to Capacity: Unavailable when occupancy returns 503 or network error (AC-3, NFR1, NFR2)", async () => {
    const fetchMock = vi
      .spyOn(globalThis, "fetch")
      .mockImplementation((url) => {
        if (String(url).includes("/api/trips/")) {
          return Promise.resolve(
            jsonResponse({
              tripInstanceId: "trip-2026-12-02-L12-0805",
              lineId: "L12",
              status: "ON_TIME",
              disruption: null,
              stops: [
                {
                  stopId: "S01",
                  name: "Estação Central",
                  scheduledArrivalUtc: "2026-12-02T08:05:00Z",
                  estimatedArrivalUtc: "2026-12-02T08:05:00Z",
                  stopStatus: "ON_TIME",
                },
              ],
            })
          );
        }
        return Promise.resolve(
          jsonResponse({ error: "ticketing unavailable" }, 503)
        );
      });

    const { rerender } = render(
      <TripTrackingPage tripInstanceId="trip-2026-12-02-L12-0805" />
    );

    await waitFor(() => {
      expect(screen.getByTestId("stop-row-S01")).toBeInTheDocument();
    });
    await waitFor(() => {
      expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
        "Capacity: Unavailable"
      );
    });

    // Also verify network rejection on occupancy does not break trip rendering.
    fetchMock.mockImplementation((url) => {
      if (String(url).includes("/api/trips/")) {
        return Promise.resolve(
          jsonResponse({
            tripInstanceId: "trip-2026-12-02-L12-0900",
            lineId: "L12",
            status: "ON_TIME",
            disruption: null,
            stops: [
              {
                stopId: "S02",
                name: "Praça da República",
                scheduledArrivalUtc: "2026-12-02T09:00:00Z",
                estimatedArrivalUtc: "2026-12-02T09:00:00Z",
                stopStatus: "ON_TIME",
              },
            ],
          })
        );
      }
      return Promise.reject(new TypeError("Failed to fetch"));
    });

    rerender(<TripTrackingPage tripInstanceId="trip-2026-12-02-L12-0900" />);

    await waitFor(() => {
      expect(screen.getByTestId("stop-row-S02")).toBeInTheDocument();
    });
    await waitFor(() => {
      expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
        "Capacity: Unavailable"
      );
    });
  });

  it("aborts slow occupancy calls after timeout and renders Capacity: Unavailable without blocking trip (NFR1, NFR2)", async () => {
    vi.useFakeTimers();

    vi.spyOn(globalThis, "fetch").mockImplementation((url, options) => {
      if (String(url).includes("/api/trips/")) {
        return Promise.resolve(
          jsonResponse({
            tripInstanceId: "trip-timeout",
            lineId: "L3",
            status: "ON_TIME",
            disruption: null,
            stops: [
              {
                stopId: "S01",
                name: "Estação Central",
                scheduledArrivalUtc: "2026-12-02T10:00:00Z",
                estimatedArrivalUtc: "2026-12-02T10:00:00Z",
                stopStatus: "ON_TIME",
              },
            ],
          })
        );
      }
      // Simulate hanging Ticketing endpoint that rejects only when aborted.
      return new Promise((_, reject) => {
        options?.signal?.addEventListener("abort", () => {
          const abortErr = new Error("Aborted");
          abortErr.name = "AbortError";
          reject(abortErr);
        });
      });
    });

    render(
      <TripTrackingPage
        tripInstanceId="trip-timeout"
        occupancyTimeoutMs={2000}
        pollIntervalMs={5000}
      />
    );

    // Core trip resolves immediately without waiting for the 2s occupancy timeout.
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(screen.getByTestId("stop-row-S01")).toBeInTheDocument();
    expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
      "Capacity: Checking..."
    );

    // Advance 2 seconds so occupancy timeout aborts and degrades to Unavailable.
    await act(async () => {
      await vi.advanceTimersByTimeAsync(2000);
    });

    expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
      "Capacity: Unavailable"
    );
  });

  it("polls trip and occupancy every 5 seconds and cleans up on unmount (AM-08, FR5.3)", async () => {
    vi.useFakeTimers();

    let pollCount = 0;
    const fetchMock = vi
      .spyOn(globalThis, "fetch")
      .mockImplementation((url) => {
        if (String(url).includes("/api/trips/")) {
          pollCount += 1;
          if (pollCount === 1) {
            return Promise.resolve(
              jsonResponse({
                tripInstanceId: "trip-poll",
                lineId: "L1",
                status: "ON_TIME",
                disruption: null,
                stops: [
                  {
                    stopId: "S01",
                    name: "Estação Central",
                    scheduledArrivalUtc: "2026-12-02T08:05:00Z",
                    estimatedArrivalUtc: "2026-12-02T08:05:00Z",
                    stopStatus: "ON_TIME",
                  },
                ],
              })
            );
          }
          return Promise.resolve(
            jsonResponse({
              tripInstanceId: "trip-poll",
              lineId: "L1",
              status: "DELAYED",
              disruption: {
                type: "DELAY",
                delayMinutes: 5,
                divertedToLine: null,
                message: "Minor delay",
              },
              stops: [
                {
                  stopId: "S01",
                  name: "Estação Central",
                  scheduledArrivalUtc: "2026-12-02T08:05:00Z",
                  estimatedArrivalUtc: "2026-12-02T08:10:00Z",
                  stopStatus: "DELAYED",
                },
              ],
            })
          );
        }

        return Promise.resolve(
          jsonResponse({
            tripInstanceId: "trip-poll",
            currentOccupancy: pollCount <= 1 ? 15 : 46,
            maxCapacity: 50,
            occupancyPercentage: pollCount <= 1 ? 30 : 92,
            capacityStatus: pollCount <= 1 ? "LOW" : "FULL",
          })
        );
      });

    const { unmount } = render(<TripTrackingPage tripInstanceId="trip-poll" />);

    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(screen.getByTestId("trip-status-badge")).toHaveTextContent(
      "ON_TIME"
    );
    expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
      "Capacity: Low Occupancy"
    );
    expect(fetchMock).toHaveBeenCalledTimes(2);

    // Advance 5 seconds -> triggers second poll without manual reload.
    await act(async () => {
      await vi.advanceTimersByTimeAsync(5000);
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(fetchMock).toHaveBeenCalledTimes(4);
    expect(screen.getByTestId("trip-status-badge")).toHaveTextContent(
      "DELAYED"
    );
    expect(screen.getByTestId("stop-row-S01")).toHaveTextContent(
      "Estimated: 08:10"
    );
    expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
      "Capacity: Full"
    );

    // Unmount and advance another 10 seconds -> no more polls.
    unmount();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(10000);
    });
    expect(fetchMock).toHaveBeenCalledTimes(4);
  });

  it("renders error alert when Core trip lookup returns 404", async () => {
    vi.spyOn(globalThis, "fetch").mockImplementation((url) => {
      if (String(url).includes("/api/trips/")) {
        return Promise.resolve(
          jsonResponse({ error: "trip instance not found" }, 404)
        );
      }
      return Promise.resolve(
        jsonResponse({ error: "trip instance not found" }, 404)
      );
    });

    render(<TripTrackingPage tripInstanceId="missing-trip" />);

    await waitFor(() => {
      expect(screen.getByRole("alert")).toHaveTextContent(
        "trip instance not found"
      );
    });
  });
});

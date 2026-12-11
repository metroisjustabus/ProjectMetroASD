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
            id: "trip-2026-07-15-L1-0805",
            line_id: "L1",
            status: "ON_TIME",
            disruption: null,
            stops: [
              {
                stop_id: "S01",
                name: "Estação Central",
                scheduled_arrival_utc: "2026-07-15T08:05:00Z",
                estimated_arrival_utc: "2026-07-15T08:05:00Z",
                stop_status: "ON_TIME",
              },
            ],
          })
        );
      }
      return Promise.resolve(
        jsonResponse({
          trip_instance_id: "trip-2026-07-15-L1-0805",
          current_occupancy: 10,
          max_capacity: 50,
          status: "LOW",
        })
      );
    });

    render(<TripTrackingPage tripInstanceId="trip-2026-07-15-L1-0805" />);

    await waitFor(() => {
      expect(screen.getByTestId("trip-status-badge")).toHaveTextContent(
        "On time"
      );
    });
    expect(screen.getByRole("heading", { name: "Live trip tracking" })).toBeVisible();
    expect(screen.queryByText(/trip-2026-07-15-L1-0805/)).not.toBeInTheDocument();

    // Summer UTC 08:05 converts to 09:05 in Europe/Lisbon (WEST, UTC+1).
    const stopRow = screen.getByTestId("stop-row-S01");
    expect(stopRow).toHaveTextContent("Estação Central");
    expect(stopRow).toHaveTextContent("09:05");
    expect(stopRow).not.toHaveTextContent("S01");
    expect(stopRow).not.toHaveTextContent("On time");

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
            id: "trip-2026-12-02-L12-0805",
            line_id: "L12",
            status: "DELAYED",
            disruption: {
              type: "DELAY",
              delay_minutes: 10,
              diverted_to_line: null,
              message: "Traffic congestion on Avenida Central",
            },
            stops: [
              {
                stop_id: "S01",
                name: "Estação Central",
                scheduled_arrival_utc: "2026-12-02T08:05:00Z",
                estimated_arrival_utc: "2026-12-02T08:15:00Z",
                stop_status: "DELAYED",
              },
            ],
          })
        );
      }
      return Promise.resolve(
        jsonResponse({
          trip_instance_id: "trip-2026-12-02-L12-0805",
          current_occupancy: 46,
          max_capacity: 50,
          status: "FULL",
        })
      );
    });

    render(<TripTrackingPage tripInstanceId="trip-2026-12-02-L12-0805" />);

    await waitFor(() => {
      expect(screen.getByTestId("trip-status-badge")).toHaveTextContent(
        "Delayed"
      );
    });

    expect(screen.getByTestId("disruption-banner")).toHaveTextContent(
      "Delay (+10 min)"
    );
    expect(screen.getByTestId("disruption-banner")).toHaveTextContent(
      "Traffic congestion on Avenida Central"
    );

    const stopRow = screen.getByTestId("stop-row-S01");
    expect(stopRow).toHaveTextContent("Scheduled: 08:05");
    expect(stopRow).toHaveTextContent("Estimated: 08:15");
    expect(stopRow).toHaveTextContent("Delayed");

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
            id: "trip-2026-12-02-L2-1700",
            line_id: "L2",
            status: "DIVERTED",
            disruption: {
              type: "DIVERSION",
              delay_minutes: null,
              diverted_to_line: "L1",
              message: "Roadworks on Rua da Sofia",
            },
            stops: [
              {
                stop_id: "S02",
                name: "Praça Velha",
                scheduled_arrival_utc: "2026-12-02T17:10:00Z",
                estimated_arrival_utc: null,
                stop_status: "NOT_SERVED",
              },
              {
                stop_id: "S09",
                name: "Avenida Alternativa",
                scheduled_arrival_utc: "2026-12-02T17:15:00Z",
                estimated_arrival_utc: "2026-12-02T17:15:00Z",
                stop_status: "DIVERTED_FROM_LINE",
                diverted_from_line: "L2",
              },
              {
                stop_id: "S03",
                name: "Terminal Sul",
                scheduled_arrival_utc: "2026-12-02T17:25:00Z",
                estimated_arrival_utc: null,
                stop_status: "CANCELLED",
              },
            ],
          })
        );
      }
      return Promise.resolve(
        jsonResponse({
          trip_instance_id: "trip-2026-12-02-L2-1700",
          current_occupancy: 25,
          max_capacity: 80,
          status: "LOW",
        })
      );
    });

    render(<TripTrackingPage tripInstanceId="trip-2026-12-02-L2-1700" />);

    await waitFor(() => {
      expect(screen.getByTestId("trip-status-badge")).toHaveTextContent(
        "Diverted"
      );
    });

    expect(screen.getByTestId("disruption-banner")).toHaveTextContent(
      "Diverted to line L1"
    );
    expect(screen.getByTestId("stop-row-S02")).toHaveTextContent("Not served");
    expect(screen.getByTestId("stop-row-S02")).toHaveTextContent("Estimated: —");
    expect(screen.getByTestId("stop-row-S09")).toHaveTextContent(
      "Diversion stop"
    );
    expect(screen.getByTestId("stop-row-S09")).toHaveTextContent(
      "Diverted from line L2"
    );
    expect(screen.getByTestId("stop-row-S03")).toHaveTextContent("Cancelled");
  });

  it("degrades gracefully to Capacity: Unavailable when occupancy returns 503 or network error (AC-3, NFR1, NFR2)", async () => {
    const fetchMock = vi
      .spyOn(globalThis, "fetch")
      .mockImplementation((url) => {
        if (String(url).includes("/api/trips/")) {
          return Promise.resolve(
            jsonResponse({
              id: "trip-2026-12-02-L12-0805",
              line_id: "L12",
              status: "ON_TIME",
              disruption: null,
              stops: [
                {
                  stop_id: "S01",
                  name: "Estação Central",
                  scheduled_arrival_utc: "2026-12-02T08:05:00Z",
                  estimated_arrival_utc: "2026-12-02T08:05:00Z",
                  stop_status: "ON_TIME",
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
            id: "trip-2026-12-02-L12-0900",
            line_id: "L12",
            status: "ON_TIME",
            disruption: null,
            stops: [
              {
                stop_id: "S02",
                name: "Praça da República",
                scheduled_arrival_utc: "2026-12-02T09:00:00Z",
                estimated_arrival_utc: "2026-12-02T09:00:00Z",
                stop_status: "ON_TIME",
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
            id: "trip-timeout",
            line_id: "L3",
            status: "ON_TIME",
            disruption: null,
            stops: [
              {
                stop_id: "S01",
                name: "Estação Central",
                scheduled_arrival_utc: "2026-12-02T10:00:00Z",
                estimated_arrival_utc: "2026-12-02T10:00:00Z",
                stop_status: "ON_TIME",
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
                id: "trip-poll",
                line_id: "L1",
                status: "ON_TIME",
                disruption: null,
                stops: [
                  {
                    stop_id: "S01",
                    name: "Estação Central",
                    scheduled_arrival_utc: "2026-12-02T08:05:00Z",
                    estimated_arrival_utc: "2026-12-02T08:05:00Z",
                    stop_status: "ON_TIME",
                  },
                ],
              })
            );
          }
          return Promise.resolve(
            jsonResponse({
              id: "trip-poll",
              line_id: "L1",
              status: "DELAYED",
              disruption: {
                type: "DELAY",
                delay_minutes: 5,
                diverted_to_line: null,
                message: "Minor delay",
              },
              stops: [
                {
                  stop_id: "S01",
                  name: "Estação Central",
                  scheduled_arrival_utc: "2026-12-02T08:05:00Z",
                  estimated_arrival_utc: "2026-12-02T08:10:00Z",
                  stop_status: "DELAYED",
                },
              ],
            })
          );
        }

        return Promise.resolve(
          jsonResponse({
            trip_instance_id: "trip-poll",
            current_occupancy: pollCount <= 1 ? 15 : 46,
            max_capacity: 50,
            status: pollCount <= 1 ? "LOW" : "FULL",
          })
        );
      });

    const { unmount } = render(<TripTrackingPage tripInstanceId="trip-poll" />);

    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(screen.getByTestId("trip-status-badge")).toHaveTextContent(
      "On time"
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
      "Delayed"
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

  it("identifies the dated trip and marks stops reached after midnight (spec 035, R4)", async () => {
    vi.spyOn(globalThis, "fetch").mockImplementation((url) => {
      if (String(url).includes("/api/trips/")) {
        return Promise.resolve(
          jsonResponse({
            id: "trip-late",
            line_id: "L2",
            status: "ON_TIME",
            disruption: null,
            stops: [
              { stop_id: "S01", name: "Coimbra-B", scheduled_arrival_utc: "2026-12-19T23:40:00Z",
                estimated_arrival_utc: "2026-12-19T23:40:00Z", stop_status: "ON_TIME" },
              { stop_id: "S02", name: "Aeminium", scheduled_arrival_utc: "2026-12-20T00:11:00Z",
                estimated_arrival_utc: null, stop_status: "ON_TIME" },
            ],
          })
        );
      }
      return Promise.resolve(jsonResponse({ trip_instance_id: "trip-late", current_occupancy: 0, max_capacity: 80, status: "LOW" }));
    });

    render(<TripTrackingPage tripInstanceId="trip-late" />);

    const date = await screen.findByTestId("trip-service-date");
    // Winter: Lisbon is UTC, so the first stop is on Saturday 19 December.
    expect(date).toHaveTextContent("Service date: Saturday 19 December 2026");
    expect(date.querySelector("time")).toHaveAttribute("dateTime", "2026-12-19");
    expect(screen.getByTestId("stop-row-S01")).toHaveTextContent("23:40");
    expect(screen.getByTestId("stop-row-S01")).not.toHaveTextContent("December");
    expect(screen.getByTestId("stop-row-S02")).toHaveTextContent("00:11 (Sunday 20 December)");
  });
});

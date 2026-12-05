import CapacityBadge from "../../components/CapacityBadge";
import { useTripTracking } from "../../hooks/useTripTracking";
import {
  DISPLAY_TIMEZONE,
  formatLisbonTime,
} from "../../utils/time";

const TRIP_STATUS_STYLES = {
  ON_TIME: { background: "#dcfce7", color: "#166534", border: "#86efac" },
  DELAYED: { background: "#fef3c7", color: "#92400e", border: "#fcd34d" },
  DIVERTED: { background: "#dbeafe", color: "#1e40af", border: "#93c5fd" },
  CANCELLED: { background: "#fee2e2", color: "#991b1b", border: "#fca5a5" },
};

const STOP_STATUS_STYLES = {
  ON_TIME: { background: "#dcfce7", color: "#166534" },
  DELAYED: { background: "#fef3c7", color: "#92400e" },
  CANCELLED: { background: "#fee2e2", color: "#991b1b" },
  NOT_SERVED: { background: "#f3f4f6", color: "#4b5563" },
  DIVERTED_FROM_LINE: { background: "#dbeafe", color: "#1e40af" },
};

/**
 * Public passenger trip tracking page (FR5, FR16, IN-02).
 * Polls trip and occupancy data every 5 seconds (AM-08) and isolates occupancy
 * failures so trip schedules remain visible (NFR1, NFR2).
 */
export default function TripTrackingPage({
  tripInstanceId,
  pollIntervalMs,
  occupancyTimeoutMs,
  coreBaseUrl,
  ticketingBaseUrl,
  onBack,
}) {
  const { trip, occupancy, loading, error, lastUpdatedUtc, refresh } =
    useTripTracking(tripInstanceId, {
      pollIntervalMs,
      occupancyTimeoutMs,
      coreBaseUrl,
      ticketingBaseUrl,
    });

  const trimmedId =
    typeof tripInstanceId === "string" ? tripInstanceId.trim() : "";

  if (!trimmedId) {
    return (
      <section
        style={{
          fontFamily: "system-ui, sans-serif",
          padding: "2rem",
          maxWidth: 780,
          margin: "0 auto",
        }}
      >
        {onBack ? (
          <button type="button" onClick={onBack} style={backButtonStyle}>
            Back
          </button>
        ) : null}
        <h1>Trip Tracking</h1>
        <p>Enter or select a trip instance ID to inspect live status.</p>
      </section>
    );
  }

  if (loading && !trip) {
    return (
      <section
        style={{
          fontFamily: "system-ui, sans-serif",
          padding: "2rem",
          maxWidth: 780,
          margin: "0 auto",
        }}
      >
        {onBack ? (
          <button type="button" onClick={onBack} style={backButtonStyle}>
            Back
          </button>
        ) : null}
        <h1>Trip Tracking</h1>
        <p role="status">Loading trip {trimmedId}...</p>
      </section>
    );
  }

  if (error && !trip) {
    return (
      <section
        style={{
          fontFamily: "system-ui, sans-serif",
          padding: "2rem",
          maxWidth: 780,
          margin: "0 auto",
        }}
      >
        {onBack ? (
          <button type="button" onClick={onBack} style={backButtonStyle}>
            Back
          </button>
        ) : null}
        <h1>Trip Tracking</h1>
        <div
          role="alert"
          style={{
            padding: "1rem",
            borderRadius: 8,
            background: "#fee2e2",
            color: "#991b1b",
            border: "1px solid #fca5a5",
            marginBottom: "1rem",
          }}
        >
          <strong>Unable to load trip:</strong> {error.message}
        </div>
        <button type="button" onClick={refresh} style={actionButtonStyle}>
          Retry
        </button>
      </section>
    );
  }

  const tripStatus = trip?.status ?? "ON_TIME";
  const tripStatusStyle =
    TRIP_STATUS_STYLES[tripStatus] ?? TRIP_STATUS_STYLES.ON_TIME;
  const stops = Array.isArray(trip?.stops) ? trip.stops : [];

  return (
    <section
      style={{
        fontFamily: "system-ui, sans-serif",
        padding: "2rem",
        maxWidth: 820,
        margin: "0 auto",
        color: "#111827",
      }}
    >
      {onBack ? (
        <button type="button" onClick={onBack} style={backButtonStyle}>
          ← Back
        </button>
      ) : null}

      <header
        style={{
          display: "flex",
          flexWrap: "wrap",
          justifyContent: "space-between",
          alignItems: "flex-start",
          gap: "1rem",
          paddingBottom: "1rem",
          borderBottom: "1px solid #e5e7eb",
        }}
      >
        <div>
          <p
            style={{
              margin: 0,
              fontSize: "0.875rem",
              color: "#4b5563",
              fontWeight: 600,
            }}
          >
            Line {trip.lineId}
          </p>
          <h1 style={{ margin: "0.2rem 0 0.4rem", fontSize: "1.6rem" }}>
            Trip {trip.tripInstanceId}
          </h1>
          <p style={{ margin: 0, fontSize: "0.85rem", color: "#6b7280" }}>
            Times shown in {DISPLAY_TIMEZONE}
            {lastUpdatedUtc
              ? ` · Last updated ${formatLisbonTime(lastUpdatedUtc)}`
              : ""}
          </p>
        </div>

        <div
          style={{
            display: "flex",
            flexWrap: "wrap",
            gap: "0.5rem",
            alignItems: "center",
          }}
        >
          <span
            data-testid="trip-status-badge"
            style={{
              padding: "0.3rem 0.75rem",
              borderRadius: 999,
              fontSize: "0.875rem",
              fontWeight: 700,
              background: tripStatusStyle.background,
              color: tripStatusStyle.color,
              border: `1px solid ${tripStatusStyle.border}`,
            }}
          >
            {tripStatus}
          </span>
          <CapacityBadge occupancy={occupancy} loading={occupancy === null} />
        </div>
      </header>

      {trip.disruption ? (
        <div
          role="region"
          aria-label="Active disruption"
          data-testid="disruption-banner"
          style={{
            marginTop: "1rem",
            padding: "0.9rem 1rem",
            borderRadius: 8,
            background: "#fffbeb",
            border: "1px solid #fcd34d",
            color: "#78350f",
          }}
        >
          <div style={{ fontWeight: 700, marginBottom: "0.25rem" }}>
            Disruption: {trip.disruption.type}
            {typeof trip.disruption.delayMinutes === "number"
              ? ` (+${trip.disruption.delayMinutes} min)`
              : ""}
            {trip.disruption.divertedToLine
              ? ` · Diverted to line ${trip.disruption.divertedToLine}`
              : ""}
          </div>
          {trip.disruption.message ? (
            <div style={{ fontSize: "0.95rem" }}>{trip.disruption.message}</div>
          ) : null}
        </div>
      ) : null}

      <div style={{ marginTop: "1.5rem" }}>
        <div
          style={{
            display: "flex",
            justifyContent: "space-between",
            alignItems: "center",
            marginBottom: "0.75rem",
          }}
        >
          <h2 style={{ margin: 0, fontSize: "1.15rem" }}>Stops Timeline</h2>
          <button type="button" onClick={refresh} style={actionButtonStyle}>
            Refresh now
          </button>
        </div>

        {stops.length === 0 ? (
          <p style={{ color: "#6b7280" }}>No stops scheduled for this trip.</p>
        ) : (
          <ol
            aria-label="Trip stops"
            style={{
              listStyle: "none",
              padding: 0,
              margin: 0,
              display: "grid",
              gap: "0.65rem",
            }}
          >
            {stops.map((stop, index) => {
              const stopStatusStyle =
                STOP_STATUS_STYLES[stop.stopStatus] ??
                STOP_STATUS_STYLES.ON_TIME;
              const scheduledFormatted = formatLisbonTime(
                stop.scheduledArrivalUtc
              );
              const estimatedFormatted = formatLisbonTime(
                stop.estimatedArrivalUtc
              );
              const isInactive =
                stop.stopStatus === "CANCELLED" ||
                stop.stopStatus === "NOT_SERVED";

              return (
                <li
                  key={`${stop.stopId}-${index}`}
                  data-testid={`stop-row-${stop.stopId}`}
                  style={{
                    display: "grid",
                    gridTemplateColumns: "1fr auto",
                    gap: "0.75rem",
                    alignItems: "center",
                    padding: "0.85rem 1rem",
                    borderRadius: 8,
                    border: "1px solid #e5e7eb",
                    background: isInactive ? "#f9fafb" : "#ffffff",
                    opacity: isInactive ? 0.8 : 1,
                  }}
                >
                  <div>
                    <div
                      style={{
                        fontWeight: 600,
                        textDecoration: isInactive ? "line-through" : "none",
                      }}
                    >
                      {stop.name}{" "}
                      <span style={{ color: "#6b7280", fontWeight: 400 }}>
                        ({stop.stopId})
                      </span>
                    </div>

                    <div
                      style={{
                        display: "flex",
                        flexWrap: "wrap",
                        gap: "0.75rem",
                        marginTop: "0.3rem",
                        fontSize: "0.9rem",
                        color: "#374151",
                      }}
                    >
                      <span>
                        Scheduled:{" "}
                        <time dateTime={stop.scheduledArrivalUtc}>
                          {scheduledFormatted}
                        </time>
                      </span>
                      <span>
                        Estimated:{" "}
                        {stop.estimatedArrivalUtc ? (
                          <time dateTime={stop.estimatedArrivalUtc}>
                            <strong>{estimatedFormatted}</strong>
                          </time>
                        ) : (
                          <span>—</span>
                        )}
                      </span>
                    </div>

                    {stop.divertedFromLine ? (
                      <div
                        style={{
                          marginTop: "0.3rem",
                          fontSize: "0.85rem",
                          fontWeight: 600,
                          color: "#1e40af",
                        }}
                      >
                        Diverted from line {stop.divertedFromLine}
                      </div>
                    ) : null}
                  </div>

                  <div>
                    <span
                      style={{
                        display: "inline-block",
                        padding: "0.2rem 0.6rem",
                        borderRadius: 999,
                        fontSize: "0.75rem",
                        fontWeight: 700,
                        background: stopStatusStyle.background,
                        color: stopStatusStyle.color,
                      }}
                    >
                      {stop.stopStatus}
                    </span>
                  </div>
                </li>
              );
            })}
          </ol>
        )}
      </div>
    </section>
  );
}

const backButtonStyle = {
  marginBottom: "1rem",
  padding: "0.35rem 0.75rem",
  borderRadius: 6,
  border: "1px solid #d1d5db",
  background: "#ffffff",
  cursor: "pointer",
  fontSize: "0.875rem",
};

const actionButtonStyle = {
  padding: "0.4rem 0.85rem",
  borderRadius: 6,
  border: "1px solid #d1d5db",
  background: "#ffffff",
  cursor: "pointer",
  fontSize: "0.875rem",
  fontWeight: 500,
};

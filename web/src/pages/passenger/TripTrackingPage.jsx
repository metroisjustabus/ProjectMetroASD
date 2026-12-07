import CapacityBadge from "../../components/CapacityBadge";
import { useTripTracking } from "../../hooks/useTripTracking";
import { DISPLAY_TIMEZONE, formatLisbonTime } from "../../utils/time";

const TRIP_STATUS_CLASS = {
  ON_TIME: "status-pill--ok",
  DELAYED: "status-pill--warn",
  DIVERTED: "status-pill--diverted",
  CANCELLED: "status-pill--bad",
};

const STOP_STATUS_CLASS = {
  ON_TIME: "status-pill--ok",
  DELAYED: "status-pill--warn",
  CANCELLED: "status-pill--bad",
  NOT_SERVED: "status-pill--muted",
  DIVERTED_FROM_LINE: "status-pill--diverted",
};

const KNOWN_LINE_CLASSES = new Set(["L1", "L2", "L3", "L4"]);

function lineBulletClass(lineId) {
  return KNOWN_LINE_CLASSES.has(lineId) ? `bul ${lineId}` : "bul";
}

function disruptionBannerClass(type) {
  if (type === "CANCELLATION") {
    return "disruption-banner disruption-banner--cancelled";
  }
  if (type === "DIVERSION") {
    return "disruption-banner disruption-banner--diverted";
  }
  return "disruption-banner";
}

/**
 * Public passenger trip tracking page (FR5, FR16, IN-02) styled with the approved
 * MetroIsJustABus visual design tokens (AGENTS.md §9.6).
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
      <section className="tracking-page">
        {onBack ? (
          <div className="tracking-toolbar">
            <button type="button" onClick={onBack} className="btn o">
              Back
            </button>
          </div>
        ) : null}
        <div className="panel">
          <h1>Trip Tracking</h1>
          <p className="muted">
            Enter or select a trip instance ID to inspect live status.
          </p>
        </div>
      </section>
    );
  }

  if (loading && !trip) {
    return (
      <section className="tracking-page">
        {onBack ? (
          <div className="tracking-toolbar">
            <button type="button" onClick={onBack} className="btn o">
              Back
            </button>
          </div>
        ) : null}
        <div className="panel">
          <h1>Trip Tracking</h1>
          <p role="status" className="muted">
            Loading trip {trimmedId}...
          </p>
        </div>
      </section>
    );
  }

  if (error && !trip) {
    return (
      <section className="tracking-page">
        {onBack ? (
          <div className="tracking-toolbar">
            <button type="button" onClick={onBack} className="btn o">
              Back
            </button>
          </div>
        ) : null}
        <div className="panel" style={{ display: "grid", gap: "1rem" }}>
          <h1>Trip Tracking</h1>
          <div role="alert" className="error-card">
            <strong>Unable to load trip:</strong> {error.message}
          </div>
          <div>
            <button type="button" onClick={refresh} className="btn y">
              Retry
            </button>
          </div>
        </div>
      </section>
    );
  }

  const tripStatus = trip?.status ?? "ON_TIME";
  const tripStatusClass =
    TRIP_STATUS_CLASS[tripStatus] ?? TRIP_STATUS_CLASS.ON_TIME;
  const stops = Array.isArray(trip?.stops) ? trip.stops : [];

  return (
    <section className="tracking-page">
      {onBack ? (
        <div className="tracking-toolbar">
          <button type="button" onClick={onBack} className="btn o">
            ← Back
          </button>
        </div>
      ) : null}

      <header className="tracking-hero">
        <div className="tracking-flag">
          <span className={lineBulletClass(trip.lineId)}>{trip.lineId}</span>
          <span className="flag-line">Line {trip.lineId}</span>
        </div>

        <div className="tracking-summary">
          <div>
            <h1 className="tracking-title">Trip {trip.tripInstanceId}</h1>
            <p className="tracking-meta num">
              Times shown in {DISPLAY_TIMEZONE}
              {lastUpdatedUtc
                ? ` · Last updated ${formatLisbonTime(lastUpdatedUtc)}`
                : ""}
            </p>
          </div>

          <div className="tracking-badges">
            <span
              data-testid="trip-status-badge"
              className={`status-pill ${tripStatusClass}`}
            >
              {tripStatus}
            </span>
            <CapacityBadge occupancy={occupancy} loading={occupancy === null} />
          </div>
        </div>
      </header>

      {trip.disruption ? (
        <div
          role="region"
          aria-label="Active disruption"
          data-testid="disruption-banner"
          className={disruptionBannerClass(trip.disruption.type)}
        >
          <div className="disruption-title">
            Disruption: {trip.disruption.type}
            {typeof trip.disruption.delayMinutes === "number"
              ? ` (+${trip.disruption.delayMinutes} min)`
              : ""}
            {trip.disruption.divertedToLine
              ? ` · Diverted to line ${trip.disruption.divertedToLine}`
              : ""}
          </div>
          {trip.disruption.message ? (
            <div className="disruption-message">{trip.disruption.message}</div>
          ) : null}
        </div>
      ) : null}

      <div className="timeline-card">
        <div className="timeline-head">
          <h2>Stops Timeline</h2>
          <button type="button" onClick={refresh} className="btn y">
            Refresh now
          </button>
        </div>

        {stops.length === 0 ? (
          <p className="muted" style={{ padding: "1.25rem", margin: 0 }}>
            No stops scheduled for this trip.
          </p>
        ) : (
          <ol aria-label="Trip stops" className="stop-list">
            {stops.map((stop, index) => {
              const stopStatusClass =
                STOP_STATUS_CLASS[stop.stopStatus] ?? STOP_STATUS_CLASS.ON_TIME;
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
                  className={
                    isInactive ? "stop-row stop-row--inactive" : "stop-row"
                  }
                >
                  <div>
                    <div className="stop-name">
                      {stop.name}{" "}
                      <span className="stop-id">({stop.stopId})</span>
                    </div>

                    <div className="stop-times">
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
                      <div className="stop-diversion-note">
                        Diverted from line {stop.divertedFromLine}
                      </div>
                    ) : null}
                  </div>

                  <div>
                    <span className={`status-pill ${stopStatusClass}`}>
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

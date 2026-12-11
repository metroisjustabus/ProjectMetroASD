import CapacityBadge from "../../components/CapacityBadge";
import FollowButton from "../../components/FollowButton.jsx";
import { useTripTracking } from "../../hooks/useTripTracking";
import { DISPLAY_TIMEZONE, formatLisbonTime } from "../../utils/time";
import { formatPassageTime, formatServiceDay, lisbonServiceDate } from "../../format.js";

const STATUS_DISPLAY = {
  ON_TIME: { label: "On time", className: "status-pill--ok" },
  DELAYED: { label: "Delayed", className: "status-pill--warn" },
  DIVERTED: { label: "Diverted", className: "status-pill--diverted" },
  CANCELLED: { label: "Cancelled", className: "status-pill--bad" },
  NOT_SERVED: { label: "Not served", className: "status-pill--muted" },
  DIVERTED_FROM_LINE: { label: "Diversion stop", className: "status-pill--diverted" },
};

const UNKNOWN_STATUS = {
  label: "Status unavailable",
  className: "status-pill--muted",
};

const DISRUPTION_LABELS = {
  CANCELLATION: "Trip cancelled",
  DELAY: "Delay",
  DIVERSION: "Route diversion",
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

// Spec 035, R4: a dated trip is identified by its Lisbon service date, the day of its first stop. The
// trip API has no date field, so it is derived from the timeline (MI-09).
function tripServiceDate(stops) {
  const first = stops.find((stop) => stop.scheduledArrivalUtc)?.scheduledArrivalUtc;
  if (!first || Number.isNaN(new Date(first).getTime())) return null;
  return lisbonServiceDate(first);
}

// A stop reached after midnight carries its own day, so its time is not read as the service date's.
function formatStopTime(utcTimestamp, serviceDate) {
  if (!serviceDate || !utcTimestamp || Number.isNaN(new Date(utcTimestamp).getTime())) {
    return formatLisbonTime(utcTimestamp);
  }
  return formatPassageTime(utcTimestamp, serviceDate);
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
            Choose a departure to see its live status.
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
            Loading trip…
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

  const tripStatus = STATUS_DISPLAY[trip.status] ?? UNKNOWN_STATUS;
  const stops = Array.isArray(trip?.stops) ? trip.stops : [];
  const serviceDate = tripServiceDate(stops);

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
            <h1 className="tracking-title">Live trip tracking</h1>
            {serviceDate ? (
              <p className="tracking-date" data-testid="trip-service-date">
                Service date:{" "}
                <time dateTime={serviceDate}>
                  {formatServiceDay(serviceDate)} {serviceDate.slice(0, 4)}
                </time>
              </p>
            ) : null}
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
              className={`status-pill ${tripStatus.className}`}
            >
              {tripStatus.label}
            </span>
            <CapacityBadge occupancy={occupancy} loading={occupancy === null} />
            <FollowButton targetType="TRIP_INSTANCE" targetId={tripInstanceId} label="trip" />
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
            {DISRUPTION_LABELS[trip.disruption.type] ?? "Service update"}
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
              const stopStatus = STATUS_DISPLAY[stop.stopStatus] ?? UNKNOWN_STATUS;
              const scheduledFormatted = formatStopTime(
                stop.scheduledArrivalUtc,
                serviceDate
              );
              const estimatedFormatted = formatStopTime(
                stop.estimatedArrivalUtc,
                serviceDate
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
                    <div className="stop-name">{stop.name}</div>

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

                  {stopStatus !== STATUS_DISPLAY.ON_TIME ? (
                    <div>
                      <span className={`status-pill ${stopStatus.className}`}>
                        {stopStatus.label}
                      </span>
                    </div>
                  ) : null}
                </li>
              );
            })}
          </ol>
        )}
      </div>
    </section>
  );
}

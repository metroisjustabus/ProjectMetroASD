import { useEffect, useState } from "react";
import { getDirectDepartures, getTripStopSchedules, listStops } from "../../api/network.js";
import LineSymbol from "../../components/LineSymbol.jsx";
import CapacityBadge from "../../components/CapacityBadge.jsx";
import { fetchTripOccupancy } from "../../api/ticketing.js";
import { formatPassageTime, formatServiceDay, lisbonServiceDate, serviceMinutes } from "../../format.js";
import { lineTitle } from "../../lines.js";

// FR5 (PR #76): find a direct trip by origin, destination and date, then open its tracking.
// Spec 017 (SH-13, SH-15, SH-16): laid out as the design planner: From ⇅ To, then Date, Leave at and
// Search. Like the design, it opens on Coimbra-B → Lousã - Estação and lists the next trips at once.
// `query` lives in App so the fields and the last search survive a visit to the tracking page:
// { originId, destinationId, date, time, submitted: { originId, destinationId, date, time } | null }.
// SH-16: `time` ("Leave at") starts at the current Lisbon time, so a search lists the departures
// closest to it first; cleared, today lists what has not left yet and another date the whole day.

function RequestError({ message, onRetry }) {
  return (
    <div className="trip-finder-feedback">
      <p role="alert">{message}</p>
      <button type="button" className="btn o" onClick={onRetry}>Try again</button>
    </div>
  );
}

const FIRST_RESULTS = 3;
const MORE_RESULTS = 5;
const STATUS_TEXT = { DELAYED: "Delayed", CANCELLED: "Cancelled", DIVERTED: "Diverted" };

const minutesBetween = (from, to) => Math.round((Date.parse(to) - Date.parse(from)) / 60000);

function stopNotServed(stop) {
  return stop?.service_effect === "NOT_SERVED" || stop?.status === "NOT_SERVED" || stop?.status === "SKIPPED";
}

function isServed(stop) {
  return stop?.status === "SERVED" && stop.service_effect !== "CANCELLED" && !stopNotServed(stop);
}

// One departure; its arrival, terminal and status come from the trip's stop occurrences.
// If they cannot be read, the row still shows the departure (NFR1).
function DepartureOption({ departure, destinationId, date, stopNames, originName, onOpenTrip }) {
  const [trip, setTrip] = useState(null);
  const [occupancy, setOccupancy] = useState(null);
  useEffect(() => {
    const controller = new AbortController();
    getTripStopSchedules(departure.trip_instance_id, controller.signal)
      .then((value) => {
        if (!controller.signal.aborted) setTrip(value);
      })
      .catch(() => {});
    // Spec 030 (FR16, NFR1): the row's own trip capacity; any failure shows "Unavailable".
    fetchTripOccupancy(departure.trip_instance_id, { signal: controller.signal }).then((value) => {
      if (!controller.signal.aborted) setOccupancy(value);
    });
    return () => controller.abort();
  }, [departure.trip_instance_id]);

  // FR7/FR8, AM-11: the timetable contains planned passages. The detail projects
  // cancellations and omitted stops onto the individual stop occurrences.
  const originIndex = trip?.stops.findIndex((stop) => stop.id === departure.id) ?? -1;
  const origin = trip?.stops[originIndex];
  const destinations = origin ? trip.stops.slice(originIndex + 1).filter((stop) => stop.stop_id === destinationId) : [];
  const arrival = destinations.find(isServed) ?? destinations[0];
  const routeUnavailable = trip && (!isServed(origin) || !isServed(arrival));
  const terminal = trip?.stops.length ? stopNames.get(trip.stops[trip.stops.length - 1].stop_id) : "";
  const status = STATUS_TEXT[trip?.status];
  const leaves = formatPassageTime(departure.scheduled_departure, date);
  return (
    <button type="button" className="opt" onClick={() => onOpenTrip(departure.trip_instance_id)}>
      <LineSymbol code={departure.line_code} small />
      <span>
        <span className="t num">{leaves}{arrival && ` → ${formatPassageTime(arrival.scheduled_arrival, date)}`}</span>
        <small>
          {lineTitle({ code: departure.line_code })} · {terminal ? `towards ${terminal}` : `leaves ${originName}`}
          {status && <span className={`opt-status opt-${trip.status.toLowerCase()}`}> · {status}</span>}
        </small>
        {routeUnavailable && (
          <small><span className="opt-status opt-cancelled">
            {stopNotServed(origin) && "Origin stop not served · "}
            {stopNotServed(arrival) && "Destination stop not served · "}
            Route unavailable
          </span></small>
        )}
        <CapacityBadge occupancy={occupancy} loading={occupancy === null} compact />
      </span>
      <b className="num">
        {arrival && !routeUnavailable ? `${minutesBetween(departure.scheduled_departure, arrival.scheduled_arrival)} min` : "Track ›"}
      </b>
    </button>
  );
}

// The opening search moves to the next day by itself when today's trips are over (SH-15).
function AutoNextDay({ onNextDay }) {
  useEffect(() => {
    onNextDay(true);
  }, [onNextDay]);
  return <p role="status">Loading departures…</p>;
}

function TripDepartures({ originId, originName, destinationId, date, time, stopNames, automatic, movedFromToday, onOpenTrip, onNextDay }) {
  const [results, setResults] = useState(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [shown, setShown] = useState(FIRST_RESULTS);

  useEffect(() => {
    const controller = new AbortController();
    getDirectDepartures(originId, destinationId, date, controller.signal)
      .then((timetable) => {
        // The moment of the answer decides which departures have already left.
        if (!controller.signal.aborted) setResults({ ...timetable, loadedAt: Date.now() });
      })
      .catch(() => {
        if (!controller.signal.aborted) setFailed(true);
      });
    return () => controller.abort();
  }, [originId, destinationId, date, attempt]);

  if (failed) {
    return <RequestError message="Could not load departures." onRetry={() => {
      setFailed(false);
      setAttempt((value) => value + 1);
    }} />;
  }
  if (!results) return <p role="status">Loading departures…</p>;
  // With "Leave at", list from that time; without it, today lists what has not left yet and
  // another date lists the whole day.
  const today = date === lisbonServiceDate();
  const [hours, minutes] = time ? time.split(":").map(Number) : [];
  const upcoming = results.schedules.filter((departure) => (time
    ? serviceMinutes(departure.scheduled_departure, date) >= hours * 60 + minutes
    : !today || Date.parse(departure.scheduled_departure) >= results.loadedAt));
  if (!upcoming.length && automatic && today) return <AutoNextDay onNextDay={onNextDay} />;
  if (!results.schedules.length) return <p role="status">No direct departures found for these stops on this date.</p>;
  if (!upcoming.length) {
    return (
      <div className="trip-finder-feedback">
        <p role="status">{time ? `No direct departures after ${time} on this date.` : "No more direct departures today."}</p>
        <button type="button" className="btn o" onClick={() => onNextDay()}>See tomorrow</button>
      </div>
    );
  }

  return (
    <div className="opts">
      {movedFromToday && <p className="muted-on-dark">No more trips today; showing the next day.</p>}
      <p className="opts-h">
        {time ? `From ${time}, ${formatServiceDay(date)}` : today ? "Next departures" : `Departures on ${formatServiceDay(date)}`}
      </p>
      <ul aria-label="Direct departures">
        {upcoming.slice(0, shown).map((departure) => (
          <li key={departure.id}>
            <DepartureOption departure={departure} destinationId={destinationId} date={date}
              stopNames={stopNames} originName={originName} onOpenTrip={onOpenTrip} />
          </li>
        ))}
      </ul>
      {upcoming.length > shown && (
        <button type="button" className="opts-more" onClick={() => setShown((value) => value + MORE_RESULTS)}>
          Show more ({upcoming.length - shown} left)
        </button>
      )}
      {results.is_demo && <p className="muted">Demo timetable</p>}
    </div>
  );
}

function StopField({ id, label, value, otherStopId, stops, onChange }) {
  return (
    <div className="trip-finder-field">
      <label htmlFor={id}>{label}</label>
      <select id={id} className="field-input" value={value} onChange={(event) => onChange(event.target.value)}>
        <option value="">Choose a stop</option>
        {stops.map((stop) => (
          <option key={stop.id} value={stop.id} disabled={stop.id === otherStopId}>{stop.name}</option>
        ))}
      </select>
    </div>
  );
}

const DEFAULT_ROUTE = ["Coimbra-B", "Lousã - Estação"];

function nextDay(date) {
  const day = new Date(`${date}T12:00:00Z`);
  day.setUTCDate(day.getUTCDate() + 1);
  return day.toISOString().slice(0, 10);
}

export default function TripFinder({ query, onQueryChange, onOpenTrip }) {
  const [stops, setStops] = useState(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const { originId, destinationId, date, submitted } = query;
  const time = query.time ?? "";

  useEffect(() => {
    const controller = new AbortController();
    listStops(controller.signal)
      .then((items) => {
        if (!controller.signal.aborted) {
          setStops([...items].sort((a, b) => a.name.localeCompare(b.name, "pt-PT")));
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) setFailed(true);
      });
    return () => controller.abort();
  }, [attempt]);

  // SH-15: an untouched planner starts on the design's route and searches at once.
  const untouched = !originId && !destinationId && !submitted;
  useEffect(() => {
    if (!stops || !untouched) return;
    const [origin, destination] = DEFAULT_ROUTE.map((name) => stops.find((stop) => stop.name === name)?.id);
    if (origin && destination) {
      onQueryChange({ ...query, originId: origin, destinationId: destination,
        submitted: { originId: origin, destinationId: destination, date, time, automatic: true } });
    }
  }, [stops, untouched, query, date, time, onQueryChange]);

  const known = (id) => stops?.some((stop) => stop.id === id);
  const canSearch = known(originId) && known(destinationId) && originId !== destinationId && Boolean(date);
  const update = (change) => onQueryChange({ ...query, ...change });

  return (
    <section className="trip-finder" aria-labelledby="trip-finder-heading">
      <h2 id="trip-finder-heading">Where are you going today?</h2>
      {failed && <RequestError message="Could not load the stops." onRetry={() => {
        setFailed(false);
        setAttempt((value) => value + 1);
      }} />}
      {!stops && !failed && <p role="status">Loading stops…</p>}
      {stops?.length === 0 && <p role="status">No stops available.</p>}
      {!!stops?.length && (
        <form className="trip-finder-form" onSubmit={(event) => {
          event.preventDefault();
          if (canSearch) update({ submitted: { originId, destinationId, date, time } });
        }}>
          <div className="r">
            <StopField id="trip-origin" label="From" value={originId} otherStopId={destinationId} stops={stops}
              onChange={(stopId) => update({ originId: stopId })} />
            <button type="button" className="swap" aria-label="Swap origin and destination"
              onClick={() => update({
                originId: destinationId, destinationId: originId,
                // As in the design, swapping a searched route searches again.
                submitted: submitted && destinationId && originId
                  ? { originId: destinationId, destinationId: originId, date, time } : submitted,
              })}>⇅</button>
            <StopField id="trip-destination" label="To" value={destinationId} otherStopId={originId} stops={stops}
              onChange={(stopId) => update({ destinationId: stopId })} />
          </div>
          <div className="r2">
            <div className="trip-finder-field">
              <label htmlFor="trip-date">Date</label>
              <input id="trip-date" className="field-input" type="date" value={date} required
                onChange={(event) => update({ date: event.target.value })} />
            </div>
            <div className="trip-finder-field">
              <label htmlFor="trip-time">Leave at</label>
              <input id="trip-time" className="field-input" type="time" value={time}
                onChange={(event) => update({ time: event.target.value })} />
            </div>
            <button type="submit" className="btn y" disabled={!canSearch}>Search</button>
          </div>
        </form>
      )}
      {submitted && known(submitted.originId) && known(submitted.destinationId) && (
        <TripDepartures
          key={JSON.stringify(submitted)}
          originId={submitted.originId}
          originName={stops.find((stop) => stop.id === submitted.originId).name}
          destinationId={submitted.destinationId}
          date={submitted.date}
          time={submitted.time ?? ""}
          stopNames={new Map(stops.map((stop) => [stop.id, stop.name]))}
          onOpenTrip={onOpenTrip}
          automatic={Boolean(submitted.automatic)}
          movedFromToday={Boolean(submitted.movedFromToday)}
          onNextDay={(automatic = false) => {
            const date = nextDay(submitted.date);
            // The next day starts from its first trip.
            update({ date, time: "", submitted: { ...submitted, date, time: "", automatic: false, movedFromToday: automatic } });
          }}
        />
      )}
    </section>
  );
}

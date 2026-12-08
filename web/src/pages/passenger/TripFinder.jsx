import { useEffect, useState } from "react";
import { getDirectDepartures, listStops } from "../../api/network.js";
import LineSymbol from "../../components/LineSymbol.jsx";
import { formatPassageTime } from "../../format.js";
import { lineTitle } from "../../lines.js";

// FR5 (PR #76): find a direct trip by origin, destination and date, then open its tracking.
// Spec 017 (SH-13): laid out as the design planner: From ⇅ To, then Date + Search; no time field.
// `query` lives in App so the fields and the last search survive a visit to the tracking page:
// { originId, destinationId, date, submitted: { originId, destinationId, date } | null }.

function RequestError({ message, onRetry }) {
  return (
    <div className="trip-finder-feedback">
      <p role="alert">{message}</p>
      <button type="button" className="btn o" onClick={onRetry}>Try again</button>
    </div>
  );
}

function TripDepartures({ originId, originName, destinationId, date, onOpenTrip }) {
  const [results, setResults] = useState(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    getDirectDepartures(originId, destinationId, date, controller.signal)
      .then((timetable) => {
        if (!controller.signal.aborted) setResults(timetable);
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
  if (!results.schedules.length) return <p role="status">No direct departures found for these stops on this date.</p>;

  return (
    <div className="opts">
      <ul aria-label="Direct departures">
        {results.schedules.map((departure) => (
          <li key={departure.id}>
            <button type="button" className="opt" onClick={() => onOpenTrip(departure.trip_instance_id)}>
              <LineSymbol code={departure.line_code} small />
              <span>
                <span className="t num">{formatPassageTime(departure.scheduled_departure, date)}</span>
                <small>{lineTitle({ code: departure.line_code })} · leaves {originName}</small>
              </span>
              <b>Track ›</b>
            </button>
          </li>
        ))}
      </ul>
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

export default function TripFinder({ query, onQueryChange, onOpenTrip }) {
  const [stops, setStops] = useState(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const { originId, destinationId, date, submitted } = query;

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
          if (canSearch) update({ submitted: { originId, destinationId, date } });
        }}>
          <div className="r">
            <StopField id="trip-origin" label="From" value={originId} otherStopId={destinationId} stops={stops}
              onChange={(stopId) => update({ originId: stopId })} />
            <button type="button" className="swap" aria-label="Swap origin and destination"
              onClick={() => update({ originId: destinationId, destinationId: originId })}>⇅</button>
            <StopField id="trip-destination" label="To" value={destinationId} otherStopId={originId} stops={stops}
              onChange={(stopId) => update({ destinationId: stopId })} />
          </div>
          <div className="r2">
            <div className="trip-finder-field">
              <label htmlFor="trip-date">Date</label>
              <input id="trip-date" className="field-input" type="date" value={date} required
                onChange={(event) => update({ date: event.target.value })} />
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
          onOpenTrip={onOpenTrip}
        />
      )}
    </section>
  );
}

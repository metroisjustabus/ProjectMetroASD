import { useEffect, useState } from "react";
import { getDirectDepartures, listStops } from "../../api/network.js";
import { formatPassageTime } from "../../format.js";

function RequestError({ message, onRetry }) {
  return (
    <div className="trip-finder-feedback">
      <p role="alert">{message}</p>
      <button type="button" className="btn o" onClick={onRetry}>Try again</button>
    </div>
  );
}

function TripDepartures({ originId, destinationId, date, onOpenTrip }) {
  const [results, setResults] = useState(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [selectedId, setSelectedId] = useState("");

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

  const selected = results.schedules.find((departure) => departure.id === selectedId);
  return (
    <form className="trip-finder-fields" onSubmit={(event) => {
      event.preventDefault();
      if (selected) onOpenTrip(selected.trip_instance_id);
    }}>
      <div className="trip-finder-field">
        <label htmlFor="trip-departure">Departure from origin</label>
        <select id="trip-departure" className="field-input" value={selectedId} onChange={(event) => setSelectedId(event.target.value)} required>
          <option value="">Choose a departure</option>
          {results.schedules.map((departure) => (
            <option key={departure.id} value={departure.id}>
              {formatPassageTime(departure.scheduled_departure, date)} · {departure.line_code}
            </option>
          ))}
        </select>
        {results.is_demo && <p className="muted">Demo timetable</p>}
      </div>
      <button type="submit" className="btn y" disabled={!selected}>Track trip</button>
    </form>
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
  const { originId, destinationId, date } = query;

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

  return (
    <section className="panel trip-finder" aria-labelledby="trip-finder-heading">
      <h2 id="trip-finder-heading">Find a trip</h2>
      {failed && <RequestError message="Could not load the stops." onRetry={() => {
        setFailed(false);
        setAttempt((value) => value + 1);
      }} />}
      {!stops && !failed && <p role="status">Loading stops…</p>}
      {stops?.length === 0 && <p role="status">No stops available.</p>}
      {!!stops?.length && (
        <div className="trip-finder-fields">
          <StopField id="trip-origin" label="Origin stop" value={originId} otherStopId={destinationId} stops={stops}
            onChange={(stopId) => onQueryChange({ ...query, originId: stopId })} />
          <StopField id="trip-destination" label="Destination stop" value={destinationId} otherStopId={originId} stops={stops}
            onChange={(stopId) => onQueryChange({ ...query, destinationId: stopId })} />
          <div className="trip-finder-field">
            <label htmlFor="trip-date">Service date</label>
            <input id="trip-date" className="field-input" type="date" value={date}
              onChange={(event) => onQueryChange({ ...query, date: event.target.value })} />
          </div>
        </div>
      )}
      {originId && destinationId && date &&
        stops?.some((stop) => stop.id === originId) && stops.some((stop) => stop.id === destinationId) && (
          <TripDepartures
            key={JSON.stringify([originId, destinationId, date])}
            originId={originId}
            destinationId={destinationId}
            date={date}
            onOpenTrip={onOpenTrip}
          />
        )}
    </section>
  );
}

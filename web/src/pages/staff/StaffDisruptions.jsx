// Spec 020 (FR6-FR8, MI-04): staff registers delays, cancellations and diversions of a dated trip,
// resolves them and resumes the trip. The Core checks the staff role and CSRF on every write.
import { useEffect, useState } from "react";
import { getTripStopSchedules, listLines, listLineTrips, listStops } from "../../api/network.js";
import {
  createDisruption, getTripDisruptions, recordDelay, resolveDisruption, resumeDisruption,
} from "../../api/disruptions.js";
import { formatLisbon, lisbonClock, lisbonServiceDate } from "../../format.js";

const TRIP_STATUS = { NORMAL: "On time", DELAYED: "Delayed", CANCELLED: "Cancelled", DIVERTED: "Diverted" };
const TYPE = { DELAY: "Delay", CANCELLATION: "Cancellation", DIVERSION: "Diversion" };
const EFFECT = { CANCELLED: "Cancelled", NOT_SERVED: "Not served" };
const DIRECTION = { OUTBOUND: "Outbound", INBOUND: "Inbound" };

function errorText(error) {
  if (error?.status === 400 || error?.status === 409) return error.message || "The Core refused this change.";
  if (error?.status === 404) return "This trip or record no longer exists.";
  return "The Core is unavailable. Try again.";
}

// What staff may do now, following the Core lifecycle (spec 012 and spec 019).
function availableActions(trip, history) {
  const current = history.disruptions.find((d) => d.id === history.current_disruption_id);
  if (current?.status === "ACTIVE") return ["resolve"];
  if (current?.resolution_outcome === "AWAITING_RESUME" && !current.resumed_at) return ["resume"];
  if (current) return [];
  if (trip.status === "NORMAL" || trip.status === "DELAYED") return ["delay", "cancel", "divert"];
  return [];
}

// "HH:MM" in Lisbon, or "—" when the Core sent no valid time.
function clock(iso) {
  const instant = new Date(iso);
  return iso && !Number.isNaN(instant.getTime()) ? lisbonClock(instant) : "—";
}

const ACTION_LABEL = { delay: "Delay", cancel: "Cancel", divert: "Divert", resolve: "Resolve", resume: "Resume" };

function OccurrenceSelect({ label, stops, names, value, onChange }) {
  return (
    <label>
      {label}
      <select required value={value} onChange={(event) => onChange(event.target.value)}>
        {stops.map((stop) => (
          <option key={stop.id} value={stop.id}>
            {stop.sequence_order}. {names.get(stop.stop_id) ?? stop.stop_id} · {clock(stop.scheduled_arrival)}
          </option>
        ))}
      </select>
    </label>
  );
}

function ActionForm({ action, trip, line, history, names, lines, onDone, onAccessError, onBusy }) {
  const served = trip.stops.filter((stop) => stop.status === "SERVED" && !stop.service_effect);
  const current = history.disruptions.find((d) => d.id === history.current_disruption_id);
  const resumable = current
    ? trip.stops.filter((stop) => stop.sequence_order >= (trip.stops.find((s) => s.id === current.first_stop_schedule_id)?.sequence_order ?? 0))
    : [];
  const [first, setFirst] = useState((action === "resume" ? resumable : served)[0]?.id ?? "");
  const [minutes, setMinutes] = useState(String(trip.delay_minutes ?? 0));
  const [description, setDescription] = useState("");
  const [destination, setDestination] = useState("");
  const [omitted, setOmitted] = useState([]);
  const [outcome, setOutcome] = useState("AWAITING_RESUME");
  const [state, setState] = useState({ status: "idle" });
  const firstOrder = served.find((stop) => stop.id === first)?.sequence_order ?? 0;
  const segment = served.filter((stop) => stop.sequence_order >= firstOrder);
  const otherLines = lines.filter((other) => other.id !== line.id);

  async function submit(event) {
    event.preventDefault();
    setState({ status: "sending" });
    onBusy(true);
    try {
      if (action === "delay") {
        await recordDelay(trip.trip_instance_id, { first_stop_schedule_id: first, delay_minutes: Number(minutes), description });
      } else if (action === "cancel") {
        await createDisruption(trip.trip_instance_id, { type: "CANCELLATION", first_stop_schedule_id: first, description });
      } else if (action === "divert") {
        await createDisruption(trip.trip_instance_id, {
          type: "DIVERSION", first_stop_schedule_id: first, description,
          destination_line_id: destination, omitted_stop_schedule_ids: omitted.filter((id) => segment.some((s) => s.id === id)),
        });
      } else if (action === "resolve") {
        await resolveDisruption(current.id, outcome);
      } else {
        await resumeDisruption(current.id, { first_stop_schedule_id: first, delay_minutes: Number(minutes) });
      }
      setState({ status: "idle" });
      onDone(`${ACTION_LABEL[action]} saved.`);
    } catch (error) {
      if (!onAccessError(error)) setState({ status: "error", message: errorText(error) });
    } finally {
      onBusy(false);
    }
  }

  const sending = state.status === "sending";
  return (
    <form className="inspection-form disruption-form" onSubmit={submit} aria-label={`${ACTION_LABEL[action]} trip`}>
      {(action === "delay" || action === "cancel" || action === "divert") && (
        <OccurrenceSelect label="From stop" stops={served} names={names} value={first} onChange={setFirst} />
      )}
      {action === "resume" && (
        <OccurrenceSelect label="First stop still to serve" stops={resumable} names={names} value={first} onChange={setFirst} />
      )}
      {(action === "delay" || action === "resume") && (
        <label>
          Total delay (minutes)
          <input type="number" min="0" step="1" required value={minutes} onChange={(event) => setMinutes(event.target.value)} />
        </label>
      )}
      {action === "divert" && (
        <label>
          Diverted to line
          <select required value={destination} onChange={(event) => setDestination(event.target.value)}>
            <option value="">Choose a line</option>
            {otherLines.map((line) => <option key={line.id} value={line.id}>{line.code} · {line.name}</option>)}
          </select>
        </label>
      )}
      {action === "divert" && (
        <fieldset className="disruption-omitted">
          <legend>Stops not served</legend>
          {segment.map((stop) => (
            <label key={stop.id}>
              <input
                type="checkbox"
                checked={omitted.includes(stop.id)}
                onChange={(event) => setOmitted((list) => event.target.checked ? [...list, stop.id] : list.filter((id) => id !== stop.id))}
              />
              {names.get(stop.stop_id) ?? stop.stop_id}
            </label>
          ))}
        </fieldset>
      )}
      {action === "resolve" && (
        <label>
          Outcome
          <select value={outcome} onChange={(event) => setOutcome(event.target.value)}>
            <option value="AWAITING_RESUME">Resolved, the trip can resume</option>
            <option value="KEEP_OUTCOME">Resolved, keep the outcome</option>
          </select>
        </label>
      )}
      {(action === "delay" || action === "cancel" || action === "divert") && (
        <label className="disruption-description">
          Message to passengers
          <input required={action !== "delay" || Number(minutes) > 0} value={description} onChange={(event) => setDescription(event.target.value)} />
        </label>
      )}
      <button className="inspection-search" type="submit" disabled={sending}>
        {sending ? "Saving…" : `Save ${ACTION_LABEL[action].toLowerCase()}`}
      </button>
      {state.status === "error" && <p role="alert">{state.message}</p>}
    </form>
  );
}

function TripDetail({ tripId, line, names, lines, busy, onBusy, onAccessError, onChanged }) {
  const [data, setData] = useState({ status: "loading" });
  const [action, setAction] = useState("");
  const [notice, setNotice] = useState("");
  const [reload, setReload] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    Promise.all([getTripStopSchedules(tripId, controller.signal), getTripDisruptions(tripId, controller.signal)])
      .then(([trip, history]) => setData({ status: "ready", trip, history, reload }))
      .catch(() => { if (!controller.signal.aborted) setData({ status: "error" }); });
    return () => controller.abort();
  }, [tripId, reload]);

  if (data.status === "loading") return <p role="status">Loading trip…</p>;
  if (data.status === "error") return <p role="alert">Could not load this trip. The Core may be unavailable.</p>;
  const { trip, history } = data;
  const actions = availableActions(trip, history);
  // SD-09: one change at a time, until the saved state is shown.
  const locked = busy || data.reload !== reload;
  const done = (message) => {
    setNotice(message);
    setAction("");
    setReload((n) => n + 1);
    onChanged();
  };

  return (
    <section className="disruption-trip" aria-labelledby="disruption-trip-heading">
      <h3 id="disruption-trip-heading">
        {line.code} trip · {TRIP_STATUS[trip.status] ?? trip.status}
        {trip.delay_minutes > 0 && ` · ${trip.delay_minutes} min late`}
      </h3>
      {notice && <p role="status">{notice}</p>}
      <div className="disruption-actions" role="group" aria-label="Actions">
        {actions.length === 0 && <p>No action available: the outcome of this trip is final.</p>}
        {actions.map((item) => (
          <button key={item} type="button" className="btn o" aria-pressed={action === item} disabled={locked}
            onClick={() => { setNotice(""); setAction(action === item ? "" : item); }}>
            {ACTION_LABEL[item]}
          </button>
        ))}
      </div>
      {action && (
        <ActionForm key={action} action={action} trip={trip} line={line} history={history} names={names} lines={lines}
          onDone={done} onAccessError={onAccessError} onBusy={onBusy} />
      )}
      <table className="disruption-stops">
        <caption>Stops</caption>
        <thead><tr><th>#</th><th>Stop</th><th>Planned</th><th>Estimated</th><th>Service</th></tr></thead>
        <tbody>
          {trip.stops.map((stop) => (
            <tr key={stop.id}>
              <td>{stop.sequence_order}</td>
              <td>{names.get(stop.stop_id) ?? stop.stop_id}</td>
              <td>{clock(stop.scheduled_arrival)}</td>
              <td>{clock(stop.estimated_arrival)}</td>
              <td>{EFFECT[stop.service_effect] ?? (stop.status === "SERVED" ? "Served" : "Not served")}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <h4>History</h4>
      {history.disruptions.length === 0 ? <p>No disruptions recorded for this trip.</p> : (
        <ul className="cards inspection-results">
          {[...history.disruptions].reverse().map((d) => (
            <li className="card" key={d.id}>
              <strong>{TYPE[d.type] ?? d.type} · {d.status === "ACTIVE" ? "Active" : "Resolved"}</strong>
              <dl>
                <dt>Message</dt><dd>{d.description}</dd>
                <dt>Started</dt><dd>{formatLisbon(d.start_time)}</dd>
                {d.end_time && <><dt>Ended</dt><dd>{formatLisbon(d.end_time)}</dd></>}
                {d.resolution_outcome && <><dt>Outcome</dt><dd>{d.resolution_outcome === "KEEP_OUTCOME" ? "Kept" : "Can resume"}</dd></>}
                {d.resumed_at && <><dt>Resumed</dt><dd>{formatLisbon(d.resumed_at)}</dd></>}
              </dl>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

export default function StaffDisruptions({ onAccessError }) {
  const [network, setNetwork] = useState({ status: "loading" });
  const [lineId, setLineId] = useState("");
  const [date, setDate] = useState(lisbonServiceDate);
  const [loadedTrips, setTrips] = useState({ key: "" });
  const [tripId, setTripId] = useState("");
  const [refresh, setRefresh] = useState(0);
  const [busy, setBusy] = useState(false); // a change is being saved (SD-09)

  useEffect(() => {
    const controller = new AbortController();
    Promise.all([listLines(controller.signal), listStops(controller.signal)])
      .then(([lines, stops]) => {
        setNetwork({ status: "ready", lines, names: new Map(stops.map((stop) => [stop.id, stop.name])) });
        setLineId((current) => current || lines[0]?.id || "");
      })
      .catch(() => { if (!controller.signal.aborted) setNetwork({ status: "error" }); });
    return () => controller.abort();
  }, []);

  const tripsKey = lineId && date ? `${lineId}|${date}|${refresh}` : "";
  useEffect(() => {
    if (!tripsKey) return undefined;
    const [line, day] = tripsKey.split("|");
    const controller = new AbortController();
    listLineTrips(line, day, controller.signal)
      .then((list) => setTrips({ key: tripsKey, status: "ready", list }))
      .catch(() => { if (!controller.signal.aborted) setTrips({ key: tripsKey, status: "error" }); });
    return () => controller.abort();
  }, [tripsKey]);
  // The list of the current query, or "loading" while it is read (a refresh keeps the old list).
  const trips = loadedTrips.key === tripsKey ? loadedTrips
    : loadedTrips.key.startsWith(`${lineId}|${date}|`) ? loadedTrips : { status: "loading" };

  if (network.status === "loading") return <p role="status">Loading the network…</p>;
  if (network.status === "error") return <p role="alert">The Core is unavailable. Reload the page to try again.</p>;

  return (
    <>
      <h2>Disruptions</h2>
      <form className="inspection-form" onSubmit={(event) => event.preventDefault()}>
        <label>
          Line
          <select value={lineId} disabled={busy} onChange={(event) => { setTripId(""); setLineId(event.target.value); }}>
            {network.lines.map((line) => <option key={line.id} value={line.id}>{line.code} · {line.name}</option>)}
          </select>
        </label>
        <label>
          Date
          <input type="date" required value={date} disabled={busy} onChange={(event) => { setTripId(""); setDate(event.target.value); }} />
        </label>
        <label>
          Trip
          <select value={tripId} onChange={(event) => setTripId(event.target.value)} disabled={busy || trips.status !== "ready"}>
            <option value="">
              {trips.status === "loading" ? "Loading trips…" : trips.status === "error" ? "Trips unavailable" : `Choose a trip (${trips.list?.length ?? 0})`}
            </option>
            {trips.status === "ready" && trips.list.map((trip) => (
              <option key={trip.id} value={trip.id}>
                {trip.departure_time.slice(0, 5)} · {DIRECTION[trip.direction] ?? trip.direction} · {TRIP_STATUS[trip.status] ?? trip.status}
              </option>
            ))}
          </select>
        </label>
      </form>
      {trips.status === "error" && <p role="alert">Could not load the trips of this line.</p>}
      {tripId && (
        <TripDetail key={tripId} tripId={tripId} line={network.lines.find((line) => line.id === lineId)}
          names={network.names} lines={network.lines} busy={busy} onBusy={setBusy} onAccessError={onAccessError} onChanged={() => setRefresh((n) => n + 1)} />
      )}
    </>
  );
}

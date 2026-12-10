import { useEffect, useState } from "react";
import { listLines, listLineTrips } from "../../api/network.js";
import { listValidations } from "../../api/ticketing.js";
import { lisbonServiceDate } from "../../format.js";
import { STAFF_ROUTE } from "../../routes.js";
import StaffOccupancy from "./StaffOccupancy.jsx";
import { ValidationList } from "./StaffInspection.jsx";
import TicketScanner from "./TicketScanner.jsx";
import { isTicketId, useValidation, validationLabel } from "./useValidation.js";

function useOptions(load, dependencies) {
  const [state, setState] = useState({ status: "loading", data: [] });
  const [retry, setRetry] = useState(0);
  const key = JSON.stringify([...dependencies, retry]);
  useEffect(() => {
    const controller = new AbortController();
    load(controller.signal).then(data => {
      if (!controller.signal.aborted) setState({ key, status: "ready", data });
    }).catch(() => {
      if (!controller.signal.aborted) setState({ key, status: "error", data: [] });
    });
    return () => controller.abort();
    // The caller supplies the identifiers used by load.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key]);
  return { ...(state.key === key ? state : { status: "loading", data: [] }), retry: () => setRetry(attempt => attempt + 1) };
}

function OptionsStatus({ options, label }) {
  if (options.status === "loading") return <p role="status">Loading {label}…</p>;
  if (options.status === "error") return <p role="alert">Could not load {label}. <button type="button" onClick={options.retry}>Retry {label}</button></p>;
  if (!options.data.length) return <p role="status">No {label} available.</p>;
  return null;
}

function ConfirmedHistory({ tripId, onAccessError }) {
  const [history, setHistory] = useState({ status: "loading" });
  const [retry, setRetry] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    listValidations("trip_instance_id", tripId, { signal: controller.signal }).then(records => {
      if (!controller.signal.aborted) {
        if (!Array.isArray(records)) throw new Error();
        setHistory({ status: "ready", records });
      }
    }).catch(error => {
      if (!controller.signal.aborted && !onAccessError(error)) setHistory({ status: "error" });
    });
    return () => controller.abort();
    // StaffAccess callback remains valid for this mounted session.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [tripId, retry]);
  return <>
    <StaffOccupancy tripId={tripId} />
    <section aria-label="Validation history">
      <h3>Validation history for this trip</h3>
      {history.status === "loading" && <p role="status">Loading validation history…</p>}
      {history.status === "error" && <p role="alert">Could not load validation history. <button onClick={() => setRetry(n => n + 1)}>Retry history</button></p>}
      {history.status === "ready" && <ValidationList records={history.records} emptyMessage="No validation history found." />}
      <a href={STAFF_ROUTE}>Open Staff inspection</a>
    </section>
  </>;
}

export default function StaffValidation({ onAccessError }) {
  const [lineId, setLine] = useState("");
  const [date, setDate] = useState(lisbonServiceDate);
  const [tripId, setTrip] = useState("");
  const [ticket, setTicket] = useState("");
  const [camera, setCamera] = useState(false);
  const lines = useOptions(listLines, []);
  const trips = useOptions(signal => lineId && date ? listLineTrips(lineId, date, signal) : Promise.resolve([]), [lineId, date]);
  const { confirm, pending, result, error, clear } = useValidation();

  useEffect(() => {
    if (error) onAccessError(error);
  }, [error, onAccessError]);

  function changeTicket(value) { setTicket(value); clear(); }
  function submit(event) {
    event.preventDefault();
    if (!isTicketId(ticket.trim()) || !tripId || !trips.data.some(trip => trip.id === tripId)) return;
    setCamera(false);
    confirm(ticket.trim(), tripId);
  }

  return <>
    <h2>Validate tickets</h2>
    <p className="muted">Select the dated trip, scan the passenger's ticket or enter its ID, then confirm.</p>
    <form className="panel staff-validation-form" onSubmit={submit}>
      <label>Line
        <select aria-label="Line" value={lineId} disabled={pending} onChange={event => { setLine(event.target.value); setTrip(""); clear(); }}>
          <option value="">Choose a line</option>
          {lines.data.map(line => <option key={line.id} value={line.id}>{line.code} · {line.name}</option>)}
        </select>
      </label>
      <OptionsStatus options={lines} label="lines" />
      <label>Service date
        <input type="date" required value={date} disabled={pending} onChange={event => { setDate(event.target.value); setTrip(""); clear(); }} />
      </label>
      <label>Trip
        <select aria-label="Trip" required value={tripId} disabled={pending || !lineId || trips.status !== "ready"} onChange={event => { setTrip(event.target.value); clear(); }}>
          <option value="">Choose a dated trip</option>
          {trips.data.map(trip => <option key={trip.id} value={trip.id}>
            {trip.departure_time} · {trip.direction} · {trip.id}
          </option>)}
        </select>
      </label>
      {lineId && <OptionsStatus options={trips} label="trips" />}
      <label>Ticket ID
        <input required autoComplete="off" value={ticket} disabled={pending} onChange={event => changeTicket(event.target.value)} placeholder="Ticket UUID" />
      </label>
      {ticket && !isTicketId(ticket.trim()) && <p role="alert">Enter a valid ticket UUID.</p>}
      {!camera && <button type="button" disabled={pending} onClick={() => setCamera(true)}>Scan QR</button>}
      {camera && <TicketScanner onRead={id => { changeTicket(id); setCamera(false); }} onClose={() => setCamera(false)} />}
      <button type="submit" className="btn" disabled={pending || !tripId || !isTicketId(ticket.trim())}>{pending ? "Validating…" : "Validate ticket"}</button>
    </form>
    {error && <p role="alert">{error.status === 404 ? "Ticket not found." : error.status === 422 ? "Trip not found. Select a dated trip." : error.status === 409 ? "Validation key conflict. Confirm again to start a new attempt." : "Could not confirm validation. Retry using Validate ticket."}</p>}
    {result && <section className="panel" aria-label="Validation result" role="status">
      <h3>{validationLabel(result)}</h3>
      <p>Ticket ID: {result.ticket_id}</p>
      <p>Trip: {result.trip_instance_id}</p>
      <p>Journeys left: {result.remaining_journeys ?? "Unlimited"}</p>
      {result.trip_full && <p>Trip is full.</p>}
    </section>}
    {result && <ConfirmedHistory key={result.id} tripId={result.trip_instance_id} onAccessError={onAccessError} />}
  </>;
}

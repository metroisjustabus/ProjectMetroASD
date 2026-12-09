import { useEffect, useRef, useState } from "react";
import { listValidations } from "../../api/ticketing.js";
import { formatLisbon } from "../../format.js";
import StaffOccupancy from "./StaffOccupancy.jsx";

export function ValidationList({ records, emptyMessage }) {
  if (!records.length) return <p role="status">{emptyMessage}</p>;

  return (
    <ul className="cards inspection-results">
      {records.map((record) => (
        <li className="card" key={record.id}>
          <strong>{record.status}</strong>
          <dl>
            <dt>Ticket ID</dt><dd>{record.ticket_id}</dd>
            <dt>Trip instance ID</dt><dd>{record.trip_instance_id}</dd>
            <dt>Validation time</dt>
            <dd><time dateTime={record.validation_timestamp}>{formatLisbon(record.validation_timestamp)}</time></dd>
            {record.stop_id != null && <><dt>Stop ID</dt><dd>{record.stop_id}</dd></>}
            {record.remaining_journeys !== undefined && (
              <><dt>Journeys left</dt><dd>{record.remaining_journeys ?? "Unlimited"}</dd></>
            )}
          </dl>
        </li>
      ))}
    </ul>
  );
}

export default function StaffInspection({ onAccessError }) {
  const [filter, setFilter] = useState("ticket_id");
  const [identifier, setIdentifier] = useState("");
  const [result, setResult] = useState(null);
  const [selectedTrip, setSelectedTrip] = useState("");
  const request = useRef(null);
  const byTrip = filter === "trip_instance_id";
  const id = identifier.trim();

  useEffect(() => () => request.current?.abort(), []);

  function clearResult() {
    request.current?.abort();
    request.current = null;
    setResult(null);
    setSelectedTrip("");
  }

  async function search(event) {
    event.preventDefault();
    if (!id) return;
    if (byTrip) setSelectedTrip(id);

    request.current?.abort();
    const controller = new AbortController();
    request.current = controller;
    setResult({ status: "loading" });

    try {
      const records = await listValidations(filter, id, { signal: controller.signal });
      // S18-05: ignore a response once the filter changes or a newer search takes over.
      if (controller.signal.aborted) return;
      if (!Array.isArray(records)) throw new Error("Invalid validation history");
      setResult({ status: "ready", records });
    } catch (error) {
      if (!controller.signal.aborted && !onAccessError(error)) {
        setResult({ status: "error" });
      }
    }
  }

  return (
    <>
      <h2>Staff inspection</h2>
      <form className="inspection-form" onSubmit={search}>
        <label>
          Search by
          <select value={filter} onChange={(event) => {
            clearResult();
            setFilter(event.target.value);
            setIdentifier("");
          }}>
            <option value="ticket_id">Ticket</option>
            <option value="trip_instance_id">Trip</option>
          </select>
        </label>
        <label>
          {byTrip ? "Trip instance ID" : "Ticket ID"}
          <input required value={identifier} onChange={(event) => {
            clearResult();
            setIdentifier(event.target.value);
          }} />
        </label>
        <button className="inspection-search" type="submit" disabled={!id}>Search</button>
        <button type="button" onClick={() => {
          clearResult();
          setIdentifier("");
        }}>Clear</button>
      </form>
      {!byTrip && result?.status === "ready" && result.records.length > 0 && (
        <div className="inspection-form">
          <label>
            Trip for occupancy
            <select value={selectedTrip} onChange={(event) => setSelectedTrip(event.target.value)}>
              <option value="">Select a dated trip</option>
              {Array.from(new Set(result.records.map((record) => record.trip_instance_id)), (trip) => (
                <option key={trip} value={trip}>{trip}</option>
              ))}
            </select>
          </label>
        </div>
      )}
      {selectedTrip && <StaffOccupancy key={selectedTrip} tripId={selectedTrip} />}
      {result?.status === "loading" && <p role="status">Loading validation history…</p>}
      {result?.status === "error" && <p role="alert">Could not load validation history. Select Search to try again.</p>}
      {result?.status === "ready" && (
        <>
          {byTrip && (
            <section aria-labelledby="accepted-validations-heading">
              <h3 id="accepted-validations-heading">Accepted validations for this trip</h3>
              <ValidationList
                records={result.records.filter((record) => record.status === "ACCEPTED" && record.trip_instance_id === id)}
                emptyMessage="No accepted validations for this trip."
              />
            </section>
          )}
          <section aria-labelledby="validation-history-heading">
            <h3 id="validation-history-heading">Validation history</h3>
            <ValidationList records={result.records} emptyMessage="No validation history found." />
          </section>
        </>
      )}
    </>
  );
}

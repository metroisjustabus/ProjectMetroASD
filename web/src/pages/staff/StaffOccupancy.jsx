import { useEffect, useState } from "react";
import { readTripOccupancy } from "../../api/ticketing.js";
import { formatLisbonDateTime } from "../../utils/time.js";

const REFRESH_MS = 5000;

export default function StaffOccupancy({ tripId }) {
  const [result, setResult] = useState({ reading: null, failed: false });
  const [retry, setRetry] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    let pending = false;

    async function refresh() {
      if (pending) return;
      pending = true;
      try {
        const reading = await readTripOccupancy(tripId, { signal: controller.signal });
        if (controller.signal.aborted) return;
        if (
          !reading ||
          reading.trip_instance_id !== tripId ||
          !Number.isInteger(reading.current_occupancy) ||
          !Number.isInteger(reading.max_capacity) ||
          !Number.isInteger(reading.remaining) ||
          (reading.updated_at !== null && !Number.isFinite(Date.parse(reading.updated_at)))
        ) {
          throw new Error("Invalid occupancy response");
        }
        setResult({ reading, failed: false });
      } catch {
        if (!controller.signal.aborted) {
          setResult((previous) => ({ ...previous, failed: true }));
        }
      } finally {
        pending = false;
      }
    }

    // S18-04/05: poll only while this trip is selected and ignore late responses after cleanup.
    refresh();
    const timer = setInterval(refresh, REFRESH_MS);
    return () => {
      clearInterval(timer);
      controller.abort();
    };
  }, [tripId, retry]);

  const { reading, failed } = result;
  const observed = reading?.updated_at != null;

  return (
    <section className="panel" aria-labelledby="staff-occupancy-heading">
      <h3 id="staff-occupancy-heading">Trip occupancy</h3>
      <p>Trip instance ID <strong>{tripId}</strong></p>
      {failed && (
        <>
          <p role="alert">
            Could not refresh occupancy.{observed && " Showing the last available observation."}
          </p>
          <button type="button" onClick={() => setRetry((attempt) => attempt + 1)}>Retry occupancy</button>
        </>
      )}
      {!reading && !failed && <p role="status">Loading occupancy…</p>}
      {reading && !observed && !failed && <p role="status">No occupancy data yet</p>}
      {observed && (
        <>
          <p><strong>{reading.current_occupancy} / {reading.max_capacity} passengers</strong></p>
          <dl>
            <dt>Remaining places</dt><dd>{reading.remaining}</dd>
            <dt>Last observation</dt>
            <dd><time dateTime={reading.updated_at}>{formatLisbonDateTime(reading.updated_at)}</time></dd>
          </dl>
          <p className="muted">Estimate based on accepted validations and manual adjustments.</p>
        </>
      )}
    </section>
  );
}

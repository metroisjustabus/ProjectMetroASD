import Select from "./Select.jsx";

const DIRECTION = { OUTBOUND: "Outbound", INBOUND: "Inbound" };
const STATUS = { NORMAL: "On time", DELAYED: "Delayed", CANCELLED: "Cancelled", DIVERTED: "Diverted" };

// SV-02 / FR13: a staff member chooses the actual trip instance, not just its time.
// Keep duplicate departures identifiable while avoiding UUIDs in every option.
export default function TripPicker({ id, value, trips, onChange, disabled }) {
  const rows = trips.map(trip => ({
    ...trip,
    time: trip.departure_time.slice(0, 5),
    directionLabel: DIRECTION[trip.direction] ?? trip.direction,
    statusLabel: STATUS[trip.status] ?? trip.status,
  })).sort((a, b) => a.time.localeCompare(b.time) || a.directionLabel.localeCompare(b.directionLabel) || a.id.localeCompare(b.id));
  const options = rows.map(trip => {
    const duplicates = rows.filter(other => other.time === trip.time && other.direction === trip.direction);
    const shortId = trip.id.slice(0, 8);
    const uniquePrefix = !duplicates.some(other => other.id !== trip.id && other.id.startsWith(shortId));
    const reference = duplicates.length > 1 ? (uniquePrefix ? shortId : trip.id) : "";
    return {
      value: trip.id,
      label: `${trip.time} · ${trip.directionLabel}`,
      render: <span className="trip-choice"><strong className="num">{trip.time}</strong><span>{trip.directionLabel}</span></span>,
      note: [trip.statusLabel, reference].filter(Boolean).join(" · "),
      searchText: `${trip.id} ${trip.time.replace(":", "")} ${trip.statusLabel ?? ""}`,
    };
  });
  const selected = rows.find(trip => trip.id === value);
  return (
    <div className="staff-trip-picker">
      <Select id={id} label="Trip" value={value} options={options}
        placeholder="Choose a dated trip" searchLabel="Filter by time, direction or ID"
        disabled={disabled || !options.length} onChange={onChange} />
      {selected && (
        <details className="trip-reference">
          <summary>Trip reference · {selected.id.slice(0, 8)}</summary>
          <code>{selected.id}</code>
        </details>
      )}
    </div>
  );
}

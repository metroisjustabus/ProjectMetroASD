// Spec 026 (PK-04): choose a line first, then one of its stops (route order). Inactive lines
// (is_active = false, today L4) are listed but cannot be chosen: "Under construction". The value is
// still the stop id, so the trip search does not change. A failure to load says so and retries (NFR1).
import { useState } from "react";
import { lineTitle } from "../../lines.js";
import LineSymbol from "../LineSymbol.jsx";
import Select from "./Select.jsx";

export default function StopPicker({ id, label, network, value, otherStopId, onChange }) {
  const lineOfValue = network.status === "ready" && value
    ? network.lines.find((line) => network.stopsByLine.get(line.id)?.some((stop) => stop.id === value))?.id ?? ""
    : "";
  const [chosenLine, setChosenLine] = useState("");
  const lineId = chosenLine || lineOfValue;

  if (network.status === "loading") return <p className="pk-status" role="status">{label}: loading lines…</p>;
  if (network.status === "failed") {
    return (
      <div className="pk-status" role="alert">
        <p>{label}: could not load the lines.</p>
        <button type="button" className="btn o" onClick={network.retry}>Try again</button>
      </div>
    );
  }

  const lineOptions = network.lines.map((line) => ({
    value: line.id,
    label: `${line.code} ${lineTitle(line)}`,
    render: <span className="pk-line"><LineSymbol code={line.code} small /> {lineTitle(line)}</span>,
    disabled: !line.is_active,
    note: line.is_active ? undefined : "Under construction",
  }));
  const stops = network.stopsByLine.get(lineId) ?? [];
  const stopOptions = stops.map((stop) => ({
    value: stop.id,
    label: stop.name,
    disabled: stop.id === otherStopId,
    note: stop.id === otherStopId ? "Already chosen" : undefined,
  }));

  return (
    <div className="pk-stop" role="group" aria-labelledby={`${id}-group`}>
      <span id={`${id}-group`} className="pk-label">{label}</span>
      <div className="pk-stop-fields">
        <Select id={`${id}-line`} label={`${label} line`} className="pk-hide-label" value={lineId} options={lineOptions}
          placeholder="Choose a line" onChange={(next) => {
            setChosenLine(next);
            if (!network.stopsByLine.get(next)?.some((stop) => stop.id === value)) onChange("");
          }} />
        <Select id={id} label={`${label} stop`} className="pk-hide-label" value={stops.some((s) => s.id === value) ? value : ""}
          options={stopOptions} disabled={!lineId} placeholder={lineId ? "Choose a stop" : "Choose a line first"}
          onChange={onChange} />
      </div>
    </div>
  );
}

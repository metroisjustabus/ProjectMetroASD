import { linesByStop, useLineNetwork } from "../../hooks/useLineNetwork.js";
import { lineColour, lineTitle } from "../../lines.js";
import LineSymbol from "../../components/LineSymbol.jsx";
import { H, lineRuns, schematicPositions, W } from "../../networkMapLayout.js";
import "./LinesPage.css";

// Spec 017 (SH-11): "Network map" from design/index.html (FR2, IN-02).
// Lines, their stop order and stop names come from the Core. Only the drawing positions are a
// fixed schematic layout (like a printed map); a stop without a position is listed but not drawn.

function StopLabel({ p, emphasis }) {
  const name = p.stop.name;
  const weight = emphasis ? "map-label map-label--key" : "map-label";
  switch (p.label) {
    case "above":
      return <text x={p.x} y={p.y - (p.axis === "h" && p.y > 400 ? 18 : 30)} textAnchor="middle" className={weight}>{name}</text>;
    case "below":
      return <text x={p.x} y={p.y + (emphasis ? 42 : p.y > 400 ? 28 : 34)} textAnchor="middle" className={weight}>{name}</text>;
    case "hub":
      return <text x={p.x + 26} y={p.y + 42} className={weight}>{name}</text>;
    case "left":
      return <text x={p.x - 24} y={p.y + 6} textAnchor="end" className={weight}>{name}</text>;
    case "slanted":
      return <text transform={`translate(${p.x + 4} ${p.y - 24}) rotate(-40)`} className={weight}>{name}</text>;
    default:
      return <text x={p.x + (p.axis === "h" ? 16 : 26)} y={p.y + 5} className={weight}>{name}</text>;
  }
}

function StopMark({ p, served, colour }) {
  if (served >= 3) {
    const r = p.label === "hub" ? 20 : 17;
    return <circle cx={p.x} cy={p.y} r={r} fill="#FFFFFF" stroke="var(--k)" strokeWidth="4" />;
  }
  if (served === 2) {
    const [w, h] = p.axis === "v" ? [34, 22] : [22, 34];
    return <rect x={p.x - w / 2} y={p.y - h / 2} width={w} height={h} rx={Math.min(w, h) / 2}
      fill="#FFFFFF" stroke="var(--k)" strokeWidth="4" />;
  }
  return <circle cx={p.x} cy={p.y} r="7" fill="#FFFFFF" stroke={colour} strokeWidth="4" />;
}

function NetworkMap({ lines }) {
  const positions = schematicPositions(lines);
  const served = linesByStop(lines);
  const terminals = new Set(lines.flatMap((l) => (l.stops.length ? [l.stops[0].id, l.stops[l.stops.length - 1].id] : [])));
  const runs = lineRuns(lines, positions);

  return (
    <svg viewBox={`0 0 ${W} ${H}`} aria-hidden="true">
      <path d="M60 330 C200 300 260 260 300 240 S360 160 380 120" fill="none" stroke="#9CC9E8"
        strokeWidth="26" opacity=".35" strokeLinecap="round" />
      <text x="200" y="300" className="map-river" transform="rotate(-24 200 300)">Mondego river</text>
      {runs.map((run, i) => (
        <polyline key={i} points={run.points.map((p) => `${p.x},${p.y}`).join(" ")} fill="none"
          stroke={lineColour(run.line.code, run.line.color)} strokeWidth={run.line.is_active ? 10 : 9}
          strokeLinejoin="round" strokeLinecap="round"
          strokeDasharray={run.line.is_active ? undefined : "3 16"} />
      ))}
      {[...positions.values()].map((p) => {
        const codes = served.get(p.stop.id) ?? [];
        const emphasis = terminals.has(p.stop.id) || codes.length >= 3;
        return (
          <g key={p.stop.id} data-stop={p.stop.code}>
            <StopMark p={p} served={codes.length} colour={lineColour(codes[0])} />
            <StopLabel p={p} emphasis={emphasis} />
          </g>
        );
      })}
      <g transform="translate(560 330)">
        <text className="map-legend-title">Key</text>
        {lines.map((line, i) => (
          <g key={line.id} transform={`translate(0 ${26 + i * 26})`}>
            <line x1="0" y1="0" x2="40" y2="0" stroke={lineColour(line.code, line.color)} strokeWidth="9" strokeLinecap="round"
              strokeDasharray={line.is_active ? undefined : "3 12"} />
            <text x="54" y="5" className="map-legend">
              {line.code} {lineTitle(line)}{line.is_active ? "" : " (future)"}
            </text>
          </g>
        ))}
      </g>
    </svg>
  );
}

export default function NetworkMapPage() {
  const network = useLineNetwork();
  const active = network.lines.filter((l) => l.is_active);
  const positions = schematicPositions(network.lines);
  const unmapped = network.lines.map(line => ({ ...line, stops: line.stops.filter(stop => !positions.has(stop.id)) }))
    .filter(line => line.stops.length > 0);
  const description = active.length
    ? "Where every line runs and where they meet. Lines drawn side by side share the same busway."
    : "";

  return (
    <section className="band" aria-labelledby="map-title">
      <div className="sec-h">
        <h2 id="map-title">Network map</h2>
        {description && <p>{description}</p>}
      </div>
      {network.status === "loading" && <p role="status">Loading the map…</p>}
      {network.status === "error" && (
        <div role="alert" className="notice">
          <p>Could not load the network map.</p>
          <button type="button" className="btn o" onClick={network.retry}>Try again</button>
        </div>
      )}
      {network.status === "ready" && (
        <>
          <div className="mapbox" role="img" aria-label={`Schematic map of lines ${network.lines.map((l) => l.code).join(", ")}`}>
            <NetworkMap lines={network.lines} />
          </div>
          <div className="map-lines visually-hidden">
            {network.lines.map((line) => (
              <section key={line.id} aria-label={lineTitle(line)}>
                <LineSymbol code={line.code} color={line.color} small />
                <ol>
                  {line.stops.map((stop, i) => <li key={stop.id + ":" + i}>{stop.name}</li>)}
                </ol>
              </section>
            ))}
          </div>
          {unmapped.length > 0 && <section aria-label="Stops not shown on the schematic">
            <h3>Other stops</h3>
            <p>These stops are listed in the official network but have no established schematic position.</p>
            {unmapped.map(line => <div key={line.id}>
              <strong>{line.code} · {lineTitle(line)}</strong>
              <ul>{line.stops.map((stop,i) => <li key={stop.id+":"+i}>{stop.name}</li>)}</ul>
            </div>)}
          </section>}
        </>
      )}
    </section>
  );
}

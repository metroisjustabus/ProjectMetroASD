import { useEffect, useState } from "react";
import { listLineTrips } from "../../api/network.js";
import { formatServiceDay, lisbonServiceDate } from "../../format.js";
import { linesByStop, useLineNetwork } from "../../hooks/useLineNetwork.js";
import { lineColour, lineTitle, zoneLabel } from "../../lines.js";
import LineSymbol from "../../components/LineSymbol.jsx";
import FollowButton from "../../components/FollowButton.jsx";
import { departureSummary } from "../../lineSchedule.js";
import "./LinesPage.css";

// Spec 017 (SH-10): "The lines, stop by stop" from design/index.html (FR2, FR3, IN-02).
// Stops, zones and interchanges come from the Core; departures from GET /api/trips.

function useDepartures(line, date) {
  const [state, setState] = useState({ key: "", summary: null, failed: false });
  const key = line && line.is_active ? `${line.id}|${date}` : "";
  useEffect(() => {
    if (!key) return undefined;
    const controller = new AbortController();
    listLineTrips(line.id, date, controller.signal).then(
      (trips) => !controller.signal.aborted && setState({ key, summary: departureSummary(trips), failed: false }),
      () => !controller.signal.aborted && setState({ key, summary: null, failed: true }),
    );
    return () => controller.abort();
  }, [key, line, date]);
  return state.key === key ? state : { key, summary: undefined, failed: false };
}

function LineMeta({ line, date }) {
  const { summary, failed } = useDepartures(line, date);
  if (!line.is_active) {
    return (
      <div className="meta">
        <span><b>Under construction</b>not in service yet</span>
      </div>
    );
  }
  return (
    <div className="meta">
      <span><b className="num">{line.stops.length}</b>stops</span>
      {summary === undefined && <span role="status">Loading departures…</span>}
      {failed && <span role="alert">Departures unavailable</span>}
      {summary === null && !failed && <span><b>No departures</b>{formatServiceDay(date)}</span>}
      {summary && (
        <>
          {summary.interval && <span><b className="num">{summary.interval} min</b>between buses</span>}
          <span><b className="num">{summary.first}–{summary.last}</b>{formatServiceDay(date)}</span>
        </>
      )}
    </div>
  );
}

function zoneBands(stops, x) {
  const bands = [];
  stops.forEach((stop, i) => {
    const last = bands[bands.length - 1];
    if (last && last.zone === stop.zone) last.to = i;
    else bands.push({ zone: stop.zone, from: i, to: i });
  });
  return bands.map((band) => ({ ...band, x1: x(band.from) - 22, x2: x(band.to) + 22 }));
}

function LineDiagram({ line, interchanges }) {
  const n = line.stops.length;
  const gap = n > 20 ? 46 : 82;
  const pad = 60;
  const y = 200;
  const x = (i) => pad + i * gap;
  const width = pad * 2 + gap * (n - 1);
  const others = line.stops.map((s) => (interchanges.get(s.id) ?? []).filter((c) => c !== line.code));
  const height = y + 76 + Math.max(0, ...others.map((o) => o.length)) * 24;
  const colour = lineColour(line.code, line.color);

  return (
    <svg width={width} height={height} viewBox={`0 0 ${width} ${height}`} aria-hidden="true">
      {zoneBands(line.stops, x).map((band, i) => (
        <g key={`${band.zone}-${band.from}`}>
          <rect x={band.x1} y={y + 26} width={band.x2 - band.x1} height="26" rx="6"
            fill={i % 2 ? "var(--bg)" : "transparent"} stroke="var(--rule)" />
          <text x={band.x1 + 10} y={y + 44} className="diag-zone">{zoneLabel(band.zone)}</text>
        </g>
      ))}
      <line data-line={line.code} x1={x(0)} y1={y} x2={x(n - 1)} y2={y} stroke={colour} strokeLinecap="round"
        strokeWidth={line.is_active ? 14 : 10} strokeDasharray={line.is_active ? undefined : "2 22"} />
      {line.stops.map((stop, i) => {
        const terminal = i === 0 || i === n - 1;
        const interchange = others[i].length > 0;
        const cx = x(i);
        return (
          <g key={stop.id + ":" + i} data-stop={stop.code}>
            {interchange ? (
              <rect x={cx - 14} y={y - 14} width="28" height="28" rx="14" fill="#FFFFFF" stroke="var(--k)" strokeWidth="4" />
            ) : (
              <circle cx={cx} cy={y} r={terminal ? 11 : 7} fill="#FFFFFF"
                stroke={terminal ? "var(--k)" : colour} strokeWidth={terminal ? 5 : 4} />
            )}
            <text transform={`translate(${cx + 4} ${y - 24}) rotate(-50)`}
              className={terminal || interchange ? "diag-stop diag-stop--key" : "diag-stop"}
              fontSize={terminal ? 16 : 14}>
              {stop.name}
            </text>
            {others[i].map((code, j) => (
              <g key={code}>
                <circle cx={cx} cy={y + 72 + j * 24} r="10" fill={lineColour(code)} />
                <text x={cx} y={y + 76 + j * 24} textAnchor="middle" className="diag-line-code">{code}</text>
              </g>
            ))}
          </g>
        );
      })}
    </svg>
  );
}

// Screen-reader version of the diagram: the same stops, zones and interchanges as text.
function StopList({ line, interchanges }) {
  return (
    <ol className="visually-hidden" aria-label={`Stops of the ${lineTitle(line)}`}>
      {line.stops.map((stop, i) => {
        const others = (interchanges.get(stop.id) ?? []).filter((c) => c !== line.code);
        return (
          <li key={stop.id + ":" + i}>
            {stop.name}, {zoneLabel(stop.zone)}
            {others.length > 0 && `, change to ${others.join(", ")}`}
          </li>
        );
      })}
    </ol>
  );
}

export default function LinesPage({ date = lisbonServiceDate(), initialLine = "" }) {
  const network = useLineNetwork();
  const [selected, setSelected] = useState(initialLine);

  const lines = network.lines;
  const line = lines.find((l) => l.code === selected) ?? lines[0];
  const interchanges = linesByStop(lines);

  return (
    <section className="band" aria-labelledby="lines-title">
      <div className="sec-h">
        <h2 id="lines-title">The lines, stop by stop</h2>
        <p>The diagram above the bus doors, with every stop, interchange and fare zone.</p>
      </div>
      {network.status === "loading" && <p role="status">Loading lines…</p>}
      {network.status === "error" && (
        <div role="alert" className="notice">
          <p>Could not load the lines.</p>
          <button type="button" className="btn o" onClick={network.retry}>Try again</button>
        </div>
      )}
      {network.status === "ready" && !line && <p role="status">No lines available.</p>}
      {line && (
        <>
          <div className="tabs" role="tablist" aria-label="Lines">
            {lines.map((l) => (
              <button key={l.id} type="button" role="tab" className="tab" aria-selected={l.id === line.id}
                aria-controls="line-panel" onClick={() => setSelected(l.code)}>
                <LineSymbol code={l.code} color={l.color} small />
                {lineTitle(l)}
              </button>
            ))}
          </div>
          <div className="diag" id="line-panel" role="tabpanel" aria-label={lineTitle(line)}>
            <div className="dh">
              <LineSymbol code={line.code} color={line.color} />
              <div>
                <h3>{lineTitle(line)}</h3>
                {line.stops.length > 0 && (
                  <div className="dh-ends">{line.stops[0].name} ⟷ {line.stops[line.stops.length - 1].name}</div>
                )}
              </div>
              <LineMeta line={line} date={date} />
              {line.is_active && <FollowButton targetType="LINE" targetId={line.id} label="line" />}
            </div>
            <div className="strip" tabIndex={0} aria-label="Diagram, scrolls horizontally">
              <LineDiagram line={line} interchanges={interchanges} />
            </div>
            <StopList line={line} interchanges={interchanges} />
            <div className="dfoot">
              <span className="key">
                <svg width="22" height="22" aria-hidden="true">
                  <circle cx="11" cy="11" r="7" fill="#FFFFFF" stroke={lineColour(line.code, line.color)} strokeWidth="4" />
                </svg>
                Stop
              </span>
              <span className="key">
                <svg width="30" height="22" aria-hidden="true">
                  <rect x="3" y="3" width="24" height="16" rx="8" fill="#FFFFFF" stroke="var(--k)" strokeWidth="3" />
                </svg>
                Interchange
              </span>
              <span className="key">Symbols below a stop show the other lines that serve it.</span>
            </div>
          </div>
        </>
      )}
    </section>
  );
}

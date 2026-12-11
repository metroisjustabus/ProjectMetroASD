import { lineTitle } from "../../lines.js";
import { useCallback, useEffect, useRef, useState } from "react";
import { ServiceUnavailableError } from "../../api/core.js";
import { getStop, getStopTimetable, listLines, listLineStops, listStops } from "../../api/network.js";
import { formatPassageTime, formatServiceDay, lisbonServiceDate } from "../../format.js";
import "./NetworkPage.css";
import Select from "../../components/pickers/Select.jsx";

function useNetworkRequest(load) {
  const [attempt, setAttempt] = useState(0);
  const [result, setResult] = useState(null);
  useEffect(() => {
    const controller = new AbortController();
    let retryTimer;

    async function request(canRetry) {
      try {
        const data = await load(controller.signal);
        if (!controller.signal.aborted) {
          setResult({ load, attempt, data });
        }
      } catch (error) {
        if (controller.signal.aborted) return;
        if (canRetry && error instanceof ServiceUnavailableError) {
          retryTimer = setTimeout(() => request(false), 250);
          return;
        }
        setResult((previous) => ({ load, attempt, error, previousData: previous?.data ?? previous?.previousData }));
      }
    }

    request(true);
    return () => {
      controller.abort();
      clearTimeout(retryTimer);
    };
  }, [load, attempt]);

  const current = result?.load === load && result.attempt === attempt ? result : null;
  return { current, previous: result?.data ?? result?.previousData, retry: () => setAttempt((value) => value + 1) };
}

function RequestContent({ request, loading, failure, missing, children }) {
  const { current, retry } = request;
  if (!current) return <p role="status">{loading}</p>;
  if (missing && current.error?.status === 404) return <p role="status">{missing}</p>;
  if (current.error) {
    return (
      <div role="alert">
        <p>{failure}</p>
        <button type="button" onClick={retry}>Try again</button>
      </div>
    );
  }
  return children(current.data);
}

function LineBadge({ code, color, label }) {
  return (
    <span className="network-line-badge" data-line={code} style={/^#[0-9a-f]{6}$/i.test(color ?? "") ? { backgroundColor: color } : undefined} role={label ? "img" : undefined} aria-label={label} title={label}>
      {code}
    </span>
  );
}

function searchKey(value) {
  return value.normalize("NFD").replace(/[^\p{L}\p{N}]/gu, "").toLocaleLowerCase("pt-PT");
}

function StopSearch({ selectedID, onSelect, request }) {
  const [query, setQuery] = useState("");
  const [showResults, setShowResults] = useState(false);
  const needle = searchKey(query);
  const expanded = showResults || !selectedID;

  function chooseStop(stop) {
    setQuery("");
    setShowResults(false);
    onSelect(stop);
  }

  return (
    <div className="network-search network-card">
      <div className="network-search-field">
        <label htmlFor="network-stop-search">Find a stop</label>
        <input id="network-stop-search" type="search" value={query} placeholder="Name or stop code"
          onChange={(event) => { setQuery(event.target.value); setShowResults(true); }} />
        {selectedID && (
          <button type="button" className="network-browse-stops" aria-controls="network-stop-results"
            aria-expanded={expanded} onClick={() => setShowResults(!showResults)}>
            {expanded ? "Hide stop list" : "Browse stops"}
          </button>
        )}
      </div>
      <div id="network-stop-results" className="network-stop-results" data-expanded={expanded}>
        <RequestContent request={request} loading="Loading stops…" failure="Could not load the stops.">
          {(stops) => {
            const matches = stops.filter((stop) => searchKey(stop.name).includes(needle) || searchKey(stop.code ?? "").includes(needle));
            if (needle) matches.sort((a, b) => a.name.localeCompare(b.name, "pt-PT"));
            return matches.length ? (
              <ul className="network-results" aria-label={needle ? "Matching stops" : "All stops"}>
                {matches.map((stop) => (
                  <li key={stop.id}>
                    <button type="button" aria-current={selectedID === stop.id ? "true" : undefined} onClick={() => chooseStop(stop)}>
                      {stop.name}<span aria-hidden="true">›</span>
                    </button>
                  </li>
                ))}
              </ul>
            ) : <p role="status">{stops.length ? "No matching stops." : "No stops available."}</p>;
          }}
        </RequestContent>
      </div>
    </div>
  );
}

async function loadRoutes(stop, signal) {
  return Promise.all(stop.lines.map(async (line) => {
    const stops = await listLineStops(line.id, signal);
    // FR2/FR3: the Core lists the outbound route in sequence order. Return follows the reverse order.
    const stopIDs = stops.map(({ id }) => id);
    const first = stopIDs.indexOf(stop.id);
    const last = stopIDs.lastIndexOf(stop.id);
    const directions = first === -1 ? [] : [
      { code: "OUTBOUND", terminal: stops[stops.length - 1].name, stops: stops.slice(first + 1) },
      { code: "INBOUND", terminal: stops[0].name, stops: stops.slice(0, last).reverse() },
    ];
    return { line, directions };
  }));
}

function StopRoutes({ request, stopName }) {
  return (
    <section className="network-routes network-card" aria-labelledby="network-routes-title">
      <h3 id="network-routes-title">Where can I go?</h3>
      <RequestContent request={request} loading="Loading routes…" failure="Could not load the routes.">
        {(routes) => routes.length ? (
          <ul className="network-route-list">
            {routes.map(({ line, directions }) => {
              const onwardDirections = directions.filter(({ stops }) => stops.length > 0);
              return (
                <li key={line.id}>
                  <p className="network-line-name"><LineBadge code={line.code} color={line.color} /> {lineTitle(line)}</p>
                  {onwardDirections.length ? onwardDirections.map((direction) => (
                    <details key={direction.code}>
                      <summary><span>Towards <strong>{direction.terminal}</strong></span></summary>
                      <p className="network-route-origin">Starting stop <strong>{stopName}</strong></p>
                      <ol className="network-route-stops" aria-label="Next stops">
                        {direction.stops.map((stop) => <li key={stop.sequence_order}>{stop.name}</li>)}
                      </ol>
                    </details>
                  )) : <p className="network-caption">No onward stops on this line.</p>}
                </li>
              );
            })}
          </ul>
        ) : <p>No lines serve this stop.</p>}
      </RequestContent>
    </section>
  );
}

const timetablePreviewRows = 5;

function TimetableBoard({ timetable, routes }) {
  const [expanded, setExpanded] = useState(false);
  const { schedules } = timetable;
  const visibleSchedules = expanded ? schedules : schedules.slice(0, timetablePreviewRows);

  if (!schedules.length) {
    return <p>{timetable.is_demo ? "No demo services at this stop on the selected day." : "No scheduled times available for this day."}</p>;
  }

  return (
    <>
      <table id="network-scheduled-services" className="network-passages" aria-label="Scheduled services">
        <thead><tr><th scope="col">Line and direction</th><th scope="col">Arrival</th><th scope="col">Departure</th></tr></thead>
        <tbody>
          {visibleSchedules.map((passage) => {
            const route = routes?.find(({ line }) => line.id === passage.line_id);
            const direction = route?.directions.find(({ code }) => code === passage.direction);
            return (
              <tr key={passage.id}>
                <th scope="row">
                  <span className="network-passage-line">
                    <LineBadge code={passage.line_code} color={passage.line_color} />
                    <span>{direction ? `Towards ${direction.terminal}` : "Direction unavailable"}</span>
                  </span>
                </th>
                <td><time dateTime={passage.scheduled_arrival}>{formatPassageTime(passage.scheduled_arrival, timetable.service_date)}</time></td>
                <td><time dateTime={passage.scheduled_departure}>{formatPassageTime(passage.scheduled_departure, timetable.service_date)}</time></td>
              </tr>
            );
          })}
        </tbody>
      </table>
      {schedules.length > timetablePreviewRows && (
        <button type="button" className="network-full-timetable" aria-expanded={expanded}
          aria-controls="network-scheduled-services" onClick={() => setExpanded(!expanded)}>
          {expanded ? "Show fewer services" : `Show all ${schedules.length} services`}
        </button>
      )}
    </>
  );
}

function Timetable({ request, routes }) {
  return (
    <section className="network-timetable" aria-labelledby="timetable-title">
      <div className="network-timetable-heading">
        <h3 id="timetable-title">Scheduled times</h3>
        {request.current?.data?.is_demo && <span className="network-demo">Demo timetable</span>}
      </div>
      <RequestContent
        request={request}
        loading="Loading the timetable…"
        failure="Could not load the timetable."
        missing="Stop not found."
      >
        {(timetable) => <TimetableBoard key={timetable.service_date} timetable={timetable} routes={routes} />}
      </RequestContent>
    </section>
  );
}

function StopOverview({ stop, date, setDate, selection }) {
  const title = useRef(null);
  const loadStopRoutes = useCallback((signal) => loadRoutes(stop, signal), [stop]);
  const loadTimetable = useCallback((signal) => getStopTimetable(stop.id, date, signal), [stop.id, date]);
  const routes = useNetworkRequest(loadStopRoutes);
  const timetable = useNetworkRequest(loadTimetable);
  const availableDates = timetable.previous?.available_dates ?? [];
  const selectedDate = availableDates.includes(date) ? date : availableDates[0];
  useEffect(() => {
    if (selection) title.current.focus();
  }, [selection]);

  return (
    <section className="network-stop" aria-labelledby="network-stop-title">
      <div className="network-stop-heading network-card">
        <div>
          <h2 id="network-stop-title" ref={title} tabIndex={-1}>{stop.name}</h2>
          <ul className="network-lines-at-stop" aria-label="Lines serving this stop">
            {stop.lines.map((line) => <li key={line.id}><LineBadge code={line.code} color={line.color} /> {lineTitle(line)}</li>)}
          </ul>
        </div>
        {selectedDate && (
          <div className="network-date-label">
            <Select id="network-service-date" label="Service date" value={selectedDate} onChange={setDate}
              options={availableDates.map((day) => ({ value: day, label: formatServiceDay(day) }))} />
          </div>
        )}
      </div>
      <div className="network-details">
        <Timetable request={timetable} routes={routes.current?.data} />
        <StopRoutes request={routes} stopName={stop.name} />
      </div>
    </section>
  );
}

function StopDetails({ stopID, date, setDate, selection }) {
  const load = useCallback((signal) => getStop(stopID, signal), [stopID]);
  const request = useNetworkRequest(load);
  return (
    <RequestContent
      request={request}
      loading="Loading stop…"
      failure="Could not load the stop."
      missing="Stop not found."
    >
      {(stop) => <StopOverview key={stop.id} stop={stop} date={date} setDate={setDate} selection={selection} />}
    </RequestContent>
  );
}

function StopBrowser({ selection, onStop, date, setDate }) {
  const stops = useNetworkRequest(listStops);
  const selectedID = selection?.id ?? stops.current?.data?.[0]?.id;

  return (
    <div className="network-browser">
      <StopSearch selectedID={selectedID} onSelect={onStop} request={stops} />
      {selectedID && <StopDetails key={selectedID} stopID={selectedID} date={date} setDate={setDate} selection={selection} />}
    </div>
  );
}

function LineStops({ line, lines, onStop }) {
  const load = useCallback((signal) => listLineStops(line.id, signal), [line.id]);
  const request = useNetworkRequest(load);
  const loadConnections = useCallback((signal) => Promise.all(
    lines.filter(({ id, is_active }) => id !== line.id && is_active).map(async (otherLine) => {
      const stops = await listLineStops(otherLine.id, signal);
      return { line: otherLine, stopIDs: new Set(stops.map(({ id }) => id)) };
    })
  ), [line.id, lines]);
  const connections = useNetworkRequest(loadConnections);
  const otherRoutes = connections.current?.data ?? [];
  const stops = request.current?.data ?? [];

  return (
    <section className="network-card network-line-detail" aria-labelledby="line-stops-title">
      <div className="network-line-heading">
        <LineBadge code={line.code} color={line.color} />
        <div>
          <h2 id="line-stops-title">{lineTitle(line)} stops</h2>
          {stops.length > 1 && <p className="network-caption">{stops[0].name} ↔ {stops[stops.length - 1].name}</p>}
        </div>
      </div>
      {connections.current?.error && (
        <RequestContent request={connections} failure="Could not load transfers." />
      )}
      <RequestContent request={request} loading="Loading stops…" failure="Could not load the stops.">
        {(stops) => stops.length ? (
          <ol className="network-stops" data-line={line.code}>
            {stops.map((stop) => {
              const transfers = otherRoutes.filter(({ stopIDs }) => stopIDs.has(stop.id));
              return (
                <li key={stop.sequence_order}>
                  <button type="button" onClick={() => onStop(stop)}>
                    <span>{stop.name}</span>
                    {transfers.length > 0 && (
                      <span className="network-transfer-badges">
                        {transfers.map(({ line: otherLine }) => (
                          <LineBadge key={otherLine.id} code={otherLine.code} color={otherLine.color} label={`Change to ${lineTitle(otherLine)} (${otherLine.code})`} />
                        ))}
                      </span>
                    )}
                  </button>
                </li>
              );
            })}
          </ol>
        ) : <p>No stops available.</p>}
      </RequestContent>
    </section>
  );
}

function LineBrowser({ lineID, onLine, onStop }) {
  const lines = useNetworkRequest(listLines);
  return (
    <RequestContent request={lines} loading="Loading lines…" failure="Could not load the lines.">
      {(items) => {
        if (!items.length) return <p>No lines available.</p>;
        const line = items.find(({ id }) => id === lineID) ?? items[0];
        return (
          <div className="network-browser">
            <ul className="network-choices network-card" aria-label="Network lines">
              {items.map((item) => (
                <li key={item.id}>
                  <button type="button" aria-pressed={line.id === item.id} onClick={() => onLine(item.id)}>
                    <LineBadge code={item.code} color={item.color} /> {lineTitle(item)}
                  </button>
                </li>
              ))}
            </ul>
            <LineStops line={line} lines={items} onStop={onStop} />
          </div>
        );
      }}
    </RequestContent>
  );
}

export default function NetworkPage() {
  const [view, setView] = useState("stops");
  const [lineID, setLineID] = useState(null);
  const [selection, setSelection] = useState(null);
  const [date, setDate] = useState(lisbonServiceDate);

  function openStop(selected) {
    setSelection({ id: selected.id });
    setView("stops");
  }

  return (
    <section className="network-page" aria-labelledby="network-title">
      <div className="network-heading">
        <h1 id="network-title">Network</h1>
        <div className="network-views" role="group" aria-label="Network view">
          <button type="button" aria-pressed={view === "stops"} onClick={() => setView("stops")}>Stops</button>
          <button type="button" aria-pressed={view === "lines"} onClick={() => setView("lines")}>Lines</button>
        </div>
      </div>
      {view === "stops" ? (
        <StopBrowser selection={selection} onStop={openStop} date={date} setDate={setDate} />
      ) : <LineBrowser lineID={lineID} onLine={setLineID} onStop={openStop} />}
    </section>
  );
}

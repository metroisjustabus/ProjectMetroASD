import { useEffect, useState } from "react";
import { listLineTrips } from "../api/network.js";
import { listTicketTypes } from "../api/ticketing.js";
import { formatEuros, formatJourneys, formatServiceDay, formatTicketName, formatValidity, lisbonServiceDate } from "../format.js";
import { useLineNetwork } from "../hooks/useLineNetwork.js";
import { departureSummary, lineStatus } from "../lineSchedule.js";
import { lineTitle } from "../lines.js";
import LineSymbol from "./LineSymbol.jsx";
import "./HomeSections.css";

// Spec 017 (SH-14): home sections from design/index.html, all fed by the public APIs.

// Today's trips of every active line: { status, byLine: Map(code -> trips | null on error) }.
function useTodayTrips(lines, date) {
  const key = `${date}|${lines.map((l) => l.id).join(",")}`;
  const [state, setState] = useState({ key: "", byLine: new Map() });

  useEffect(() => {
    const active = lines.filter((l) => l.is_active);
    if (!active.length) return undefined;
    const controller = new AbortController();
    Promise.all(active.map((line) =>
      listLineTrips(line.id, date, controller.signal).catch(() => null),
    )).then((results) => {
      if (!controller.signal.aborted) {
        setState({ key, byLine: new Map(active.map((line, i) => [line.code, results[i]])) });
      }
    });
    return () => controller.abort();
  }, [lines, date, key]);

  return state.key === key ? state.byLine : null;
}

function LineStatusRibbon({ lines, trips }) {
  return (
    <section className="ribbon" aria-label="Line status today">
      <div className="wrap">
        {lines.map((line) => {
          const status = lineStatus(line, trips ? trips.get(line.code) : undefined);
          return (
            <div className="rs" key={line.id}>
              <LineSymbol code={line.code} color={line.color} />
              <div>
                <b className={`rs-${status.tone}`}>{status.label}</b>
                <small>{lineTitle(line)}{status.detail && ` · ${status.detail}`}</small>
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
}

function LinesAtAGlance({ lines, trips, date, onOpenLine }) {
  return (
    <section className="band home-band" aria-labelledby="glance-title">
      <div className="wrap">
        <div className="sec-h">
          <h2 id="glance-title">Lines at a glance</h2>
          <p>Every line with its ends and today&apos;s first and last bus. Open one for the full diagram.</p>
        </div>
        <ul className="glance">
          {lines.map((line) => {
            const summary = trips?.get(line.code) ? departureSummary(trips.get(line.code)) : null;
            const ends = line.stops.length ? `${line.stops[0].name} ⟷ ${line.stops[line.stops.length - 1].name}` : "";
            return (
              <li key={line.id}>
                <button type="button" className="glance-card" onClick={() => onOpenLine(line.code)}>
                  <LineSymbol code={line.code} color={line.color} />
                  <span className="glance-name">{lineTitle(line)}</span>
                  <span className="glance-ends">{ends}</span>
                  <span className="glance-meta num">
                    {line.stops.length} stops
                    {line.is_active
                      ? summary ? ` · ${summary.first}–${summary.last} ${formatServiceDay(date)}` : ""
                      : " · under construction"}
                  </span>
                </button>
              </li>
            );
          })}
        </ul>
      </div>
    </section>
  );
}

const STEPS = [
  ["Buy on your phone", "Pick a single ticket or a pass. If the connection drops mid-purchase, just try again: you will not pay twice."],
  ["Validate when you board", "Show your ticket at the validator. Each journey is counted once, even if you tap twice."],
  ["Follow your bus", "Search your trip and see delays, cancellations and how full the bus is, without reloading."],
];

function HowItWorks() {
  return (
    <section className="band home-band how" aria-labelledby="how-title">
      <div className="wrap">
        <div className="sec-h">
          <h2 id="how-title">How it works</h2>
        </div>
        <ol className="steps">
          {STEPS.map(([title, text], i) => (
            <li key={title}>
              <span className="step-n num" aria-hidden="true">{i + 1}</span>
              <h3>{title}</h3>
              <p>{text}</p>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}

function Fares({ session, onSelectPage }) {
  const [types, setTypes] = useState(undefined);
  useEffect(() => {
    let active = true;
    listTicketTypes().then((data) => active && setTypes(Array.isArray(data) ? data : null), () => active && setTypes(null));
    return () => { active = false; };
  }, []);

  const passenger = session?.role === "PASSENGER";
  return (
    <section className="band home-band" aria-labelledby="fares-title">
      <div className="wrap">
        <div className="sec-h">
          <h2 id="fares-title">Tickets</h2>
          <p>Buy on your phone and validate when you board. If the connection drops mid-purchase, just try again: you will not pay twice.</p>
        </div>
        {types === undefined && <p role="status">Loading fares…</p>}
        {types === null && <p className="notice">Fares are temporarily unavailable.</p>}
        {types && (
          <ul className="cards">
            {types.map((t) => (
              <li key={t.id} className="card tk">
                <div className="top">
                  <h3>{formatTicketName(t.name)}</h3>
                  <p className="price">{formatEuros(t.price_cents)}</p>
                </div>
                <div className="bot">
                  <dl>
                    <dt>Valid for</dt>
                    <dd>{formatValidity(t.validity_hours)}</dd>
                    <dt>Journeys</dt>
                    <dd>{formatJourneys(t.max_journeys)}</dd>
                  </dl>
                  {passenger && (
                    <button type="button" className="btn k" onClick={() => onSelectPage("tickets", { ticketTypeId: t.id })}>Buy</button>
                  )}
                  {!session && (
                    <button type="button" className="btn o" onClick={() => onSelectPage("tickets", { ticketTypeId: t.id })}>Sign in to buy</button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  );
}

export default function HomeSections({ session, onSelectPage, date = lisbonServiceDate() }) {
  const network = useLineNetwork();
  const trips = useTodayTrips(network.lines, date);
  return (
    <div className="home-sections">
      {network.status === "ready" && (
        <>
          <LineStatusRibbon lines={network.lines} trips={trips} />
          <LinesAtAGlance lines={network.lines} trips={trips} date={date}
            onOpenLine={(code) => onSelectPage("lines", { line: code })} />
        </>
      )}
      {network.status === "error" && (
        <div className="wrap"><p role="alert" className="notice">Line information is temporarily unavailable.</p></div>
      )}
      <HowItWorks />
      <Fares session={session} onSelectPage={onSelectPage} />
    </div>
  );
}

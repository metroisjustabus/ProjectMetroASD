// Spec 021 (FR18, FR19): the passenger's followed lines, stops and trips and the kinds of notice
// they want. Data is always read back from the API, so changes survive a reload (NP-07).
import { useEffect, useState } from "react";
import { follow, getPreferences, listNotifications, listSubscriptions, savePreferences, unfollow } from "../../api/notification.js";
import { requestCore } from "../../api/core.js";
import { listLines, listStops } from "../../api/network.js";
import { formatLisbon, formatServiceDay, lisbonClock, lisbonServiceDate } from "../../format.js";
import { lineTitle } from "../../lines.js";

const KINDS = [
  ["notify_delays", "Delays"],
  ["notify_cancellations", "Cancellations"],
  ["notify_diversions", "Diversions"],
];

async function tripLabel(id, lineCodes, signal) {
  try {
    const trip = await requestCore(`/api/trips/${encodeURIComponent(id)}`, { signal });
    const first = trip.stops?.[0];
    const leaves = first ? new Date(first.scheduled_arrival_utc) : null;
    const when = leaves ? `${lisbonClock(leaves)}, ${formatServiceDay(lisbonServiceDate(leaves))}` : "";
    return `${lineCodes.get(trip.line_id) ?? "Trip"} · ${first?.name ?? ""} ${when}`.trim();
  } catch {
    return "Trip";
  }
}

function useAlerts(reload) {
  const [state, setState] = useState({ status: "loading" });
  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    (async () => {
      try {
        const [subscriptions, preferences, lines, stops] = await Promise.all([
          listSubscriptions(signal), getPreferences(signal), listLines(signal), listStops(signal),
        ]);
        const lineCodes = new Map(lines.map((line) => [line.id, line.code]));
        const names = new Map([
          ...lines.map((line) => [`LINE|${line.id}`, lineTitle(line)]),
          ...stops.map((stop) => [`STOP|${stop.id}`, stop.name]),
        ]);
        for (const s of subscriptions.filter((item) => item.target_type === "TRIP_INSTANCE")) {
          names.set(`TRIP_INSTANCE|${s.target_id}`, await tripLabel(s.target_id, lineCodes, signal));
        }
        if (!signal.aborted) setState({ status: "ready", subscriptions, preferences, lines, stops, names });
      } catch {
        if (!signal.aborted) setState({ status: "unavailable" });
      }
    })();
    return () => controller.abort();
  }, [reload]);
  return state;
}

const TYPE_LABEL = { LINE: "Line", STOP: "Stop", TRIP_INSTANCE: "Trip", TRIP_TEMPLATE: "Trip (every day)" };

function Preferences({ initial }) {
  const [prefs, setPrefs] = useState(initial);
  const [status, setStatus] = useState("idle");

  async function save(event) {
    event.preventDefault();
    setStatus("saving");
    try {
      setPrefs(await savePreferences(prefs));
      setStatus("saved");
    } catch {
      setStatus("error");
    }
  }

  return (
    <form className="card alerts-prefs" onSubmit={save} aria-labelledby="alerts-prefs-heading">
      <h3 id="alerts-prefs-heading">What should we tell you?</h3>
      {KINDS.map(([field, label]) => (
        <label key={field}>
          <input type="checkbox" checked={prefs[field]}
            onChange={(event) => { setStatus("idle"); setPrefs({ ...prefs, [field]: event.target.checked }); }} />
          {label}
        </label>
      ))}
      <button className="btn y" type="submit" disabled={status === "saving"}>
        {status === "saving" ? "Saving…" : "Save preferences"}
      </button>
      {status === "saved" && <p role="status">Preferences saved.</p>}
      {status === "error" && <p role="alert">Could not save your preferences. Try again.</p>}
    </form>
  );
}

function AddFollow({ lines, stops, onAdded }) {
  const [type, setType] = useState("LINE");
  const [target, setTarget] = useState("");
  const [status, setStatus] = useState("idle");
  const options = type === "LINE"
    ? lines.filter((line) => line.is_active !== false).map((line) => [line.id, lineTitle(line)])
    : [...stops].sort((a, b) => a.name.localeCompare(b.name, "pt")).map((stop) => [stop.id, stop.name]);

  async function add(event) {
    event.preventDefault();
    if (!target) return;
    setStatus("saving");
    try {
      await follow(type, target);
      setStatus("idle");
      setTarget("");
      onAdded();
    } catch {
      setStatus("error");
    }
  }

  return (
    <form className="inspection-form alerts-add" onSubmit={add}>
      <label>
        Follow a
        <select value={type} onChange={(event) => { setType(event.target.value); setTarget(""); }}>
          <option value="LINE">Line</option>
          <option value="STOP">Stop</option>
        </select>
      </label>
      <label>
        {type === "LINE" ? "Line" : "Stop"}
        <select required value={target} onChange={(event) => setTarget(event.target.value)}>
          <option value="">Choose…</option>
          {options.map(([id, name]) => <option key={id} value={id}>{name}</option>)}
        </select>
      </label>
      <button className="inspection-search" type="submit" disabled={!target || status === "saving"}>Follow</button>
      {status === "error" && <p role="alert">Could not follow it. Try again.</p>}
    </form>
  );
}

// Spec 025 (PN-01…PN-04): the passenger's notices, newest first, with their own loading, empty
// and error states, so a failure here never hides the rest of the page (NFR1).
function Notices() {
  const [attempt, setAttempt] = useState(0);
  const [result, setResult] = useState({ attempt: -1 });
  useEffect(() => {
    const controller = new AbortController();
    listNotifications(controller.signal)
      .then((items) => setResult({ attempt, items }))
      .catch(() => {
        if (!controller.signal.aborted) setResult({ attempt, failed: true });
      });
    return () => controller.abort();
  }, [attempt]);

  const loading = result.attempt !== attempt;
  return (
    <section className="card alerts-notices" aria-labelledby="alerts-notices-heading">
      <h3 id="alerts-notices-heading">Your notices</h3>
      {loading && <p role="status">Loading your notices…</p>}
      {!loading && result.failed && (
        <div role="alert">
          <p>Your notices are temporarily unavailable.</p>
          <button type="button" className="btn o" onClick={() => setAttempt((n) => n + 1)}>Try again</button>
        </div>
      )}
      {!loading && result.items?.length === 0 && (
        <p>No notices yet. When something you follow is delayed, cancelled or diverted, it shows up here.</p>
      )}
      {!loading && result.items?.length > 0 && (
        <ul className="alerts-notice-list">
          {result.items.map((n) => (
            <li key={n.id}>
              <b>{n.title}</b>
              <span>{n.message}</span>
              <time dateTime={n.created_at}>{formatLisbon(n.created_at)}</time>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

export default function AlertsPage() {
  const [reload, setReload] = useState(0);
  const [removing, setRemoving] = useState("");
  const [failed, setFailed] = useState(false);
  const state = useAlerts(reload);
  const refresh = () => setReload((n) => n + 1);

  async function remove(id) {
    setRemoving(id);
    setFailed(false);
    try {
      await unfollow(id);
      refresh();
    } catch {
      setFailed(true);
    } finally {
      setRemoving("");
    }
  }

  return (
    <section className="alerts-page" aria-labelledby="alerts-heading">
      <h2 id="alerts-heading">Alerts</h2>
      <p>Follow lines, stops or trips and we notify you when they are delayed, cancelled or diverted.</p>
      <Notices />
      {state.status === "loading" && <p role="status">Loading your alerts…</p>}
      {state.status === "unavailable" && (
        <div role="alert" className="card alerts-unavailable">
          <p>Alerts are temporarily unavailable. Lines, trips and tickets keep working.</p>
          <button type="button" className="btn o" onClick={refresh}>Try again</button>
        </div>
      )}
      {state.status === "ready" && (
        <>
          <section aria-labelledby="alerts-following-heading">
            <h3 id="alerts-following-heading">You follow</h3>
            {state.subscriptions.length === 0 ? <p>You are not following anything yet.</p> : (
              <ul className="alerts-list">
                {state.subscriptions.map((s) => (
                  <li key={s.id}>
                    <span><b>{TYPE_LABEL[s.target_type] ?? s.target_type}</b> {state.names.get(`${s.target_type}|${s.target_id}`) ?? s.target_id}</span>
                    <button type="button" className="btn o" disabled={removing === s.id} onClick={() => remove(s.id)}
                      aria-label={`Unfollow ${state.names.get(`${s.target_type}|${s.target_id}`) ?? s.target_id}`}>
                      Unfollow
                    </button>
                  </li>
                ))}
              </ul>
            )}
            {failed && <p role="alert">Could not unfollow. Try again.</p>}
            <AddFollow lines={state.lines} stops={state.stops} onAdded={refresh} />
          </section>
          <Preferences initial={state.preferences} />
        </>
      )}
    </section>
  );
}

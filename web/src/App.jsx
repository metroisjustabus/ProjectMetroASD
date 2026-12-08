import { useEffect, useState } from "react";
import { TripTrackingPage } from "./pages/passenger";
import TicketStore from "./pages/passenger/TicketStore.jsx";
import TicketWallet from "./pages/passenger/TicketWallet.jsx";
import "./App.css";

// Simple page switch without a router dependency (spec 006 design).
const PAGES = [
  { id: "inicio", label: "Início" },
  { id: "bilhetes", label: "Bilhetes" },
  { id: "carteira", label: "Carteira" },
];

function getTripIdFromLocation() {
  if (typeof window === "undefined") {
    return "";
  }
  const match = window.location.pathname.match(/^\/trips\/([^/]+)$/);
  if (match && match[1]) {
    try {
      return decodeURIComponent(match[1]);
    } catch {
      return match[1];
    }
  }
  const params = new URLSearchParams(window.location.search);
  return params.get("trip") ?? "";
}

function BrandLogoMark() {
  return (
    <svg
      width="40"
      height="40"
      viewBox="0 0 46 46"
      aria-hidden="true"
    >
      <rect width="46" height="46" rx="12" fill="#FAC85A" />
      <path
        d="M11 33V14.5c0-1 1.2-1.5 1.9-.8L23 23.8l10.1-10.1c.7-.7 1.9-.2 1.9.8V33"
        fill="none"
        stroke="#191428"
        strokeWidth="5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="11" cy="33" r="3.4" fill="#191428" />
      <circle cx="35" cy="33" r="3.4" fill="#191428" />
      <circle
        cx="23"
        cy="23.8"
        r="3.4"
        fill="#FAC85A"
        stroke="#191428"
        strokeWidth="2.4"
      />
    </svg>
  );
}

function Home({ tripInput, onTripInputChange, onOpenTrip }) {
  const [message, setMessage] = useState("Loading...");
  const [health, setHealth] = useState("unknown");

  useEffect(() => {
    fetch("/api/hello")
      .then((r) => r.json())
      .then((d) => setMessage(d.message))
      .catch(() => setMessage("Backend unreachable"));

    fetch("/health")
      .then((r) => r.json())
      .then((d) => setHealth(d.status))
      .catch(() => setHealth("unreachable"));
  }, []);

  return (
    <div className="panel" style={{ display: "grid", gap: "1rem" }}>
      <div>
        <p style={{ margin: "0 0 0.35rem" }}>
          <strong>Backend says:</strong> {message}
        </p>
        <p style={{ margin: "0 0 0.35rem" }}>
          <strong>Health:</strong>{" "}
          <span
            className={
              health === "ok"
                ? "status-pill status-pill--ok"
                : "status-pill status-pill--bad"
            }
          >
            {health}
          </span>
        </p>
        <p className="muted num" style={{ margin: 0 }}>
          Built at: {new Date(__BUILD_TIME__).toLocaleString()}
        </p>
      </div>

      <hr style={{ border: 0, borderTop: "1px solid var(--rule)", margin: 0 }} />

      <div>
        <h2>Live Trip Tracking</h2>
        <form
          className="track-form"
          onSubmit={(e) => {
            e.preventDefault();
            onOpenTrip(tripInput);
          }}
        >
          <input
            type="text"
            aria-label="Trip Instance ID"
            placeholder="e.g. 4ea49409-ffbb-5ba8-a1e5-8473809e35ee"
            value={tripInput}
            onChange={(e) => onTripInputChange(e.target.value)}
            className="field-input"
          />
          <button type="submit" className="btn y">
            Track Trip
          </button>
        </form>
      </div>
    </div>
  );
}

export default function App() {
  const [page, setPage] = useState("inicio");
  const [activeTripId, setActiveTripId] = useState(getTripIdFromLocation);
  const [tripInput, setTripInput] = useState(activeTripId);

  useEffect(() => {
    const onPopState = () => {
      const nextId = getTripIdFromLocation();
      setActiveTripId(nextId);
      setTripInput(nextId);
    };
    window.addEventListener("popstate", onPopState);
    return () => window.removeEventListener("popstate", onPopState);
  }, []);

  const openTrip = (tripId) => {
    const trimmed = tripId.trim();
    if (!trimmed) {
      return;
    }
    window.history.pushState({}, "", `/trips/${encodeURIComponent(trimmed)}`);
    setActiveTripId(trimmed);
  };

  const handleBack = () => {
    window.history.pushState({}, "", "/");
    setActiveTripId("");
    setPage("inicio");
  };

  const handleSelectPage = (nextPage) => {
    if (activeTripId) {
      window.history.pushState({}, "", "/");
      setActiveTripId("");
    }
    setPage(nextPage);
  };

  return (
    <div className="app">
      <header className="site-header">
        <div className="nav-wrap">
          <div className="brand-lockup">
            <BrandLogoMark />
            <h1>MetroIsJustABus</h1>
          </div>
          <nav aria-label="Principal">
            {PAGES.map((p) => (
              <button
                key={p.id}
                type="button"
                aria-current={!activeTripId && page === p.id ? "page" : undefined}
                onClick={() => handleSelectPage(p.id)}
              >
                {p.label}
              </button>
            ))}
          </nav>
        </div>
      </header>
      <main className="app-main">
        {activeTripId ? (
          <TripTrackingPage tripInstanceId={activeTripId} onBack={handleBack} />
        ) : (
          <>
            {page === "inicio" && (
              <Home
                tripInput={tripInput}
                onTripInputChange={setTripInput}
                onOpenTrip={openTrip}
              />
            )}
            {page === "bilhetes" && (
              <TicketStore onBought={() => setPage("carteira")} />
            )}
            {page === "carteira" && <TicketWallet />}
          </>
        )}
      </main>
    </div>
  );
}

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
    <div className="panel">
      <p>
        <strong>Backend says:</strong> {message}
      </p>
      <p>
        <strong>Health:</strong>{" "}
        <span style={{ color: health === "ok" ? "green" : "red" }}>{health}</span>
      </p>
      <p className="muted">Built at: {new Date(__BUILD_TIME__).toLocaleString()}</p>

      <hr style={{ margin: "1.25rem 0" }} />

      <h2>Live Trip Tracking</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          onOpenTrip(tripInput);
        }}
        style={{ display: "flex", gap: "0.5rem", flexWrap: "wrap" }}
      >
        <input
          type="text"
          aria-label="Trip Instance ID"
          placeholder="e.g. trip-2026-12-02-L12-0805"
          value={tripInput}
          onChange={(e) => onTripInputChange(e.target.value)}
          style={{
            flex: "1 1 240px",
            padding: "0.5rem 0.75rem",
            borderRadius: 6,
            border: "1px solid #ccc",
            fontSize: "0.95rem",
          }}
        />
        <button type="submit">Track Trip</button>
      </form>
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
      <header>
        <h1>MetroIsJustABus</h1>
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
      </header>
      <main>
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

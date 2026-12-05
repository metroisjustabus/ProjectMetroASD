import { useEffect, useState } from "react";
import { TripTrackingPage } from "./pages/passenger";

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

export default function App() {
  const [activeTripId, setActiveTripId] = useState(getTripIdFromLocation);
  const [tripInput, setTripInput] = useState(activeTripId);
  const [message, setMessage] = useState("Loading...");
  const [health, setHealth] = useState("unknown");
  const [clicks, setClicks] = useState(0);

  useEffect(() => {
    const onPopState = () => {
      const nextId = getTripIdFromLocation();
      setActiveTripId(nextId);
      setTripInput(nextId);
    };
    window.addEventListener("popstate", onPopState);
    return () => window.removeEventListener("popstate", onPopState);
  }, []);

  useEffect(() => {
    if (activeTripId) {
      return undefined;
    }

    fetch("/api/hello")
      .then((r) => r.json())
      .then((d) => setMessage(d.message))
      .catch(() => setMessage("Backend unreachable"));

    fetch("/health")
      .then((r) => r.json())
      .then((d) => setHealth(d.status))
      .catch(() => setHealth("unreachable"));

    return undefined;
  }, [activeTripId]);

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
  };

  if (activeTripId) {
    return <TripTrackingPage tripInstanceId={activeTripId} onBack={handleBack} />;
  }

  return (
    <div style={{ fontFamily: "sans-serif", padding: "2rem", maxWidth: 640 }}>
      <h1>MetroIsJustABus</h1>

      <div style={{ padding: "1rem", background: "#f0f0f0", borderRadius: 8 }}>
        <p><strong>Backend says:</strong> {message}</p>
        <p>
          <strong>Health:</strong>{" "}
          <span style={{ color: health === "ok" ? "green" : "red" }}>
            {health}
          </span>
        </p>
      </div>

      <hr style={{ margin: "1.5rem 0" }} />

      <h2>Live Trip Tracking</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          openTrip(tripInput);
        }}
        style={{ display: "flex", gap: "0.5rem", flexWrap: "wrap" }}
      >
        <input
          type="text"
          aria-label="Trip Instance ID"
          placeholder="e.g. trip-2026-12-02-L12-0805"
          value={tripInput}
          onChange={(e) => setTripInput(e.target.value)}
          style={{
            flex: "1 1 240px",
            padding: "0.5rem 0.75rem",
            borderRadius: 6,
            border: "1px solid #ccc",
            fontSize: "0.95rem",
          }}
        />
        <button
          type="submit"
          style={{
            fontSize: "0.95rem",
            padding: "0.5rem 1rem",
            cursor: "pointer",
            borderRadius: 6,
            border: "1px solid #333",
            background: "#fff",
          }}
        >
          Track Trip
        </button>
      </form>

      <hr style={{ margin: "1.5rem 0" }} />

      <h2>Prove React is alive</h2>
      <button
        onClick={() => setClicks((c) => c + 1)}
        style={{
          fontSize: "1rem",
          padding: "0.5rem 1rem",
          cursor: "pointer",
          borderRadius: 6,
          border: "1px solid #333",
          background: "#fff",
        }}
      >
        Click me
      </button>
      <p>
        Button clicked <strong>{clicks}</strong> time{clicks === 1 ? "" : "s"}
      </p>

      <p style={{ marginTop: "2rem", fontSize: "0.85rem", color: "#666" }}>
        Built at: {new Date(__BUILD_TIME__).toLocaleString()}
      </p>
    </div>
  );
}

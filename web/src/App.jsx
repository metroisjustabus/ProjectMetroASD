import { useEffect, useState } from "react";
import TicketStore from "./pages/passenger/TicketStore.jsx";
import TicketWallet from "./pages/passenger/TicketWallet.jsx";
import Notifications from "./pages/passenger/Notifications.jsx";
import "./App.css";

// Simple page switch without a router dependency (spec 006 design).
const PAGES = [
  { id: "inicio", label: "Início" },
  { id: "bilhetes", label: "Bilhetes" },
  { id: "carteira", label: "Carteira" },
  { id: "notifications", label: "Notifications" },
];

function Home() {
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
    </div>
  );
}

export default function App() {
  const [page, setPage] = useState("inicio");

  return (
    <div className="app">
      <header>
        <h1>MetroIsJustABus</h1>
        <nav aria-label="Principal">
          {PAGES.map((p) => (
            <button
              key={p.id}
              type="button"
              aria-current={page === p.id ? "page" : undefined}
              onClick={() => setPage(p.id)}
            >
              {p.label}
            </button>
          ))}
        </nav>
      </header>
      <main>
        {page === "inicio" && <Home />}
        {page === "bilhetes" && <TicketStore onBought={() => setPage("carteira")} />}
        {page === "carteira" && <TicketWallet />}
        {page === "notifications" && <Notifications />}
      </main>
    </div>
  );
}

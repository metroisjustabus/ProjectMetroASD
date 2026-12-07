import { useEffect, useState, useSyncExternalStore } from "react";
import TicketStore from "./pages/passenger/TicketStore.jsx";
import TicketWallet from "./pages/passenger/TicketWallet.jsx";
import StaffInspection from "./pages/staff/StaffInspection.jsx";
import StaffAccess from "./pages/staff/StaffAccess.jsx";
import { getSession, getToken } from "./auth.js";
import "./App.css";

const STAFF_ROUTE = "#/staff/inspection";

function subscribeToHash(update) {
  window.addEventListener("hashchange", update);
  return () => window.removeEventListener("hashchange", update);
}

function getStaffRoute() {
  return window.location.hash === STAFF_ROUTE;
}

function getActiveToken() {
  const token = getToken();
  return getSession(Date.now(), token) ? token : null;
}

function subscribeToSession(update) {
  let timer;
  function refresh() {
    clearTimeout(timer);
    const expiresAt = getSession()?.expiresAt;
    if (expiresAt != null) {
      timer = setTimeout(refresh, Math.min(expiresAt - Date.now(), 2_147_483_647));
    }
    update();
  }

  window.addEventListener("storage", refresh);
  window.addEventListener("focus", refresh);
  refresh();
  return () => {
    clearTimeout(timer);
    window.removeEventListener("storage", refresh);
    window.removeEventListener("focus", refresh);
  };
}

// Simple page switch without a router dependency (spec 006 design).
const PAGES = [
  { id: "inicio", label: "Início" },
  { id: "bilhetes", label: "Bilhetes" },
  { id: "carteira", label: "Carteira" },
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
  const staffRoute = useSyncExternalStore(subscribeToHash, getStaffRoute);
  const token = useSyncExternalStore(subscribeToSession, getActiveToken);
  const session = getSession(undefined, token);

  function openPage(id) {
    if (staffRoute) window.location.assign("#");
    setPage(id);
  }

  return (
    <div className="app">
      <header>
        <h1>MetroIsJustABus</h1>
        <nav aria-label="Principal">
          {PAGES.map((p) => (
            <button
              key={p.id}
              type="button"
              aria-current={!staffRoute && page === p.id ? "page" : undefined}
              onClick={() => openPage(p.id)}
            >
              {p.label}
            </button>
          ))}
          {session?.role === "STAFF" && (
            <a className="staff-link" href={STAFF_ROUTE} aria-current={staffRoute ? "page" : undefined}>
              Staff inspection
            </a>
          )}
        </nav>
      </header>
      <main>
        {staffRoute && (
          <StaffAccess key={token} session={session}>
            {(onAccessError) => <StaffInspection onAccessError={onAccessError} />}
          </StaffAccess>
        )}
        {!staffRoute && page === "inicio" && <Home />}
        {!staffRoute && page === "bilhetes" && <TicketStore onBought={() => setPage("carteira")} />}
        {!staffRoute && page === "carteira" && <TicketWallet />}
      </main>
    </div>
  );
}

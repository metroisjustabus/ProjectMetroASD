import { useEffect, useState, useSyncExternalStore } from "react";
import { TripTrackingPage } from "./pages/passenger";
import NetworkPage from "./pages/passenger/NetworkPage.jsx";
import TicketStore from "./pages/passenger/TicketStore.jsx";
import TicketWallet from "./pages/passenger/TicketWallet.jsx";
import StaffInspection from "./pages/staff/StaffInspection.jsx";
import StaffValidation from "./pages/staff/StaffValidation.jsx";
import StaffAccess from "./pages/staff/StaffAccess.jsx";
import StaffDisruptions from "./pages/staff/StaffDisruptions.jsx";
import AlertsPage from "./pages/passenger/AlertsPage.jsx";
import Notifications from "./pages/passenger/Notifications.jsx";
import { getSession, refreshSession, subscribeSession } from "./auth.js";
import AuthPanel from "./pages/auth/AuthPanel.jsx";
import { lisbonClock, lisbonServiceDate } from "./format.js";
import HomeSections from "./components/HomeSections.jsx";
import { HomeHero, SiteFooter, SiteHeader } from "./components/SiteChrome.jsx";
import { canOpenPage, staffPageOf } from "./routes.js";
import LinesPage from "./pages/passenger/LinesPage.jsx";
import NetworkMapPage from "./pages/passenger/NetworkMapPage.jsx";
import "./App.css";

function subscribeToHash(update) {
  window.addEventListener("hashchange", update);
  return () => window.removeEventListener("hashchange", update);
}

function getStaffRoute() {
  return staffPageOf(window.location.hash);
}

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
  const [page, setPage] = useState("home");
  const [linesTab, setLinesTab] = useState("");
  const [activeTripId, setActiveTripId] = useState(getTripIdFromLocation);
  const [tripQuery, setTripQuery] = useState(() => ({ originId: "", destinationId: "", date: lisbonServiceDate(), time: lisbonClock(), submitted: null }));
  const staffRoute = useSyncExternalStore(subscribeToHash, getStaffRoute);
  const session = useSyncExternalStore(subscribeSession, getSession);
  const sessionKey = session?.userId ?? "guest";
  // SH-09: a passenger page is never shown without a passenger session (e.g. after signing out).
  const currentPage = canOpenPage(page, session) ? page : "home";

  useEffect(() => {
    const refresh = () => { refreshSession().catch(() => {}); };
    refresh();
    window.addEventListener("focus", refresh);
    return () => window.removeEventListener("focus", refresh);
  }, []);

  useEffect(() => {
    const onPopState = () => {
      const nextId = getTripIdFromLocation();
      setActiveTripId(nextId);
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
    setPage("home");
  };

  const showHome = !staffRoute && !activeTripId && currentPage === "home";

  const handleSelectPage = (nextPage, options = {}) => {
    if (nextPage === "lines") setLinesTab(options.line ?? "");
    if (activeTripId || staffRoute) {
      window.history.pushState({}, "", "/");
      setActiveTripId("");
      // pushState does not notify the FR14 hash route subscriber.
      if (staffRoute) window.dispatchEvent(new Event("hashchange"));
    }
    setPage(nextPage);
  };

  return (
    <div className="app">
      <SiteHeader
        currentPage={staffRoute || activeTripId ? null : currentPage}
        staffRoute={staffRoute}
        session={session}
        onSelectPage={handleSelectPage}
      />
      <main className={showHome ? "app-main app-main--full" : "app-main"}>
        {staffRoute ? (
          session === undefined ? <p role="status">Checking your session…</p> : (
            <StaffAccess key={sessionKey} session={session}>
              {(onAccessError) => staffRoute === "disruptions"
                ? <StaffDisruptions onAccessError={onAccessError} />
                : staffRoute === "validation"
                  ? <StaffValidation onAccessError={onAccessError} />
                  : <StaffInspection onAccessError={onAccessError} />}
            </StaffAccess>
          )
        ) : activeTripId ? (
          <TripTrackingPage tripInstanceId={activeTripId} onBack={handleBack} />
        ) : (
          <>
            {currentPage === "home" && (
              <HomeHero
                tripQuery={tripQuery}
                onTripQueryChange={setTripQuery}
                onOpenTrip={openTrip}
                onSelectPage={handleSelectPage}
              />
            )}
            {currentPage === "home" && <HomeSections session={session} onSelectPage={handleSelectPage} />}
            {currentPage === "lines" && <LinesPage key={linesTab} initialLine={linesTab} />}
            {currentPage === "map" && <NetworkMapPage />}
            {currentPage === "network" && <NetworkPage />}
            {currentPage === "tickets" && <TicketStore key={sessionKey} onBought={() => setPage("wallet")} />}
            {currentPage === "wallet" && <TicketWallet key={sessionKey} />}
            {currentPage === "alerts" && <AlertsPage key={sessionKey} />}
            {currentPage === "notifications" && <Notifications key={sessionKey} />}
            {currentPage === "account" && <AuthPanel session={session} />}
          </>
        )}
      </main>
      <SiteFooter session={session} onSelectPage={handleSelectPage} />
    </div>
  );
}

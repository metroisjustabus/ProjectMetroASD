import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { TripTrackingPage } from "./pages/passenger";
import StaffNetwork from "./pages/staff/StaffNetwork.jsx";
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
import { canOpenPage, isPassengerPage, pagePath, readRoute, signInPath } from "./routes.js";
import LinesPage from "./pages/passenger/LinesPage.jsx";
import NetworkMapPage from "./pages/passenger/NetworkMapPage.jsx";
import "./App.css";

function subscribeToLocation(update) {
  window.addEventListener("hashchange", update);
  window.addEventListener("popstate", update);
  return () => {
    window.removeEventListener("hashchange", update);
    window.removeEventListener("popstate", update);
  };
}

function getLocation() {
  return window.location.pathname + window.location.search + window.location.hash;
}

function navigate(path, replace = false) {
  if (path === getLocation()) return;
  if (replace) window.history.replaceState({}, "", path);
  else window.history.pushState({}, "", path);
  window.dispatchEvent(new Event("popstate"));
}

export default function App() {
  const [tripQuery, setTripQuery] = useState(() => ({ originId: "", destinationId: "", date: lisbonServiceDate(), time: lisbonClock(), submitted: null }));
  const location = useSyncExternalStore(subscribeToLocation, getLocation);
  const { page, returnTo, ticketTypeId, line, passengerOnly, tripId: activeTripId, staffRoute } = readRoute(location);
  const session = useSyncExternalStore(subscribeSession, getSession);
  const sessionKey = session?.userId ?? "guest";
  const previousSession = useRef(session);
  // SH-09: a passenger page is never shown without a passenger session (e.g. after signing out).
  const currentPage = canOpenPage(page, session) ? page : "home";
  const checkingSession = session === undefined && (isPassengerPage(page) || page === "sign-in" || page === "account");

  useEffect(() => {
    const refresh = () => { refreshSession().catch(() => {}); };
    refresh();
    window.addEventListener("focus", refresh);
    return () => window.removeEventListener("focus", refresh);
  }, []);

  // SR-03/SR-04: the sign-in URL survives a reload; access is granted only by the server session.
  useEffect(() => {
    const lostPassenger = previousSession.current?.role === "PASSENGER" && session?.role !== "PASSENGER";
    previousSession.current = session;
    if (staffRoute || activeTripId || session === undefined) return;
    if (page === "sign-in" && session) {
      const destination = session.role === "PASSENGER" && returnTo ? returnTo : "account";
      navigate(pagePath(destination, { ticketTypeId, passengerOnly: session.role === "STAFF" && Boolean(returnTo) }), true);
    } else if (isPassengerPage(page) && session?.role !== "PASSENGER") {
      navigate(lostPassenger ? "/" : session ? pagePath("account", { passengerOnly: true }) : signInPath(page, ticketTypeId), true);
    } else if (page === "account" && session === null) {
      navigate(signInPath(), true);
    }
  }, [page, returnTo, ticketTypeId, session, staffRoute, activeTripId]);

  const openTrip = (tripId) => {
    const trimmed = tripId.trim();
    if (!trimmed) {
      return;
    }
    navigate(`/trips/${encodeURIComponent(trimmed)}`);
  };

  const handleBack = () => navigate("/");

  const showHome = !staffRoute && !activeTripId && currentPage === "home";

  const handleSelectPage = (nextPage, options = {}) => {
    if (isPassengerPage(nextPage) && session?.role !== "PASSENGER") {
      navigate(session ? pagePath("account", { passengerOnly: true }) : signInPath(nextPage, options.ticketTypeId));
      return;
    }
    navigate(nextPage === "account" && !session ? signInPath() : pagePath(nextPage, options));
  };

  const handleSignedIn = (profile) => {
    const destination = profile.role === "PASSENGER" && returnTo ? returnTo : "account";
    navigate(pagePath(destination, { ticketTypeId, passengerOnly: profile.role === "STAFF" && Boolean(returnTo) }), true);
  };

  return (
    <div className="app">
      <SiteHeader
        currentPage={staffRoute || activeTripId ? null : page === "sign-in" ? "account" : currentPage}
        staffRoute={staffRoute}
        session={session}
        onSelectPage={handleSelectPage}
      />
      <main className={showHome ? "app-main app-main--full" : "app-main"}>
        {staffRoute ? (
          session === undefined ? <p role="status">Checking your session…</p> : (
            <StaffAccess key={sessionKey} session={session}>
              {(onAccessError) => staffRoute === "network"
                ? <StaffNetwork onAccessError={onAccessError} />
                : staffRoute === "disruptions"
                ? <StaffDisruptions onAccessError={onAccessError} />
                : staffRoute === "validation"
                  ? <StaffValidation onAccessError={onAccessError} />
                  : <StaffInspection onAccessError={onAccessError} />}
            </StaffAccess>
          )
        ) : activeTripId ? (
          <TripTrackingPage tripInstanceId={activeTripId} onBack={handleBack} />
        ) : checkingSession ? <p role="status">Checking your session…</p> : (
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
            {currentPage === "lines" && <LinesPage key={line} initialLine={line} />}
            {currentPage === "map" && <NetworkMapPage />}
            {currentPage === "network" && <NetworkPage />}
            {currentPage === "tickets" && <TicketStore key={sessionKey} selectedTypeId={ticketTypeId} onBought={() => handleSelectPage("wallet")} />}
            {currentPage === "wallet" && <TicketWallet key={sessionKey} />}
            {currentPage === "alerts" && <AlertsPage key={sessionKey} />}
            {currentPage === "notifications" && <Notifications key={sessionKey} />}
            {(currentPage === "account" || currentPage === "sign-in") && (
              <AuthPanel session={session} onSignedIn={handleSignedIn} returnTo={returnTo} passengerOnly={passengerOnly} />
            )}
          </>
        )}
      </main>
      <SiteFooter session={session} onSelectPage={handleSelectPage} />
    </div>
  );
}

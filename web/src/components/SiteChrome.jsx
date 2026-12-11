import { STAFF_NETWORK_ROUTE } from "../routes.js";
import { useLayoutEffect, useRef, useState } from "react";
import heroScene from "../assets/hero-bus.svg?raw";
import { STAFF_VALIDATION_ROUTE } from "../routes.js";
import TripFinder from "../pages/passenger/TripFinder.jsx";
import { isPassengerPage, pagePath, pagesFor, signInPath, STAFF_ROUTE, STAFF_DISRUPTIONS_ROUTE } from "../routes.js";

// Spec 017 (SH-04..06): navbar, home hero and footer from design/index.html (AGENTS.md 9.6).
// SH-09: only the pages the visitor can use are listed (passenger pages need a PASSENGER session,
// Staff inspection a STAFF session); the servers still check the role on every request.

function BrandLogoMark({ size = 46 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 46 46" aria-hidden="true">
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
      <circle cx="23" cy="23.8" r="3.4" fill="#FAC85A" stroke="#191428" strokeWidth="2.4" />
    </svg>
  );
}

function Wordmark() {
  return (
    <span className="wm">
      metro is<span>just a bus</span>
    </span>
  );
}

function goTo(event, onSelectPage, page) {
  event.preventDefault();
  onSelectPage(page);
}

export function SiteHeader({ currentPage, staffRoute, session, onSelectPage }) {
  const [open, setOpen] = useState(false);
  const select = (page) => {
    setOpen(false);
    onSelectPage(page);
  };

  return (
    <header className="site-header">
      <div className="wrap nav">
        <a className="logo" href="/" aria-label="MetroIsJustABus, home" onClick={(e) => goTo(e, select, "home")}>
          <BrandLogoMark />
          <Wordmark />
        </a>
        <nav className="main-nav" aria-label="Main">
          <div className={open ? "links open" : "links"} id="main-links">
            {pagesFor(session).map((p) => (
              <button
                key={p.id}
                type="button"
                aria-current={currentPage === p.id ? "page" : undefined}
                onClick={() => select(p.id)}
              >
                {p.label}
              </button>
            ))}
            {session?.role === "STAFF" && (
              <a className="nav-staff" href={STAFF_NETWORK_ROUTE}
                aria-current={staffRoute === "network" ? "page" : undefined}
                onClick={() => setOpen(false)}>Manage network</a>
            )}
            {session?.role === "STAFF" && (
              <a
                className="nav-staff"
                href={STAFF_ROUTE}
                aria-current={staffRoute === "inspection" ? "page" : undefined}
                onClick={() => setOpen(false)}
              >
                Staff inspection
              </a>
            )}
            {session?.role === "STAFF" && (
              <a
                className="nav-staff"
                href={STAFF_DISRUPTIONS_ROUTE}
                aria-current={staffRoute === "disruptions" ? "page" : undefined}
                onClick={() => setOpen(false)}
              >
                Disruptions
              </a>
            )}
            {session?.role === "STAFF" && (
              <a className="nav-staff" href={STAFF_VALIDATION_ROUTE}
                aria-current={staffRoute === "validation" ? "page" : undefined}
                onClick={() => setOpen(false)}>Validate tickets</a>
            )}
          </div>
          <div className="acct">
            <button
              type="button"
              className="btn o account-link"
              aria-current={currentPage === "account" ? "page" : undefined}
              onClick={() => select("account")}
            >
              {session ? "Account" : "Sign in"}
            </button>
            {(session === null || session?.role === "PASSENGER") && (
              <button type="button" className="btn y buy-link" onClick={() => select("tickets")}>
                Buy ticket
              </button>
            )}
          </div>
        </nav>
        <button
          type="button"
          className="btn burger"
          aria-expanded={open}
          aria-controls="main-links"
          onClick={() => setOpen((o) => !o)}
        >
          Menu
        </button>
      </div>
    </header>
  );
}

export function HomeHero({ tripQuery, onTripQueryChange, onOpenTrip, onSelectPage }) {
  const heroRef = useRef(null);

  // SH-05: the header height changes with the role, viewport and loaded font.
  // Reserve exactly the remaining viewport for the opening scene (without clipping results).
  useLayoutEffect(() => {
    const hero = heroRef.current;
    const header = hero?.closest(".app")?.querySelector(".site-header");
    if (!header) return;
    const measure = () => hero.style.setProperty("--hero-header-height", `${header.getBoundingClientRect().height}px`);
    measure();
    if (typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(measure);
    observer.observe(header);
    return () => observer.disconnect();
  }, []);

  return (
    <section ref={heroRef} className="hero" aria-labelledby="hero-title">
      <div className="wrap">
        <div>
          <h1 id="hero-title">
            Coimbra to Lousã, <em>no traffic lights</em> in between.
          </h1>
          <p className="lead">
            Electric buses on their own busway, 32 stops to Serpins and departures to the minute.
          </p>
          <div className="hero-actions">
            <button type="button" className="btn k" onClick={() => onSelectPage("lines")}>
              See the lines
            </button>
            <button type="button" className="btn o" onClick={() => onSelectPage("map")}>
              Network map
            </button>
          </div>
        </div>
        {/* SH-12: the dark card of the design holds the trip search (FR5, PR #76). */}
        <div className="plan">
          <TripFinder query={tripQuery} onQueryChange={onTripQueryChange} onOpenTrip={onOpenTrip} />
        </div>
        <div className="scene" aria-hidden="true" dangerouslySetInnerHTML={{ __html: heroScene }} />
      </div>
    </section>
  );
}

export function SiteFooter({ session, onSelectPage }) {
  const href = (page) => isPassengerPage(page) && !session
    ? signInPath(page)
    : page === "account" && !session ? signInPath() : pagePath(page);
  const link = (page, label) => (
    <a href={href(page)} onClick={(e) => goTo(e, onSelectPage, page)}>{label}</a>
  );
  return (
    <footer className="site-footer">
      <div className="wrap">
        <div>
          <span className="logo">
            <Wordmark />
          </span>
          <p>Academic project: a public-transport platform inspired by the Coimbra, Miranda do Corvo and Lousã network.</p>
        </div>
        <div>
          <b>Travel</b>
          {link("lines", "Line diagrams")}
          {link("map", "Network map")}
          {link("network", "Stops and times")}
        </div>
        {(session === null || session?.role === "PASSENGER") ? (
          <div>
            <b>Tickets</b>
            {link("tickets", "Fares")}
            {link("wallet", "My tickets")}
            {session?.role === "PASSENGER" && <>{link("alerts", "Alerts")}{link("notifications", "Notifications")}</>}
            {link("account", session ? "My account" : "Sign in or sign up")}
          </div>
        ) : (
          <div>
            <b>Account</b>
            {link("account", session ? "My account" : "Sign in or sign up")}
          </div>
        )}
        {session?.role === "STAFF" && (
          <div>
            <b>Staff</b>
            <a href={STAFF_NETWORK_ROUTE}>Manage network</a>
            <a href={STAFF_ROUTE}>Validations</a>
            <a href={STAFF_DISRUPTIONS_ROUTE}>Disruptions</a>
            <a href={STAFF_VALIDATION_ROUTE}>Validate tickets</a>
          </div>
        )}
      </div>
      <div className="fbar">
        <div className="wrap num">
          MetroIsJustABus · build {new Date(__BUILD_TIME__).toLocaleString("en-GB", { timeZone: "Europe/Lisbon" })}
        </div>
      </div>
    </footer>
  );
}

// Pages of the simple page switch (spec 006) and the Staff hash route (FR14, spec 016).
// Spec 017 (SH-09): a page with a role is only listed and opened for a session with that role.
// The servers still check the role on every protected request (AGENTS.md section 6).
export const STAFF_NETWORK_ROUTE = "#/staff/network";
export const STAFF_ROUTE = "#/staff/inspection";
// Spec 028: staff disruption management (FR6-FR8).
export const STAFF_DISRUPTIONS_ROUTE = "#/staff/disruptions";
export const STAFF_VALIDATION_ROUTE = "#/staff/validation";

// Which staff page the hash opens, or "" for a public route.
export function staffPageOf(hash) {
  if (hash === STAFF_NETWORK_ROUTE) return "network";
  if (hash === STAFF_ROUTE) return "inspection";
  if (hash === STAFF_DISRUPTIONS_ROUTE) return "disruptions";
  if (hash === STAFF_VALIDATION_ROUTE) return "validation";
  return "";
}

const paths = {
  home: "/", lines: "/lines", map: "/map", network: "/network",
  tickets: "/tickets", wallet: "/wallet", alerts: "/alerts", notifications: "/notifications", account: "/account", "sign-in": "/sign-in",
};

const isTicketDestination = (page) => page === "tickets" || page === "wallet";
export const isPassengerPage = (page) => isTicketDestination(page) || page === "alerts" || page === "notifications";

// SR-01–SR-04: only known internal destinations can be restored after sign-in.
export function pagePath(page, { ticketTypeId = "", line = "", passengerOnly = false } = {}) {
  const query = new URLSearchParams();
  if (page === "tickets" && ticketTypeId) query.set("ticket_type_id", ticketTypeId);
  if (page === "lines" && line) query.set("line", line);
  if (page === "account" && passengerOnly) query.set("passenger_only", "1");
  return (paths[page] ?? "/") + (query.size ? "?" + query : "");
}

export function signInPath(returnTo, ticketTypeId = "") {
  const query = new URLSearchParams();
  if (isTicketDestination(returnTo)) query.set("return", returnTo);
  if (returnTo === "tickets" && ticketTypeId) query.set("ticket_type_id", ticketTypeId);
  return "/sign-in" + (query.size ? "?" + query : "");
}

export function readRoute(location) {
  const url = new URL(location, "https://metro.local");
  const page = Object.keys(paths).find((name) => paths[name] === url.pathname) ?? "home";
  const requested = url.searchParams.get("return");
  const returnTo = page === "sign-in" && isTicketDestination(requested) ? requested : "";
  const ticketTypeId = page === "tickets" || returnTo === "tickets"
    ? url.searchParams.get("ticket_type_id") ?? "" : "";
  let tripId = url.searchParams.get("trip") ?? "";
  const match = url.pathname.match(/^\/trips\/([^/]+)$/);
  if (match) {
    try { tripId = decodeURIComponent(match[1]); } catch { tripId = match[1]; }
  }
  return {
    page, returnTo, ticketTypeId,
    line: url.searchParams.get("line") ?? "",
    passengerOnly: page === "account" && url.searchParams.get("passenger_only") === "1",
    tripId, staffRoute: staffPageOf(url.hash),
  };
}

export const PAGES = [
  { id: "home", label: "Home" },
  { id: "lines", label: "Lines" },
  { id: "map", label: "Map" },
  { id: "network", label: "Network" },
  { id: "tickets", label: "Tickets", role: "PASSENGER" },
  { id: "wallet", label: "Wallet", role: "PASSENGER" },
  // Spec 029 (FR18, FR19): followed lines, stops and trips and notification preferences.
  { id: "alerts", label: "Alerts", role: "PASSENGER" },
  // Spec 015 + 025 (FR20, issue #62): the passenger's own notifications.
  { id: "notifications", label: "Notifications", role: "PASSENGER" },
];

export function canOpenPage(pageId, session) {
  if (pageId === "account" || pageId === "sign-in") return true;
  const page = PAGES.find((p) => p.id === pageId);
  return Boolean(page) && (!page.role || session?.role === page.role);
}

export function pagesFor(session) {
  return PAGES.filter((page) => canOpenPage(page.id, session));
}

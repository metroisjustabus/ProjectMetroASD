// Pages of the simple page switch (spec 006) and the Staff hash route (FR14, spec 016).
// Spec 017 (SH-09): a page with a role is only listed and opened for a session with that role.
// The servers still check the role on every protected request (AGENTS.md section 6).
export const STAFF_ROUTE = "#/staff/inspection";
// Spec 028: staff disruption management (FR6-FR8).
export const STAFF_DISRUPTIONS_ROUTE = "#/staff/disruptions";
export const STAFF_VALIDATION_ROUTE = "#/staff/validation";

// Which staff page the hash opens, or "" for a public route.
export function staffPageOf(hash) {
  if (hash === STAFF_ROUTE) return "inspection";
  if (hash === STAFF_DISRUPTIONS_ROUTE) return "disruptions";
  if (hash === STAFF_VALIDATION_ROUTE) return "validation";
  return "";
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
  if (pageId === "account") return true;
  const page = PAGES.find((p) => p.id === pageId);
  return Boolean(page) && (!page.role || session?.role === page.role);
}

export function pagesFor(session) {
  return PAGES.filter((page) => canOpenPage(page.id, session));
}

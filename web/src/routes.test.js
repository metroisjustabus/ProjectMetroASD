import { describe, expect, it } from "vitest";
import { canOpenPage, pagePath, readRoute, signInPath } from "./routes.js";

describe("SR-01/SR-04: routing remains compatible with the integrated staff and alert pages", () => {
  it("keeps the notification pages available to passengers at their own paths", () => {
    for (const page of ["alerts", "notifications"]) {
      expect(readRoute(pagePath(page)).page).toBe(page);
      expect(canOpenPage(page, { role: "PASSENGER" })).toBe(true);
      expect(canOpenPage(page, { role: "STAFF" })).toBe(false);
      expect(canOpenPage(page, null)).toBe(false);
      // The approved sign-in purchase intent only allows Tickets and Wallet.
      expect(signInPath(page)).toBe("/sign-in");
      expect(readRoute("/sign-in?return=" + page).returnTo).toBe("");
    }
  });

  it("preserves all integrated Staff hash routes even from a trip or account", () => {
    expect(readRoute("/trips/trip-1#/staff/inspection").staffRoute).toBe("inspection");
    expect(readRoute("/account#/staff/disruptions").staffRoute).toBe("disruptions");
    expect(readRoute("/account#/staff/unknown").staffRoute).toBe("");
  });
});

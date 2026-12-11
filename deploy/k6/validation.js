// Spec 031 SL-03 (NFR3, AM-05, AM-12): the same validation sent by 20 virtual users at once, with the
// same staff session, Idempotency-Key, ticket and trip, must be accepted once: one journey used and
// one more passenger in the trip's occupancy.
import http from "k6/http";
import { check, fail } from "k6";
import {
  BASE, VUS, getJSON, lisbonToday, newPassenger, randomId, sessionParams, signIn, ticketType,
} from "./lib.js";

export const options = {
  insecureSkipTLSVerify: true, // local self-signed certificate (Caddy "tls internal") only
  scenarios: {
    same_validation: { executor: "per-vu-iterations", vus: VUS, iterations: 1, maxDuration: "60s" },
  },
  thresholds: { checks: ["rate==1"] },
};

function occupancy(s, tripId) {
  // Public occupancy read, served by Ticketing through Caddy (/ticketing/*).
  return getJSON(s, `/ticketing/api/occupancy/${encodeURIComponent(tripId)}`).current_occupancy;
}

function walletTicket(passenger, ticketId) {
  return getJSON(passenger, "/api/ticketing/tickets/me").find((t) => t.id === ticketId);
}

export function setup() {
  if (!__ENV.STAFF_EMAIL || !__ENV.STAFF_PASSWORD) fail("set STAFF_EMAIL and STAFF_PASSWORD");
  const passenger = newPassenger();
  // A 10-journey pack (T2), so the single journey used is visible (10 -> 9).
  const bought = http.post(
    `${BASE}/api/ticketing/tickets`,
    JSON.stringify({ ticket_type_id: ticketType(passenger, "T2").id }),
    sessionParams(passenger, { "Idempotency-Key": randomId() }),
  );
  if (bought.status !== 201) fail(`setup purchase: HTTP ${bought.status}`);
  const ticketId = bought.json("id");

  const staff = signIn(__ENV.STAFF_EMAIL, __ENV.STAFF_PASSWORD);
  if (staff.role !== "STAFF") fail(`expected a STAFF account, got ${staff.role}`);

  const trips = getJSON(staff, `/api/trips?date=${lisbonToday()}`).filter((t) => t.status === "NORMAL");
  if (!trips.length) fail("no NORMAL trip today");
  const tripId = trips[Math.floor(trips.length / 2)].id; // a trip from the middle of the day

  return {
    passenger, staff, ticketId, tripId, key: randomId(),
    journeysBefore: walletTicket(passenger, ticketId).remaining_journeys,
    occupancyBefore: occupancy(staff, tripId),
  };
}

export default function (data) {
  const res = http.post(
    `${BASE}/api/ticketing/validations`,
    JSON.stringify({ ticket_id: data.ticketId, trip_instance_id: data.tripId }),
    sessionParams(data.staff, { "Idempotency-Key": data.key }),
  );
  const ok = res.status === 200 || res.status === 201;
  const body = ok ? res.json() : {};
  console.log(
    `RESULT validation status=${res.status} id=${body.id} result=${body.status} ms=${res.timings.duration.toFixed(1)}`,
  );
  check(res, {
    "status 200 or 201": () => ok,
    "validation ACCEPTED": () => body.status === "ACCEPTED",
  });
}

export function teardown(data) {
  const journeysAfter = walletTicket(data.passenger, data.ticketId).remaining_journeys;
  const occupancyAfter = occupancy(data.staff, data.tripId);
  const history = getJSON(data.staff, `/api/ticketing/validations?ticket_id=${data.ticketId}`);
  console.log(
    `SUMMARY validation key=${data.key} ticket=${data.ticketId} trip=${data.tripId} ` +
      `journeys=${data.journeysBefore}->${journeysAfter} occupancy=${data.occupancyBefore}->${occupancyAfter} ` +
      `history_rows=${history.length}`,
  );
  check(null, {
    "exactly one journey used": () => journeysAfter === data.journeysBefore - 1,
    "occupancy rose by exactly one": () => occupancyAfter === data.occupancyBefore + 1,
    "one validation in the ticket history": () => history.length === 1,
  });
}

// Spec 031 SL-02 (NFR3, AM-04): the same purchase sent by 20 virtual users at once, with the same
// session, Idempotency-Key and payload, must create exactly one ticket.
import http from "k6/http";
import { check } from "k6";
import { BASE, VUS, getJSON, newPassenger, randomId, sessionParams, ticketType } from "./lib.js";

export const options = {
  insecureSkipTLSVerify: true, // local self-signed certificate (Caddy "tls internal") only
  scenarios: {
    same_purchase: { executor: "per-vu-iterations", vus: VUS, iterations: 1, maxDuration: "60s" },
  },
  thresholds: { checks: ["rate==1"] },
};

export function setup() {
  const passenger = newPassenger();
  const type = ticketType(passenger, "T1");
  // KEY_MODE=distinct sends a different key per request: the negative control of T3, which must
  // produce more than one ticket (proves the check below would catch a broken idempotency).
  return { passenger, typeId: type.id, key: randomId(), distinct: __ENV.KEY_MODE === "distinct" };
}

export default function (data) {
  const key = data.distinct ? randomId() : data.key;
  const res = http.post(
    `${BASE}/api/ticketing/tickets`,
    JSON.stringify({ ticket_type_id: data.typeId }),
    sessionParams(data.passenger, { "Idempotency-Key": key }),
  );
  const id = res.status < 300 ? res.json("id") : null;
  console.log(`RESULT purchase status=${res.status} id=${id} ms=${res.timings.duration.toFixed(1)}`);
  check(res, {
    "status 200 or 201": (r) => r.status === 200 || r.status === 201,
    "ticket id returned": () => Boolean(id),
  });
}

export function teardown(data) {
  const tickets = getJSON(data.passenger, "/api/ticketing/tickets/me");
  console.log(`SUMMARY purchase key=${data.key} user=${data.passenger.userId} wallet_tickets=${tickets.length}`);
  if (!data.distinct) {
    check(tickets, { "wallet holds exactly one ticket": (t) => t.length === 1 });
  }
}

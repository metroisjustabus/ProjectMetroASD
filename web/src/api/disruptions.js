// Staff disruption operations of the Core (spec 012 and spec 027, FR6-FR8). Writes need a staff
// session and the CSRF token; the Core checks both (AGENTS.md section 6).
import { protectedWrite } from "../auth.js";
import { requestCore, ServiceUnavailableError } from "./core.js";

const tripPath = (tripId) => `/api/trips/${encodeURIComponent(tripId)}`;
const disruptionPath = (id) => `/api/disruptions/${encodeURIComponent(id)}`;

export async function getTripDisruptions(tripId, signal) {
  const history = await requestCore(`${tripPath(tripId)}/disruptions`, { signal });
  if (history?.trip_instance_id !== tripId || !Array.isArray(history.disruptions)) {
    throw new ServiceUnavailableError();
  }
  return history;
}

// type CANCELLATION: first_stop_schedule_id, description.
// type DIVERSION: also destination_line_id and omitted_stop_schedule_ids.
export function createDisruption(tripId, body) {
  return protectedWrite(`${tripPath(tripId)}/disruptions`, body);
}

// Spec 027: total delay in minutes from the planned times; 0 ends the delay.
export function recordDelay(tripId, body) {
  return protectedWrite(`${tripPath(tripId)}/delays`, body);
}

// outcome AWAITING_RESUME (the trip can still restart) or KEEP_OUTCOME (final).
export function resolveDisruption(id, outcome) {
  return protectedWrite(`${disruptionPath(id)}/resolve`, { outcome });
}

export function resumeDisruption(id, body) {
  return protectedWrite(`${disruptionPath(id)}/resume`, body);
}

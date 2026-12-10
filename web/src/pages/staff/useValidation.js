import { useRef, useState } from "react";
import { getSession } from "../../auth.js";
import { validateTicket, ServiceUnavailableError } from "../../api/ticketing.js";

export const PENDING_VALIDATIONS_KEY = "metro.pendingValidations";
const memory = new Map();
export const isTicketId = (value) => /^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$/i.test(value);

function readAttempt(payload) {
  try {
    const map = JSON.parse(sessionStorage.getItem(PENDING_VALIDATIONS_KEY) || "{}");
    return map[payload] || memory.get(payload);
  } catch {
    return memory.get(payload);
  }
}
function saveAttempt(payload, key) {
  if (key) memory.set(payload, key);
  else memory.delete(payload);
  try {
    const map = JSON.parse(sessionStorage.getItem(PENDING_VALIDATIONS_KEY) || "{}");
    if (key) map[payload] = key;
    else delete map[payload];
    sessionStorage.setItem(PENDING_VALIDATIONS_KEY, JSON.stringify(map));
  } catch {
    // NFR3: keep the pending attempt in memory if storage is unavailable.
  }
}

export function validationLabel(result) {
  if (result?.status === "ACCEPTED") return "Valid";
  if (result?.status === "DUPLICATE") return "Already validated (duplicate)";
  if (result?.status === "REJECTED" && result.reason === "EXPIRED") return "Expired";
  if (result?.status === "REJECTED" && result.reason === "NO_JOURNEYS_LEFT") return "No journeys left";
  return null;
}

export function useValidation() {
  const busy = useRef(false);
  const [pending, setPending] = useState(false);
  const [result, setResult] = useState(null);
  const [error, setError] = useState(null);

  async function confirm(ticketId, tripId) {
    const session = getSession();
    if (busy.current || session?.role !== "STAFF" || !isTicketId(ticketId) || !tripId) return;
    ticketId = ticketId.toLowerCase();
    const payload = JSON.stringify([session.userId, ticketId, tripId]);
    const key = readAttempt(payload) || crypto.randomUUID();
    // FR13/NFR3: persist before sending and keep ambiguous requests until resolved.
    saveAttempt(payload, key);
    busy.current = true;
    setPending(true);
    setError(null);
    setResult(null);
    try {
      const reply = await validateTicket(ticketId, tripId, key);
      if (!validationLabel(reply) || reply.ticket_id !== ticketId || reply.trip_instance_id !== tripId ||
        typeof reply.trip_full !== "boolean" || !(reply.remaining_journeys === null || Number.isInteger(reply.remaining_journeys))) {
        throw new ServiceUnavailableError();
      }
      saveAttempt(payload, null);
      setResult(reply);
      return reply;
    } catch (err) {
      if ([400, 404, 409, 422].includes(err.status)) saveAttempt(payload, null);
      setError(err);
    } finally {
      busy.current = false;
      setPending(false);
    }
  }
  function clear() {
    setResult(null);
    setError(null);
  }
  return { confirm, pending, result, error, clear };
}

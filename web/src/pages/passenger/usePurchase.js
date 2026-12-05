import { useCallback, useRef, useState } from "react";
import { purchaseTicket } from "../../api/ticketing.js";
import { getSession } from "../../auth.js";

export const PENDING_PURCHASE_KEY = "metro.pendingPurchase";

function newKey() {
  return crypto.randomUUID();
}

// The pending attempt lives in sessionStorage, not only in the component, so leaving the store
// and coming back (or reloading the tab) after an error retries with the same key: if Ticketing
// had already registered the first request, no second ticket is created (NFR3, PR #53 review).
// It is kept per user, so another passenger on the same tab never reuses it.
function loadAttempt() {
  try {
    const saved = JSON.parse(window.sessionStorage.getItem(PENDING_PURCHASE_KEY));
    const userId = getSession()?.userId;
    if (saved && saved.userId === userId && saved.typeId && saved.key) return saved;
  } catch {
    // no storage or invalid content: start without a pending attempt
  }
  return null;
}

function saveAttempt(attempt) {
  try {
    if (attempt) window.sessionStorage.setItem(PENDING_PURCHASE_KEY, JSON.stringify(attempt));
    else window.sessionStorage.removeItem(PENDING_PURCHASE_KEY);
  } catch {
    // storage unavailable: the attempt is still kept in memory for this page
  }
}

// usePurchase keeps one Idempotency-Key per purchase attempt (WS-03, NFR3): retrying the same
// ticket type reuses the key, also after leaving the store, so a retry after a timeout cannot buy
// twice; the key is cleared after a success. While a request is in flight further calls are
// ignored (double click).
export function usePurchase() {
  const attempt = useRef(undefined); // { userId, typeId, key }; undefined = not loaded yet
  const inFlight = useRef(false);
  const [pendingTypeId, setPendingTypeId] = useState(null);
  const [error, setError] = useState(null);
  const [ticket, setTicket] = useState(null);

  const buy = useCallback(async (typeId) => {
    if (inFlight.current) return null;
    if (attempt.current === undefined) attempt.current = loadAttempt();
    const userId = getSession()?.userId ?? null;
    if (!attempt.current || attempt.current.typeId !== typeId || attempt.current.userId !== userId) {
      attempt.current = { userId, typeId, key: newKey() };
      saveAttempt(attempt.current);
    }
    inFlight.current = true;
    setPendingTypeId(typeId);
    setError(null);
    try {
      const bought = await purchaseTicket(typeId, attempt.current.key);
      attempt.current = null;
      saveAttempt(null);
      setTicket(bought);
      return bought;
    } catch (err) {
      setError(err);
      return null;
    } finally {
      inFlight.current = false;
      setPendingTypeId(null);
    }
  }, []);

  return { buy, pendingTypeId, error, ticket };
}

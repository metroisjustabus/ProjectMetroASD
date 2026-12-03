import { useCallback, useRef, useState } from "react";
import { purchaseTicket } from "../../api/ticketing.js";

function newKey() {
  return crypto.randomUUID();
}

// usePurchase keeps one Idempotency-Key per purchase attempt (WS-03, NFR3): retrying the same
// ticket type reuses the key, so a retry after a timeout cannot buy twice; the key is cleared
// after a success. While a request is in flight further calls are ignored (double click).
export function usePurchase() {
  const attempt = useRef(null); // { typeId, key }
  const inFlight = useRef(false);
  const [pendingTypeId, setPendingTypeId] = useState(null);
  const [error, setError] = useState(null);
  const [ticket, setTicket] = useState(null);

  const buy = useCallback(async (typeId) => {
    if (inFlight.current) return null;
    if (!attempt.current || attempt.current.typeId !== typeId) {
      attempt.current = { typeId, key: newKey() };
    }
    inFlight.current = true;
    setPendingTypeId(typeId);
    setError(null);
    try {
      const bought = await purchaseTicket(typeId, attempt.current.key);
      attempt.current = null;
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

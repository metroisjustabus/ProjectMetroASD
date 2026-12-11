import { useEffect, useState } from "react";
import { listTicketTypes, ServiceUnavailableError } from "../../api/ticketing.js";
import { isPassenger } from "../../auth.js";
import TicketingUnavailable from "../../components/TicketingUnavailable.jsx";
import { formatEuros, formatJourneys, formatTicketConditions, formatTicketName, formatValidity } from "../../format.js";
import { usePurchase } from "./usePurchase.js";

// Ticket store (FR10): lists ticket types and buys one with an idempotent request (WS-02, WS-03).
export default function TicketStore({ onBought, selectedTypeId = "" }) {
  const [types, setTypes] = useState(null);
  const [unavailable, setUnavailable] = useState(false);
  const { buy, pendingTypeId, error, ticket } = usePurchase();
  const canBuy = isPassenger();

  const [reload, setReload] = useState(0);

  // State is only set in the request callbacks (no synchronous setState in the effect).
  useEffect(() => {
    let active = true;
    listTicketTypes().then(
      (data) => {
        if (!active) return;
        setTypes(data);
        setUnavailable(false);
      },
      () => active && setUnavailable(true),
    );
    return () => {
      active = false;
    };
  }, [reload]);

  const retry = () => setReload((n) => n + 1);

  if (unavailable) return <TicketingUnavailable onRetry={retry} />;
  if (types === null) return <p aria-busy="true">Loading tickets…</p>;

  return (
    <section aria-labelledby="store-title">
      <h2 id="store-title">Tickets</h2>
      {!canBuy && <p className="notice">Sign in as a passenger to buy tickets.</p>}
      {selectedTypeId && !types.some((type) => type.id === selectedTypeId) && (
        <p role="status" className="notice">Your selected ticket is no longer available. Choose another ticket.</p>
      )}
      {error instanceof ServiceUnavailableError && (
        <p role="alert" className="notice">
          Tickets are temporarily unavailable. You can try again without paying twice.
        </p>
      )}
      {error && !(error instanceof ServiceUnavailableError) && (
        <p role="alert" className="notice">
          We couldn't buy the ticket ({error.message}).
        </p>
      )}
      {ticket && (
        <p role="status" className="notice ok">
          Ticket purchased: {formatTicketName(ticket.ticket_type_name)}.{" "}
          {onBought && (
            <button type="button" className="link" onClick={onBought}>
              View in wallet
            </button>
          )}
        </p>
      )}
      <ul className="cards">
        {types.map((t) => (
          <li key={t.id} className={`card tk${t.id === selectedTypeId ? " ticket-selected" : ""}`}>
            {/* Spec 017 (SH-07): ticket card from design/index.html. */}
            <div className="top">
              <h3>{formatTicketName(t.name)}</h3>
              {t.id === selectedTypeId && <p className="ticket-selected-label">Selected ticket</p>}
              <p className="price">{formatEuros(t.price_cents)}</p>
            </div>
            <div className="bot">
              <dl>
                <dt>Valid for</dt>
                <dd>{formatValidity(t.validity_hours)}</dd>
                <dt>Journeys</dt>
                <dd>{formatJourneys(t.max_journeys)}</dd>
              </dl>
              {t.conditions && <p className="muted">{formatTicketConditions(t.conditions)}</p>}
              <button
                type="button"
                className="btn k"
                disabled={!canBuy || pendingTypeId !== null}
                onClick={() => buy(t.id)}
              >
                {pendingTypeId === t.id ? "Buying…" : "Buy ticket"}
              </button>
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}

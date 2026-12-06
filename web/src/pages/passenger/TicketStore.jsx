import { useEffect, useState } from "react";
import { listTicketTypes, ServiceUnavailableError } from "../../api/ticketing.js";
import { isPassenger } from "../../auth.js";
import TicketingUnavailable from "../../components/TicketingUnavailable.jsx";
import { formatEuros, formatJourneys, formatValidity } from "../../format.js";
import { usePurchase } from "./usePurchase.js";

// Ticket store (FR10): lists ticket types and buys one with an idempotent request (WS-02, WS-03).
export default function TicketStore({ onBought }) {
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
  if (types === null) return <p aria-busy="true">A carregar bilhetes…</p>;

  return (
    <section aria-labelledby="store-title">
      <h2 id="store-title">Bilhetes</h2>
      {!canBuy && <p className="notice">Inicie sessão como passageiro para comprar bilhetes.</p>}
      {error instanceof ServiceUnavailableError && (
        <p role="alert" className="notice">
          Bilhetes temporariamente indisponíveis. Pode tentar de novo: não paga duas vezes.
        </p>
      )}
      {error && !(error instanceof ServiceUnavailableError) && (
        <p role="alert" className="notice">
          Não foi possível comprar o bilhete ({error.message}).
        </p>
      )}
      {ticket && (
        <p role="status" className="notice ok">
          Bilhete comprado: {ticket.ticket_type_name}.{" "}
          {onBought && (
            <button type="button" className="link" onClick={onBought}>
              Ver na carteira
            </button>
          )}
        </p>
      )}
      <ul className="cards">
        {types.map((t) => (
          <li key={t.id} className="card">
            <h3>{t.name}</h3>
            <p className="price">{formatEuros(t.price_cents)}</p>
            <dl>
              <dt>Validade</dt>
              <dd>{formatValidity(t.validity_hours)}</dd>
              <dt>Viagens</dt>
              <dd>{formatJourneys(t.max_journeys)}</dd>
            </dl>
            {t.conditions && <p className="muted">{t.conditions}</p>}
            <button
              type="button"
              disabled={!canBuy || pendingTypeId !== null}
              onClick={() => buy(t.id)}
            >
              {pendingTypeId === t.id ? "A comprar…" : "Comprar"}
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}

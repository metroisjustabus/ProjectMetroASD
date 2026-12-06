import { useEffect, useState } from "react";
import { listMyTickets } from "../../api/ticketing.js";
import { isPassenger } from "../../auth.js";
import TicketingUnavailable from "../../components/TicketingUnavailable.jsx";
import { formatJourneys, formatLisbon, formatRemaining } from "../../format.js";

function TicketList({ title, tickets }) {
  return (
    <section aria-label={title}>
      <h3>
        {title} ({tickets.length})
      </h3>
      {tickets.length === 0 ? (
        <p className="muted">Nenhum bilhete.</p>
      ) : (
        <ul className="cards">
          {tickets.map((t) => (
            <li key={t.id} className={`card ${t.status === "EXPIRED" ? "expired" : ""}`}>
              <h4>{t.ticket_type_name}</h4>
              <dl>
                <dt>Comprado</dt>
                <dd>{formatLisbon(t.purchase_timestamp)}</dd>
                <dt>Válido até</dt>
                <dd>{formatLisbon(t.valid_until)}</dd>
                <dt>Tempo restante</dt>
                <dd>{formatRemaining(t.remaining_seconds)}</dd>
                <dt>Viagens restantes</dt>
                <dd>{formatJourneys(t.remaining_journeys)}</dd>
              </dl>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

// Passenger wallet (FR11): own tickets split into Ativos / Expirados, times in Europe/Lisbon (WS-04).
export default function TicketWallet() {
  const [tickets, setTickets] = useState(null);
  const [unavailable, setUnavailable] = useState(false);
  const loggedIn = isPassenger();

  const [reload, setReload] = useState(0);

  // State is only set in the request callbacks (no synchronous setState in the effect).
  useEffect(() => {
    if (!loggedIn) return undefined;
    let active = true;
    listMyTickets().then(
      (data) => {
        if (!active) return;
        setTickets(data);
        setUnavailable(false);
      },
      () => active && setUnavailable(true),
    );
    return () => {
      active = false;
    };
  }, [loggedIn, reload]);

  const retry = () => setReload((n) => n + 1);

  if (!loggedIn) return <p className="notice">Inicie sessão como passageiro para ver os seus bilhetes.</p>;
  if (unavailable) return <TicketingUnavailable onRetry={retry} />;
  if (tickets === null) return <p aria-busy="true">A carregar a carteira…</p>;

  const active = tickets.filter((t) => t.status === "ACTIVE");
  const expired = tickets.filter((t) => t.status !== "ACTIVE");
  return (
    <section aria-labelledby="wallet-title">
      <h2 id="wallet-title">A minha carteira</h2>
      <TicketList title="Ativos" tickets={active} />
      <TicketList title="Expirados" tickets={expired} />
    </section>
  );
}

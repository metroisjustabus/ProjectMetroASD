import { useEffect, useState } from "react";
import { QRCodeSVG } from "qrcode.react";
import { listMyTickets } from "../../api/ticketing.js";
import { isPassenger } from "../../auth.js";
import TicketingUnavailable from "../../components/TicketingUnavailable.jsx";
import { formatJourneys, formatLisbon, formatRemaining, formatTicketName } from "../../format.js";

const TICKET_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function TicketIdentifier({ id }) {
  if (typeof id !== "string" || !TICKET_ID.test(id)) {
    return <p className="muted">Ticket ID unavailable.</p>;
  }
  // FR11/FR13, AM-04: the QR encodes only the ticket identifier, never credentials or validity.
  return (
    <div className="ticket-qr">
      <QRCodeSVG value={id} size={160} marginSize={4} fgColor="#191428"
        title={`QR code for ticket ${id}`} />
      <div>
        <strong>Ticket ID</strong>
        <p className="ticket-id num">{id}</p>
      </div>
    </div>
  );
}

function TicketList({ title, tickets }) {
  return (
    <section aria-label={title}>
      <h3>
        {title} ({tickets.length})
      </h3>
      {tickets.length === 0 ? (
        <p className="muted">No tickets.</p>
      ) : (
        <ul className="cards">
          {tickets.map((t) => (
            <li key={t.id} className={`card ${t.status === "EXPIRED" ? "expired" : ""}`}>
              <h4>{formatTicketName(t.ticket_type_name)}</h4>
              <dl>
                <dt>Purchased</dt>
                <dd>{formatLisbon(t.purchase_timestamp)}</dd>
                <dt>Valid until</dt>
                <dd>{formatLisbon(t.valid_until)}</dd>
                <dt>Time remaining</dt>
                <dd>{formatRemaining(t.remaining_seconds)}</dd>
                <dt>Journeys left</dt>
                <dd>{formatJourneys(t.remaining_journeys)}</dd>
              </dl>
              <TicketIdentifier id={t.id} />
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

// Passenger wallet (FR11): active and expired tickets, with times in Europe/Lisbon (WS-04).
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

  if (!loggedIn) return <p className="notice">Sign in as a passenger to view your tickets.</p>;
  if (unavailable) return <TicketingUnavailable onRetry={retry} />;
  if (tickets === null) return <p aria-busy="true">Loading your wallet…</p>;

  const active = tickets.filter((t) => t.status === "ACTIVE");
  const expired = tickets.filter((t) => t.status !== "ACTIVE");
  return (
    <section aria-labelledby="wallet-title">
      <h2 id="wallet-title">My wallet</h2>
      <TicketList title="Active" tickets={active} />
      <TicketList title="Expired" tickets={expired} />
    </section>
  );
}

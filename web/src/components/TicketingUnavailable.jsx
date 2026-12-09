// Shown instead of the ticket pages when the Ticketing service does not answer (NFR1, WS-05).
export default function TicketingUnavailable({ onRetry }) {
  return (
    <div role="alert" className="notice">
      <p>
        <strong>Tickets are temporarily unavailable.</strong>
      </p>
      {onRetry && (
        <button type="button" onClick={onRetry}>
          Try again
        </button>
      )}
    </div>
  );
}

// Shown instead of the ticket pages when the Ticketing service does not answer (NFR1, WS-05).
export default function TicketingUnavailable({ onRetry }) {
  return (
    <div role="alert" className="notice">
      <p>
        <strong>Bilhetes temporariamente indisponíveis.</strong> O resto da aplicação continua a
        funcionar.
      </p>
      {onRetry && (
        <button type="button" onClick={onRetry}>
          Tentar de novo
        </button>
      )}
    </div>
  );
}

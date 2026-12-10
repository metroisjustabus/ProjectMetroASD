// Shown instead of the notifications list when the Notification service does not answer (NFR1).
export default function NotificationUnavailable({ onRetry }) {
  return (
    <div role="alert" className="notif-notice">
      <p>
        <strong>Notifications are temporarily unavailable.</strong> The rest of the app keeps
        working.
      </p>
      {onRetry && (
        <button type="button" className="notif-btn" onClick={onRetry}>
          Try again
        </button>
      )}
    </div>
  );
}

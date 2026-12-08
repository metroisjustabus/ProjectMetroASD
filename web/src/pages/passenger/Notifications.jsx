import { useEffect, useState } from "react";
import { ApiError, listMyNotifications } from "../../api/notification.js";
import { getToken, isPassenger } from "../../auth.js";
import NotificationUnavailable from "../../components/NotificationUnavailable.jsx";
import "./Notifications.css";

// Label and state colour per notification type (spec 015 WN-03, WN-06). The label is always shown
// as text; the colour only supports it (AGENTS.md §9.6). English, as MI-09 (WN-02).
const TYPES = {
  DELAY: { label: "Delay", tone: "warn" },
  CANCELLATION: { label: "Cancellation", tone: "bad" },
  DIVERSION: { label: "Diversion", tone: "warn" },
  RESOLVED: { label: "Resolved", tone: "ok" },
};
const UNKNOWN_TYPE = { label: "Notice", tone: "neutral" };

const LOGIN_MESSAGE = "Log in as a passenger to see your notifications.";

// UTC timestamps shown in Europe/Lisbon (MI-09) as DD/MM/YYYY, HH:MM. Kept here because the shared
// format.js formats in pt-PT for the ticket pages.
const lisbon = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Europe/Lisbon",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});

// An invalid or missing date must not crash the page: Intl throws a RangeError for an invalid Date,
// and an error during render would unmount the whole app (NFR1). Show the raw value or a dash.
function formatNotificationDate(iso) {
  const date = new Date(iso);
  if (!iso || Number.isNaN(date.getTime())) return iso ? String(iso) : "—";
  return lisbon.format(date);
}

function NotificationItem({ notification }) {
  const type = TYPES[notification.type] ?? UNKNOWN_TYPE;
  return (
    <li className="notif-card">
      <span className={`notif-type notif-type--${type.tone}`}>{type.label}</span>
      <h3>{notification.title}</h3>
      <p>{notification.message}</p>
      <time dateTime={notification.created_at}>{formatNotificationDate(notification.created_at)}</time>
    </li>
  );
}

// Passenger notifications (FR20, issue #62): only the caller's own, filtered by the server from the
// JWT (AGENTS.md §6). FR9 (ticket notifications) waits for IN-01.
export default function Notifications() {
  const [notifications, setNotifications] = useState(null);
  const [failure, setFailure] = useState(null); // "unavailable" | "login" | null
  const [reload, setReload] = useState(0);
  const token = getToken();
  const loggedIn = isPassenger();

  // State is only set in the request callbacks (no synchronous setState in the effect).
  useEffect(() => {
    if (!loggedIn) return undefined;
    let active = true;
    listMyNotifications().then(
      (data) => {
        if (!active) return;
        setNotifications(Array.isArray(data) ? data : []);
        setFailure(null);
      },
      (err) => {
        if (!active) return;
        const expired = err instanceof ApiError && (err.status === 401 || err.status === 403);
        setFailure(expired ? "login" : "unavailable");
      },
    );
    return () => {
      active = false;
    };
    // The token is a dependency so that logging in again after a 401/403 reloads the list.
  }, [loggedIn, token, reload]);

  const refresh = () => setReload((n) => n + 1);

  let body;
  if (!loggedIn) {
    body = <p className="notif-notice">{LOGIN_MESSAGE}</p>;
  } else if (failure === "login") {
    body = (
      <div className="notif-notice">
        <p>{LOGIN_MESSAGE}</p>
        <button type="button" className="notif-btn" onClick={refresh}>
          Try again
        </button>
      </div>
    );
  } else if (failure === "unavailable") {
    body = <NotificationUnavailable onRetry={refresh} />;
  } else if (notifications === null) {
    body = <p aria-busy="true">Loading notifications…</p>;
  } else if (notifications.length === 0) {
    body = <p className="notif-empty">You have no notifications yet.</p>;
  } else {
    body = (
      <ul className="notif-list">
        {notifications.map((n) => (
          <NotificationItem key={n.id} notification={n} />
        ))}
      </ul>
    );
  }

  return (
    <section className="notifications" aria-labelledby="notif-title">
      <header className="notif-header">
        <h2 id="notif-title">Notifications</h2>
        {loggedIn && failure !== "login" && (
          <button type="button" className="notif-btn notif-btn--main" onClick={refresh}>
            Refresh
          </button>
        )}
      </header>
      {body}
    </section>
  );
}

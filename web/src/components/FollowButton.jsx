// Spec 029 (NP-05, FR18): "Follow" a line or a trip from the page that shows it. Only passengers
// see it; Notification failing hides nothing else on the page (NFR1).
import { useEffect, useState, useSyncExternalStore } from "react";
import { getSession, subscribeSession } from "../auth.js";
import { follow, listSubscriptions, unfollow } from "../api/notification.js";

export default function FollowButton({ targetType, targetId, label }) {
  const session = useSyncExternalStore(subscribeSession, getSession);
  const passenger = session?.role === "PASSENGER";
  const key = passenger && targetId ? `${session.userId}|${targetType}|${targetId}` : "";
  const [state, setState] = useState({ key: "" });

  useEffect(() => {
    if (!key) return undefined;
    const controller = new AbortController();
    listSubscriptions(controller.signal).then(
      (list) => setState({
        key, status: "ready",
        subscription: list.find((s) => s.target_type === targetType && s.target_id === targetId.toLowerCase()) ?? null,
      }),
      () => !controller.signal.aborted && setState({ key, status: "unavailable" }),
    );
    return () => controller.abort();
  }, [key, targetType, targetId]);

  if (!key) return null;
  const current = state.key === key ? state : { status: "loading" };

  async function toggle() {
    setState({ ...current, key, busy: true });
    try {
      if (current.subscription) {
        await unfollow(current.subscription.id);
        setState({ key, status: "ready", subscription: null });
      } else {
        setState({ key, status: "ready", subscription: await follow(targetType, targetId) });
      }
    } catch {
      setState({ ...current, key, busy: false, failed: true });
    }
  }

  if (current.status === "unavailable") {
    return <span className="follow-note" role="status">Alerts unavailable</span>;
  }
  const following = Boolean(current.subscription);
  return (
    <span className="follow">
      <button
        type="button"
        className={following ? "btn o follow-btn" : "btn y follow-btn"}
        aria-pressed={following}
        disabled={current.status === "loading" || current.busy}
        onClick={toggle}
      >
        {following ? `Following ${label} ✓` : `Follow ${label}`}
      </button>
      {current.failed && <span className="follow-note" role="alert">Could not save. Try again.</span>}
    </span>
  );
}

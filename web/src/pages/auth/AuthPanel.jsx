import { useEffect, useState } from "react";
import { signIn, signOut, signUp } from "../../auth.js";
import "./authentication.css";

const authErrors = {
  invalid_credentials: "The email address or password is incorrect.",
  invalid_registration: "Check the email address and password requirements.",
  invalid_csrf: "The form's security token has expired. Please try again.",
  rate_limited: "Too many attempts. Please try again later.",
};

// Spec 017 (SH-03, FR1): the Core only accepts sign-in from its HTTPS origin, so over plain HTTP
// every write fails the origin check with invalid_csrf. Say what to do instead.
function insecurePage() {
  return typeof window !== "undefined" && window.location.protocol === "http:";
}

function httpsAddress() {
  return `https://${window.location.hostname}:8443${window.location.pathname}${window.location.search}`;
}

const HTTPS_REQUIRED = "Sign-in needs the secure (HTTPS) address of this site.";

function messageFor(error) {
  if (error.code === "invalid_csrf" && insecurePage()) return HTTPS_REQUIRED;
  return authErrors[error.code] ?? "We couldn't complete the request. Please try again.";
}

// Spec 038 (LA-01): after a failed sign-in, say how many attempts are left before the block.
function attemptsText(left) {
  if (typeof left !== "number" || left <= 0) return "";
  return ` ${left} ${left === 1 ? "attempt" : "attempts"} left before sign-in is blocked for up to 15 minutes.`;
}

// Spec 038 (LA-03, LA-04): when sign-in is blocked, the Core says for how many seconds.
function blockSeconds(error) {
  const seconds = error?.details?.retry_after_seconds;
  return Number.isInteger(seconds) && seconds > 0 ? seconds : 0;
}

function formatWait(ms) {
  const total = Math.max(0, Math.ceil(ms / 1000));
  return `${String(Math.floor(total / 60)).padStart(2, "0")}:${String(total % 60).padStart(2, "0")}`;
}

// Spec 038 (LA-04): a visible countdown while sign-in is blocked; it calls onEnd at zero.
function BlockedCountdown({ until, onEnd }) {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);
  useEffect(() => {
    if (now >= until) onEnd();
  }, [now, until, onEnd]);
  const left = formatWait(until - now);
  return (
    <p role="alert">
      Sign-in is blocked after too many attempts. Try again in{" "}
      <time dateTime={`PT${Math.max(0, Math.ceil((until - now) / 1000))}S`} className="num">{left}</time>.
    </p>
  );
}

function HttpsNotice() {
  if (!insecurePage()) return null;
  return (
    <p className="notice">
      {HTTPS_REQUIRED} Open <a href={httpsAddress()}>{httpsAddress()}</a> to sign in.
    </p>
  );
}

export default function AuthPanel({ session, onSignedIn, returnTo, passengerOnly }) {
  const [mode, setMode] = useState("login");
  const [submitting, setSubmitting] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  // Spec 038: the sign-in block, per email address, shown until it ends.
  const [blocked, setBlocked] = useState(null);

  async function submit(event) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    const credentials = { email: data.get("email"), password: data.get("password") };
    setError("");
    setNotice("");
    setSubmitting(true);
    try {
      if (mode === "signup") {
        await signUp(credentials);
        form.reset();
        setMode("login");
        setNotice("If the email address was available, your account has been created. You can now sign in.");
      } else {
        const profile = await signIn(credentials);
        onSignedIn?.(profile);
      }
    } catch (error) {
      const seconds = blockSeconds(error);
      if (seconds) {
        setBlocked({ email: credentials.email, until: Date.now() + seconds * 1000 });
        setError(error.code === "rate_limited" ? "" : messageFor(error));
      } else {
        setError(messageFor(error) + (error.code === "invalid_credentials" ? attemptsText(error.details?.attempts_left) : ""));
      }
    } finally {
      setSubmitting(false);
    }
  }

  async function logout() {
    setError("");
    setSubmitting(true);
    try {
      await signOut();
      setMode("login");
    } catch (error) {
      setError(messageFor(error));
    } finally {
      setSubmitting(false);
    }
  }

  if (session === undefined) return <p role="status">Checking your session…</p>;
  if (session) {
    return (
      <section className="account-page" aria-labelledby="account-title">
        <div className="account-intro">
          <h1 id="account-title">Your account</h1>
        </div>
        <div className="account-panel">
          <p>Signed in as {session.role === "STAFF" ? "a staff member" : "a passenger"}.</p>
          {passengerOnly && <p role="alert">Sign in with a passenger account to access tickets.</p>}
          <button type="button" disabled={submitting} onClick={logout}>{submitting ? "Signing out…" : "Sign out"}</button>
          {error && <p role="alert">{error}</p>}
        </div>
      </section>
    );
  }

  const signup = mode === "signup";
  function endBlock() {
    setBlocked(null);
    setError("");
    setNotice("You can try signing in again.");
  }
  return (
    <section className="account-page" aria-labelledby="account-title">
      <div className="account-intro">
        <h1 id="account-title">{signup ? "Create a passenger account" : "Sign in"}</h1>
        <p>{signup ? "Buy tickets and keep them in your wallet."
          : returnTo === "tickets" ? "Sign in to continue to tickets."
            : returnTo === "wallet" ? "Sign in to view your tickets."
              : "Passengers and staff can sign in here."}</p>
      </div>
      <div className="account-panel">
        <HttpsNotice />
        <form onSubmit={submit} key={mode}>
          <div className="account-field">
            <label htmlFor="account-email">Email address</label>
            <input id="account-email" name="email" type="email" required autoComplete="username"
              onChange={(event) => { if (blocked && event.target.value !== blocked.email) setBlocked(null); }} />
          </div>
          <div className="account-field">
            <label htmlFor="account-password">Password</label>
            <input id="account-password" name="password" type="password" required
              minLength={signup ? 15 : undefined} autoComplete={signup ? "new-password" : "current-password"}
              aria-describedby={signup ? "password-hint" : undefined} />
            {signup && <p id="password-hint">Use at least 15 characters and no more than 72 bytes.</p>}
          </div>
          <button type="submit" disabled={submitting || Boolean(blocked)}>
            {submitting ? (signup ? "Creating account…" : "Signing in…") : signup ? "Create account" : "Sign in"}
          </button>
        </form>
        {notice && <p role="status">{notice}</p>}
        {error && <p role="alert">{error}</p>}
        {blocked && <BlockedCountdown key={blocked.until} until={blocked.until} onEnd={endBlock} />}
        <button className="account-secondary" type="button" disabled={submitting} onClick={() => {
          setBlocked(null);
          setMode(signup ? "login" : "signup");
          setNotice("");
          setError("");
        }}>
          {signup ? "Back to sign in" : "Create a passenger account"}
        </button>
      </div>
    </section>
  );
}

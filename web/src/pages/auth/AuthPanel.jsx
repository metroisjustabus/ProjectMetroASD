import { useState } from "react";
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
      setError(messageFor(error));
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
            <input id="account-email" name="email" type="email" required autoComplete="username" />
          </div>
          <div className="account-field">
            <label htmlFor="account-password">Password</label>
            <input id="account-password" name="password" type="password" required
              minLength={signup ? 15 : undefined} autoComplete={signup ? "new-password" : "current-password"}
              aria-describedby={signup ? "password-hint" : undefined} />
            {signup && <p id="password-hint">Use at least 15 characters and no more than 72 bytes.</p>}
          </div>
          <button type="submit" disabled={submitting}>
            {submitting ? (signup ? "Creating account…" : "Signing in…") : signup ? "Create account" : "Sign in"}
          </button>
        </form>
        {notice && <p role="status">{notice}</p>}
        {error && <p role="alert">{error}</p>}
        <button className="account-secondary" type="button" disabled={submitting} onClick={() => {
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

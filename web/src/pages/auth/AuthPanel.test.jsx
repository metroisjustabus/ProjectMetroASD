import { fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import App from "../../App.jsx";
import { expireSession } from "../../auth.js";

afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

it("registers, signs in, restores the account after reopening and signs out", async () => {
  const account = { user_id: "passenger-1", role: "PASSENGER" };
  let signedIn = false;
  vi.stubGlobal("fetch", vi.fn(async (path) => {
    switch (path) {
      case "/api/auth/session":
        return signedIn ? Response.json(account) : Response.json({ error: "unauthenticated" }, { status: 401 });
      case "/api/auth/csrf":
        return Response.json({ csrf_token: "valid-token" });
      case "/api/auth/signup":
        return new Response(null, { status: 204 });
      case "/api/auth/login":
        signedIn = true;
        return Response.json(account);
      case "/api/auth/logout":
        signedIn = false;
        return new Response(null, { status: 204 });
      default:
        return Response.json({ status: "ok", message: "hi" });
    }
  }));

  function fillCredentials(form) {
    fireEvent.change(within(form).getByLabelText("Email address"), { target: { value: "passenger@example.test" } });
    fireEvent.change(within(form).getByLabelText(/^Password$/), { target: { value: "local password for tests" } });
  }

  const { unmount } = render(<App />);
  const nav = () => within(screen.getByRole("navigation", { name: "Main" }));
  fireEvent.click(nav().getByRole("button", { name: "Sign in" }));
  fireEvent.click(await screen.findByRole("button", { name: "Create a passenger account" }));
  const signup = screen.getByRole("region", { name: "Create a passenger account" });
  fillCredentials(signup);
  fireEvent.click(within(signup).getByRole("button", { name: "Create account" }));
  expect(await screen.findByRole("status")).toHaveTextContent("your account has been created");
  const login = screen.getByRole("region", { name: "Sign in" });
  fillCredentials(login);
  fireEvent.click(within(login).getByRole("button", { name: "Sign in" }));
  expect(await screen.findByText("Signed in as a passenger.")).toBeVisible();
  expect(window.localStorage.getItem("metro.token")).toBeNull();

  unmount();
  expireSession();
  render(<App />);
  fireEvent.click(await nav().findByRole("button", { name: "Account" }));
  fireEvent.click(screen.getByRole("button", { name: "Sign out" }));
  expect(await screen.findByRole("region", { name: "Sign in" })).toBeVisible();
});

it("explains that sign-in needs HTTPS when the page is served over HTTP (spec 017, SH-03)", async () => {
  vi.stubGlobal("fetch", vi.fn(async (path) => {
    switch (path) {
      case "/api/auth/session":
        return Response.json({ error: "unauthenticated" }, { status: 401 });
      case "/api/auth/csrf":
        return Response.json({ csrf_token: "token" });
      case "/api/auth/login":
        return Response.json({ error: "invalid_csrf" }, { status: 403 });
      default:
        return Response.json({});
    }
  }));
  render(<App />);
  fireEvent.click(within(screen.getByRole("navigation", { name: "Main" })).getByRole("button", { name: "Sign in" }));
  const link = await screen.findByRole("link", { name: /^https:\/\/localhost:8443/ });
  expect(link).toHaveAttribute("href", "https://localhost:8443/sign-in");
  const login = screen.getByRole("region", { name: "Sign in" });
  fireEvent.change(within(login).getByLabelText("Email address"), { target: { value: "a@example.test" } });
  fireEvent.change(within(login).getByLabelText(/^Password$/), { target: { value: "local password for tests" } });
  fireEvent.click(within(login).getByRole("button", { name: "Sign in" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Sign-in needs the secure (HTTPS) address");
});

function stubLogin(loginResponse) {
  vi.stubGlobal("fetch", vi.fn(async (path) => {
    switch (path) {
      case "/api/auth/session":
        return Response.json({ error: "unauthenticated" }, { status: 401 });
      case "/api/auth/csrf":
        return Response.json({ csrf_token: "valid-token" });
      case "/api/auth/login":
        return loginResponse();
      default:
        return Response.json({ status: "ok", message: "hi" });
    }
  }));
}

async function trySignIn(email = "passenger@example.test") {
  const login = await screen.findByRole("region", { name: "Sign in" });
  fireEvent.change(within(login).getByLabelText("Email address"), { target: { value: email } });
  fireEvent.change(within(login).getByLabelText(/^Password$/), { target: { value: "wrong password for tests" } });
  fireEvent.click(within(login).getByRole("button", { name: "Sign in" }));
  return login;
}

it("says how many sign-in attempts are left after a failure (spec 038, LA-01)", async () => {
  stubLogin(() => Response.json({ error: "invalid_credentials", message: "Email or password is incorrect", attempts_left: 3 }, { status: 401 }));
  window.history.replaceState(null, "", "/sign-in");
  render(<App />);
  await trySignIn();
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The email address or password is incorrect. 3 attempts left before sign-in is blocked for up to 15 minutes.");
});

it("shows a countdown and disables sign-in while blocked, then allows it again (spec 038, LA-04)", async () => {
  stubLogin(() => Response.json({ error: "rate_limited", message: "Too many attempts. Try again later.", retry_after_seconds: 2 },
    { status: 429, headers: { "Retry-After": "2" } }));
  window.history.replaceState(null, "", "/sign-in");
  render(<App />);
  const login = await trySignIn();
  const alert = await screen.findByRole("alert");
  expect(alert).toHaveTextContent(/Sign-in is blocked after too many attempts\. Try again in 00:0[12]\./);
  expect(within(login).getByRole("button", { name: "Sign in" })).toBeDisabled();
  expect(await screen.findByText("You can try signing in again.", {}, { timeout: 4000 })).toBeVisible();
  expect(within(login).getByRole("button", { name: "Sign in" })).toBeEnabled();
});

it("starts the countdown when the last attempt fails, and another email address is not blocked (spec 038, LA-03)", async () => {
  stubLogin(() => Response.json({ error: "invalid_credentials", message: "Email or password is incorrect", attempts_left: 0, retry_after_seconds: 600 }, { status: 401 }));
  window.history.replaceState(null, "", "/sign-in");
  render(<App />);
  const login = await trySignIn();
  expect(await screen.findByText((_, el) => el?.tagName === "P" && /Try again in (10:00|09:59)\./.test(el.textContent))).toBeVisible();
  expect(screen.getByText("The email address or password is incorrect.")).toBeVisible();
  expect(within(login).getByRole("button", { name: "Sign in" })).toBeDisabled();
  fireEvent.change(within(login).getByLabelText("Email address"), { target: { value: "other@example.test" } });
  expect(within(login).getByRole("button", { name: "Sign in" })).toBeEnabled();
});

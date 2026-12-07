import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "./App.jsx";
import { TOKEN_KEY } from "./auth.js";
import { fakeToken, loginAs } from "./test/helpers.js";

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

describe("App (WS-05, NFR1)", () => {
  it("keeps the rest of the app working when Ticketing is down", async () => {
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    vi.stubGlobal(
      "fetch",
      vi.fn((url) =>
        String(url).startsWith("/ticketing")
          ? Promise.reject(new TypeError("Failed to fetch"))
          : Promise.resolve(new Response(JSON.stringify({ status: "ok", message: "hi" }))),
      ),
    );
    render(<App />);
    fireEvent.click(screen.getByRole("button", { name: "Bilhetes" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Bilhetes temporariamente indisponíveis");
    fireEvent.click(screen.getByRole("button", { name: "Início" }));
    expect(await screen.findByText("hi")).toBeInTheDocument();
  });
});

describe("Staff inspection route (S18-01)", () => {
  const route = "#/staff/inspection";

  function openDirectLink() {
    window.history.replaceState(null, "", route);
  }

  it("offers a direct link to Staff and opens it through navigation", async () => {
    loginAs("STAFF");
    vi.stubGlobal("__BUILD_TIME__", "2026-12-03T00:00:00Z");
    vi.stubGlobal("fetch", vi.fn(async () => new Response('{"status":"ok","message":"hi"}')));
    render(<App />);
    await screen.findByText("hi");
    const link = screen.getByRole("link", { name: "Staff inspection" });
    expect(link).toHaveAttribute("href", route);
    fireEvent.click(link);
    expect(await screen.findByRole("heading", { name: "Staff inspection" })).toBeVisible();
    expect(link).toHaveAttribute("aria-current", "page");
    fireEvent.click(screen.getByRole("button", { name: "Início" }));
    expect(await screen.findByText("hi")).toBeVisible();
  });

  it("opens the direct URL for Staff", () => {
    loginAs("STAFF");
    openDirectLink();
    render(<App />);
    expect(screen.getByRole("heading", { name: "Staff inspection" })).toBeVisible();
  });

  it.each([
    ["PASSENGER", () => loginAs(), /Access denied/],
    ["missing", () => {}, /Sign in/],
    ["expired", () => localStorage.setItem(TOKEN_KEY, fakeToken({ role: "STAFF", exp: 1 })), /Sign in/],
  ])("blocks a %s session without a history request", (_label, setSession, message) => {
    setSession();
    openDirectLink();
    const request = vi.fn();
    vi.stubGlobal("fetch", request);
    render(<App />);
    expect(screen.queryByRole("link", { name: "Staff inspection" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "Staff inspection" })).toBeNull();
    expect(screen.getByRole("alert")).toHaveTextContent(message);
    expect(request).not.toHaveBeenCalled();
  });

  it("closes the protected area and hides its link when Staff access expires", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-12-07T12:00:00Z"));
    localStorage.setItem(TOKEN_KEY, fakeToken({ role: "STAFF", exp: Date.now() / 1000 + 1 }));
    openDirectLink();
    render(<App />);
    expect(screen.getByRole("heading", { name: "Staff inspection" })).toBeVisible();
    act(() => vi.advanceTimersByTime(1000));
    expect(screen.queryByRole("heading", { name: "Staff inspection" })).toBeNull();
    expect(screen.queryByRole("link", { name: "Staff inspection" })).toBeNull();
    expect(screen.getByRole("alert")).toHaveTextContent("Sign in");
  });
});

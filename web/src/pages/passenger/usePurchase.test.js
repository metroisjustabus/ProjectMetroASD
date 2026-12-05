import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../../api/ticketing.js", async (importOriginal) => ({
  ...(await importOriginal()),
  purchaseTicket: vi.fn(),
}));

import { purchaseTicket, ServiceUnavailableError } from "../../api/ticketing.js";
import { usePurchase } from "./usePurchase.js";
import { fakeToken, loginAs } from "../../test/helpers.js";
import { TOKEN_KEY } from "../../auth.js";

beforeEach(() => {
  purchaseTicket.mockReset();
});

describe("usePurchase (WS-03)", () => {
  it("reuses the key when the same attempt is retried and clears it after success", async () => {
    purchaseTicket
      .mockRejectedValueOnce(new ServiceUnavailableError())
      .mockResolvedValueOnce({ id: "ticket-1" })
      .mockResolvedValueOnce({ id: "ticket-2" });
    const { result } = renderHook(() => usePurchase());

    await act(() => result.current.buy("T1"));
    expect(result.current.error).toBeInstanceOf(ServiceUnavailableError);
    await act(() => result.current.buy("T1")); // retry of the same attempt
    expect(result.current.ticket).toEqual({ id: "ticket-1" });
    await act(() => result.current.buy("T1")); // a new purchase

    const keys = purchaseTicket.mock.calls.map((c) => c[1]);
    expect(keys[0]).toBe(keys[1]);
    expect(keys[2]).not.toBe(keys[0]);
  });

  it("uses a new key when the passenger switches ticket type", async () => {
    purchaseTicket.mockRejectedValue(new ServiceUnavailableError());
    const { result } = renderHook(() => usePurchase());
    await act(() => result.current.buy("T1"));
    await act(() => result.current.buy("T2"));
    const keys = purchaseTicket.mock.calls.map((c) => c[1]);
    expect(keys[0]).not.toBe(keys[1]);
  });

  it("ignores a second call while the first is in flight (double click)", async () => {
    let resolve;
    purchaseTicket.mockReturnValue(new Promise((r) => (resolve = r)));
    const { result } = renderHook(() => usePurchase());
    let first;
    act(() => {
      first = result.current.buy("T1");
      result.current.buy("T1");
    });
    expect(purchaseTicket).toHaveBeenCalledTimes(1);
    await act(async () => {
      resolve({ id: "ticket-1" });
      await first;
    });
  });

  // PR #53 review: leaving the store after an error and coming back must keep the same key.
  it("keeps the key of a failed attempt after leaving and reopening the store", async () => {
    loginAs("PASSENGER");
    purchaseTicket.mockRejectedValueOnce(new ServiceUnavailableError()).mockResolvedValueOnce({ id: "ticket-1" });
    const first = renderHook(() => usePurchase());
    await act(() => first.result.current.buy("T1"));
    first.unmount(); // the passenger leaves the store

    const second = renderHook(() => usePurchase());
    await act(() => second.result.current.buy("T1"));
    const keys = purchaseTicket.mock.calls.map((c) => c[1]);
    expect(keys[1]).toBe(keys[0]);
    expect(second.result.current.ticket).toEqual({ id: "ticket-1" });
    expect(window.sessionStorage.getItem("metro.pendingPurchase")).toBeNull(); // cleared after success
  });

  it("does not reuse another passenger's pending key", async () => {
    loginAs("PASSENGER"); // user-a
    purchaseTicket.mockRejectedValue(new ServiceUnavailableError());
    const first = renderHook(() => usePurchase());
    await act(() => first.result.current.buy("T1"));
    first.unmount();

    window.localStorage.setItem(TOKEN_KEY, fakeToken({ sub: "user-b" }));
    const second = renderHook(() => usePurchase());
    await act(() => second.result.current.buy("T1"));
    const keys = purchaseTicket.mock.calls.map((c) => c[1]);
    expect(keys[1]).not.toBe(keys[0]);
  });
});

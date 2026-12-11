import { act, renderHook } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";
import { loginAs } from "../../test/helpers.js";
import { ApiError, ServiceUnavailableError, validateTicket } from "../../api/ticketing.js";
import { useValidation } from "./useValidation.js";

vi.mock("../../api/ticketing.js", async original => ({ ...(await original()), validateTicket: vi.fn() }));
const ticket = "a527e1a5-1672-4c1e-9222-c3f510d9024e";
const reply = { id: "validation", ticket_id: ticket, trip_instance_id: "trip", status: "ACCEPTED", remaining_journeys: 1, trip_full: false };

beforeEach(async () => {
  validateTicket.mockReset();
  await loginAs("STAFF", crypto.randomUUID());
});

it("preserves multiple unresolved attempts across navigation and clears definitive outcomes", async () => {
  validateTicket.mockRejectedValueOnce(new ServiceUnavailableError()).mockRejectedValueOnce(new ServiceUnavailableError()).mockResolvedValue(reply);
  const first = renderHook(useValidation);
  await act(() => first.result.current.confirm(ticket, "trip"));
  await act(() => first.result.current.confirm(ticket, "another"));
  first.unmount();
  const second = renderHook(useValidation);
  await act(() => second.result.current.confirm(ticket, "trip"));
  expect(second.result.current.result).toEqual(reply);
  await act(() => second.result.current.confirm(ticket, "trip"));
  const keys = validateTicket.mock.calls.map(c => c[2]);
  expect(keys[0]).not.toBe(keys[1]);
  expect(keys[0]).toBe(keys[2]);
  expect(keys[0]).not.toBe(keys[3]);
});

it("guards double clicks and starts a new key after a 409 conflict", async () => {
  let fail;
  validateTicket.mockReturnValueOnce(new Promise((_, reject) => { fail = reject; })).mockResolvedValue(reply);
  const { result } = renderHook(useValidation);
  let first;
  act(() => { first = result.current.confirm(ticket, "trip"); result.current.confirm(ticket, "trip"); });
  expect(validateTicket).toHaveBeenCalledTimes(1);
  await act(async () => { fail(new ApiError(409)); await first; });
  await act(() => result.current.confirm(ticket, "trip"));
  expect(validateTicket.mock.calls[0][2]).not.toBe(validateTicket.mock.calls[1][2]);
});

it("scopes pending attempts to Staff accounts", async () => {
  validateTicket.mockRejectedValue(new ServiceUnavailableError());
  const { result } = renderHook(useValidation);
  await act(() => result.current.confirm(ticket, "trip"));
  await loginAs("STAFF", "different-staff");
  await act(() => result.current.confirm(ticket, "trip"));
  await loginAs("PASSENGER");
  await act(() => result.current.confirm(ticket, "trip"));
  expect(validateTicket).toHaveBeenCalledTimes(2);
  expect(validateTicket.mock.calls[0][2]).not.toBe(validateTicket.mock.calls[1][2]);
});

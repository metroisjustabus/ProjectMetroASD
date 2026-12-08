import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { ApiError } from "../../api/ticketing.js";
import StaffAccess from "./StaffAccess.jsx";

it.each([[401, "Sign in"], [403, "Access denied"]])(
  "clears protected results after Ticketing returns %i (S18-07)",
  (status, message) => {
    const handleResult = vi.fn();
    render(
      <StaffAccess session={{ role: "STAFF" }}>
        {(handleAccessError) => (
          <>
            <p>Protected history</p>
            <button type="button" onClick={() => handleResult(handleAccessError(new ApiError(status)))}>
              Receive response
            </button>
          </>
        )}
      </StaffAccess>,
    );

    expect(screen.getByText("Protected history")).toBeVisible();
    fireEvent.click(screen.getByRole("button", { name: "Receive response" }));
    expect(handleResult).toHaveBeenCalledWith(true);
    expect(screen.queryByText("Protected history")).toBeNull();
    expect(screen.getByRole("alert")).toHaveTextContent(message);
  },
);

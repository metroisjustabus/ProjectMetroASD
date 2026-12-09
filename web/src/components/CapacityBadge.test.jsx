import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import CapacityBadge from "./CapacityBadge";

describe("CapacityBadge", () => {
  it("renders Low Occupancy with capacity metrics", () => {
    render(
      <CapacityBadge
        occupancy={{
          tripInstanceId: "trip-1",
          currentOccupancy: 10,
          maxCapacity: 50,
          occupancyPercentage: 20,
          capacityStatus: "LOW",
        }}
      />
    );

    const badge = screen.getByTestId("capacity-badge");
    expect(badge).toHaveAttribute("data-status", "LOW");
    expect(badge).toHaveTextContent("Capacity: Low Occupancy");
    expect(badge).toHaveTextContent("(10/50 · 20%)");
  });

  it("renders Medium Occupancy", () => {
    render(
      <CapacityBadge
        occupancy={{
          tripInstanceId: "trip-1",
          currentOccupancy: 30,
          maxCapacity: 50,
          occupancyPercentage: 60,
          capacityStatus: "MEDIUM",
        }}
      />
    );

    const badge = screen.getByTestId("capacity-badge");
    expect(badge).toHaveAttribute("data-status", "MEDIUM");
    expect(badge).toHaveTextContent("Capacity: Medium Occupancy");
  });

  it("renders Full capacity status", () => {
    render(
      <CapacityBadge
        occupancy={{
          tripInstanceId: "trip-1",
          currentOccupancy: 46,
          maxCapacity: 50,
          occupancyPercentage: 92,
          capacityStatus: "FULL",
        }}
      />
    );

    const badge = screen.getByTestId("capacity-badge");
    expect(badge).toHaveAttribute("data-status", "FULL");
    expect(badge).toHaveClass("capacity-badge", "capacity-badge--full");
    expect(badge).toHaveTextContent("Capacity: Full");
    expect(badge).toHaveTextContent("(46/50 · 92%)");
  });

  it("renders Capacity: Unavailable when status is UNAVAILABLE or occupancy is missing", () => {
    const { rerender } = render(
      <CapacityBadge
        occupancy={{
          tripInstanceId: "trip-1",
          currentOccupancy: null,
          maxCapacity: null,
          occupancyPercentage: null,
          capacityStatus: "UNAVAILABLE",
        }}
      />
    );

    expect(screen.getByTestId("capacity-badge")).toHaveAttribute(
      "data-status",
      "UNAVAILABLE"
    );
    expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
      "Capacity: Unavailable"
    );

    rerender(<CapacityBadge occupancy={null} loading={false} />);
    expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
      "Capacity: Unavailable"
    );
  });

  it("renders checking state while initial occupancy request is in flight", () => {
    render(<CapacityBadge occupancy={null} loading />);
    expect(screen.getByTestId("capacity-badge")).toHaveAttribute(
      "data-status",
      "LOADING"
    );
    expect(screen.getByTestId("capacity-badge")).toHaveTextContent(
      "Capacity: Checking..."
    );
  });

  it("hides the metrics in compact form but keeps the text (spec 022)", () => {
    render(<CapacityBadge compact occupancy={{ capacityStatus: "FULL", currentOccupancy: 75, maxCapacity: 80, occupancyPercentage: 93 }} />);
    const badge = screen.getByTestId("capacity-badge");
    expect(badge).toHaveTextContent("Capacity: Full");
    expect(badge).not.toHaveTextContent("75/80");
    expect(badge).toHaveClass("capacity-badge--compact");
  });
});


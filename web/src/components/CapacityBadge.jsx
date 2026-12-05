const STATUS_META = {
  LOW: {
    label: "Low Occupancy",
    background: "#dcfce7",
    color: "#166534",
    border: "#86efac",
  },
  MEDIUM: {
    label: "Medium Occupancy",
    background: "#fef3c7",
    color: "#92400e",
    border: "#fcd34d",
  },
  FULL: {
    label: "Full",
    background: "#fee2e2",
    color: "#991b1b",
    border: "#fca5a5",
  },
  UNAVAILABLE: {
    label: "Unavailable",
    background: "#f3f4f6",
    color: "#4b5563",
    border: "#d1d5db",
  },
};

/**
 * Displays live trip occupancy status (FR16) and degrades cleanly to
 * "Capacity: Unavailable" when the Ticketing service fails or times out (NFR1, NFR2).
 */
export default function CapacityBadge({ occupancy, loading = false }) {
  if (loading && !occupancy) {
    return (
      <span
        data-testid="capacity-badge"
        data-status="LOADING"
        style={{
          display: "inline-flex",
          alignItems: "center",
          gap: "0.4rem",
          padding: "0.3rem 0.7rem",
          borderRadius: 999,
          fontSize: "0.875rem",
          fontWeight: 600,
          background: "#f3f4f6",
          color: "#4b5563",
          border: "1px solid #d1d5db",
        }}
      >
        Capacity: Checking...
      </span>
    );
  }

  const rawStatus = occupancy?.capacityStatus ?? "UNAVAILABLE";
  const status = Object.hasOwn(STATUS_META, rawStatus)
    ? rawStatus
    : "UNAVAILABLE";
  const meta = STATUS_META[status];

  const hasMetrics =
    status !== "UNAVAILABLE" &&
    typeof occupancy?.currentOccupancy === "number" &&
    typeof occupancy?.maxCapacity === "number" &&
    typeof occupancy?.occupancyPercentage === "number";

  return (
    <span
      data-testid="capacity-badge"
      data-status={status}
      aria-label={`Capacity: ${meta.label}`}
      style={{
        display: "inline-flex",
        alignItems: "center",
        gap: "0.45rem",
        padding: "0.3rem 0.75rem",
        borderRadius: 999,
        fontSize: "0.875rem",
        fontWeight: 600,
        background: meta.background,
        color: meta.color,
        border: `1px solid ${meta.border}`,
      }}
    >
      <span>Capacity: {meta.label}</span>
      {hasMetrics ? (
        <span style={{ fontWeight: 500, fontSize: "0.8rem" }}>
          ({occupancy.currentOccupancy}/{occupancy.maxCapacity} ·{" "}
          {occupancy.occupancyPercentage}%)
        </span>
      ) : null}
    </span>
  );
}

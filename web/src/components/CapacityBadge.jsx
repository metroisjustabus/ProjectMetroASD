const STATUS_META = {
  LOW: {
    label: "Low Occupancy",
    className: "capacity-badge--low",
    segClass: "low",
  },
  MEDIUM: {
    label: "Medium Occupancy",
    className: "capacity-badge--medium",
    segClass: "medium",
  },
  FULL: {
    label: "Full",
    className: "capacity-badge--full",
    segClass: "full",
  },
  UNAVAILABLE: {
    label: "Unavailable",
    className: "capacity-badge--unavailable",
    segClass: "",
  },
};

const SEGMENT_COUNT = 5;

/**
 * Displays live trip occupancy status (FR16) using approved design tokens (AGENTS.md §9.6)
 * and degrades cleanly to "Capacity: Unavailable" when Ticketing fails or times out (NFR1, NFR2).
 */
// compact (spec 030): label and segments only, for the rows of the trip planner.
export default function CapacityBadge({ occupancy, loading = false, compact = false }) {
  if (loading && !occupancy) {
    return (
      <span
        data-testid="capacity-badge"
        data-status="LOADING"
        className={`capacity-badge capacity-badge--loading${compact ? " capacity-badge--compact" : ""}`}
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

  const filledSegments = hasMetrics
    ? Math.max(
        status === "LOW" && occupancy.occupancyPercentage > 0 ? 1 : 0,
        Math.min(
          SEGMENT_COUNT,
          Math.round((occupancy.occupancyPercentage / 100) * SEGMENT_COUNT)
        )
      )
    : 0;

  return (
    <span
      data-testid="capacity-badge"
      data-status={status}
      aria-label={`Capacity: ${meta.label}`}
      className={`capacity-badge ${meta.className}${compact ? " capacity-badge--compact" : ""}`}
    >
      <span>Capacity: {meta.label}</span>
      {hasMetrics ? (
        <>
          <span className="cap-seg" aria-hidden="true">
            {Array.from({ length: SEGMENT_COUNT }, (_, idx) => (
              <i
                key={idx}
                className={idx < filledSegments ? `on ${meta.segClass}` : ""}
              />
            ))}
          </span>
          {!compact && <span className="capacity-metrics num">
            ({occupancy.currentOccupancy}/{occupancy.maxCapacity} ·{" "}
            {occupancy.occupancyPercentage}%)
          </span>}
        </>
      ) : null}
    </span>
  );
}

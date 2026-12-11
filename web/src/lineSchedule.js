// Spec 017 (SH-10): service summary of a line from its dated trips (GET /api/trips).

function minutes(time) {
  const [h, m] = time.split(":").map(Number);
  return h * 60 + m;
}

// First and last outbound departure and the most common interval between them.
export function departureSummary(trips) {
  const times = trips
    .filter((t) => t.direction === "OUTBOUND")
    .map((t) => t.departure_time.slice(0, 5))
    .sort();
  if (!times.length) return null;
  const gaps = new Map();
  for (let i = 1; i < times.length; i++) {
    const gap = minutes(times[i]) - minutes(times[i - 1]);
    if (gap > 0) gaps.set(gap, (gaps.get(gap) ?? 0) + 1);
  }
  const interval = [...gaps].sort((a, b) => b[1] - a[1] || a[0] - b[0])[0]?.[0] ?? null;
  return { first: times[0], last: times[times.length - 1], interval };
}

// FR5, FR7, FR8: one status per line, always as text (colour only reinforces it).
export function lineStatus(line, trips) {
  if (!line.is_active) return { tone: "muted", label: "Under construction", detail: "Not in service yet" };
  if (trips === undefined) return { tone: "muted", label: "Checking…", detail: "" };
  if (trips === null) return { tone: "muted", label: "Status unavailable", detail: "Try again later" };
  if (!trips.length) return { tone: "muted", label: "No service today", detail: "" };
  const count = (status) => trips.filter((t) => t.status === status).length;
  const plural = (n, word) => `${n} trip${n === 1 ? "" : "s"} ${word}`;
  const cancelled = count("CANCELLED");
  const delayed = count("DELAYED");
  const diverted = count("DIVERTED");
  const other = [delayed && plural(delayed, "delayed"), diverted && plural(diverted, "diverted")].filter(Boolean);
  if (cancelled) return { tone: "bad", label: plural(cancelled, "cancelled"), detail: other.join(" · ") };
  if (other.length) return { tone: "warn", label: other[0], detail: other.slice(1).join(" · ") };
  const summary = departureSummary(trips);
  return { tone: "ok", label: "Running", detail: summary?.interval ? `Every ${summary.interval} min` : "" };
}

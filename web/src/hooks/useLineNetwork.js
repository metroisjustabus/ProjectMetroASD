import { useEffect, useState } from "react";
import { listLines, listLineStops } from "../api/network.js";

// Spec 017 (SH-10, SH-11): lines with their ordered stops, read from the public Core API (FR2, IN-02).
// Result: { status: "loading" | "ready" | "error", lines: [{ ...line, stops: [...] }], retry }.
export function useLineNetwork() {
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState({ attempt: -1, status: "loading", lines: [] });

  useEffect(() => {
    const controller = new AbortController();
    (async () => {
      try {
        const lines = await listLines(controller.signal);
        const stops = await Promise.all(lines.map((line) => listLineStops(line.id, controller.signal)));
        const withStops = lines
          .map((line, i) => ({ ...line, stops: [...stops[i]].sort((a, b) => a.sequence_order - b.sequence_order) }))
          .sort((a, b) => a.code.localeCompare(b.code));
        if (!controller.signal.aborted) setState({ attempt, status: "ready", lines: withStops });
      } catch {
        if (!controller.signal.aborted) setState({ attempt, status: "error", lines: [] });
      }
    })();
    return () => controller.abort();
  }, [attempt]);

  const current = state.attempt === attempt ? state : { status: "loading", lines: [] };
  return { ...current, retry: () => setAttempt((n) => n + 1) };
}

// Codes of the other lines that serve each stop, for interchange symbols.
export function linesByStop(lines) {
  const byStop = new Map();
  for (const line of lines) {
    for (const stop of line.stops) {
      if (!byStop.has(stop.id)) byStop.set(stop.id, []);
      if (!byStop.get(stop.id).includes(line.code)) byStop.get(stop.id).push(line.code);
    }
  }
  return byStop;
}

// Spec 026 (PK-04): lines and the stops of every active line, for the stop picker.
import { useEffect, useState } from "react";
import { listLineStops, listLines } from "../../api/network.js";

// Loads the lines and the stops of every active line; returns { status, lines, stopsByLine }.
export default function useNetworkLines() {
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState({ status: "loading", attempt: 0 });
  useEffect(() => {
    const controller = new AbortController();
    (async () => {
      const lines = [...(await listLines(controller.signal))].sort((a, b) => a.code.localeCompare(b.code));
      const active = lines.filter((line) => line.is_active);
      const stops = await Promise.all(active.map((line) => listLineStops(line.id, controller.signal)));
      const stopsByLine = new Map(active.map((line, i) => [line.id, [...stops[i]].sort((a, b) => (a.sequence_order ?? 0) - (b.sequence_order ?? 0))]));
      return { status: "ready", lines, stopsByLine };
    })().then(
      (ready) => !controller.signal.aborted && setState({ ...ready, attempt }),
      () => !controller.signal.aborted && setState({ status: "failed", attempt }),
    );
    return () => controller.abort();
  }, [attempt]);
  const loading = state.attempt !== attempt;
  return { ...(loading ? { status: "loading" } : state), retry: () => setAttempt((n) => n + 1) };
}

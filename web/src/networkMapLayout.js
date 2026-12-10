// Spec 017 (SH-11): schematic layout of the network map. Lines, stop order and names come from the
// Core; only the drawing positions are fixed here, like a printed map.

export const W = 1180;
export const H = 560;
const OFFSET = 12; // distance between parallel lines on a shared section

// City stops placed by hand, as in the design (hospital branch labels alternate so they do not overlap). `label`: where the name goes; `axis`: line direction.
const CITY = {
  STOP_01: { x: 80, y: 90, label: "below", axis: "h" },
  STOP_02: { x: 150, y: 90, label: "above", axis: "h" },
  STOP_03: { x: 220, y: 90, label: "below", axis: "h" },
  STOP_04: { x: 290, y: 90, label: "above", axis: "h" },
  STOP_05: { x: 400, y: 200, label: "hub", axis: "h" },
  STOP_34: { x: 400, y: 290, label: "right", axis: "v" },
  STOP_35: { x: 400, y: 350, label: "right", axis: "v" },
  STOP_36: { x: 400, y: 410, label: "right", axis: "v" },
  STOP_37: { x: 330, y: 480, label: "left", axis: "v" },
  STOP_38: { x: 420, y: 520, label: "below", axis: "h" },
  STOP_39: { x: 520, y: 520, label: "above", axis: "h" },
  STOP_40: { x: 620, y: 520, label: "below", axis: "h" },
  STOP_41: { x: 720, y: 520, label: "above", axis: "h" },
  STOP_42: { x: 820, y: 520, label: "right", axis: "h" },
};
// FR2: permanent schematic positions are tied to the published seed stop codes, not
// the mutable order of the route. Unknown stops are listed without invented geometry.
const CORRIDOR = Array.from({ length: 28 }, (_, i) => i + 6)
  .filter(number => number !== 16)
  .map(number => `STOP_${String(number).padStart(2, "0")}`);

export function schematicPositions(lines) {
  const positions = new Map();
  const step = (900 - 480) / 11;
  for (const line of lines) {
    for (const stop of line.stops) {
      if (CITY[stop.code]) {
        positions.set(stop.id, { ...CITY[stop.code], stop });
        continue;
      }
      const i = CORRIDOR.indexOf(stop.code);
      if (i < 0) continue;
      positions.set(stop.id, i < 12
        ? { x: 480 + i * step, y: 200, label: "slanted", axis: "h", stop }
        : { x: 950, y: 250 + (i - 12) * 20, label: "right", axis: "v", stop });
    }
  }
  return positions;
}

function normal(a, b) {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const l = Math.hypot(dx, dy) || 1;
  return [-dy / l, dx / l];
}

// Shift a polyline sideways by d, keeping corners mitred (as in the design).
function offsetPoints(points, d) {
  if (!d) return points;
  return points.map((p, i) => {
    const a = points[i - 1] ?? p;
    const b = points[i + 1] ?? p;
    let n1 = normal(a, p);
    let n2 = normal(p, b);
    if (i === 0) n1 = n2;
    if (i === points.length - 1) n2 = n1;
    let nx = n1[0] + n2[0];
    let ny = n1[1] + n2[1];
    const l = Math.hypot(nx, ny) || 1;
    nx /= l;
    ny /= l;
    const cos = nx * n1[0] + ny * n1[1] || 1;
    return { x: p.x + (nx * d) / cos, y: p.y + (ny * d) / cos };
  });
}

// Split each line into runs whose segments are shared by the same set of lines, orient each run
// the same way for every line, and give each line its own sideways offset inside the run.
export function lineRuns(lines, positions) {
  const sharing = new Map();
  const key = (a, b) => [a, b].sort().join("|");
  for (const line of lines) {
    line.stops.forEach((stop, i) => {
      const next = line.stops[i + 1];
      if (!next) return;
      const k = key(stop.id, next.id);
      sharing.set(k, [...new Set([...(sharing.get(k) ?? []), line.code])]);
    });
  }
  const runs = [];
  for (const line of lines) {
    let run = null;
    line.stops.forEach((stop, i) => {
      const next = line.stops[i + 1];
      if (!next || !positions.has(stop.id) || !positions.has(next.id)) {
        run = null;
        return;
      }
      const group = sharing.get(key(stop.id, next.id)).join(",");
      if (!run || run.group !== group) {
        run = { line, group, ids: [stop.id] };
        runs.push(run);
      }
      run.ids.push(next.id);
    });
  }
  return runs.map((run) => {
    const group = run.group.split(",").sort();
    const ids = run.ids[0] < run.ids[run.ids.length - 1] ? run.ids : [...run.ids].reverse();
    const d = (group.indexOf(run.line.code) - (group.length - 1) / 2) * OFFSET;
    return { line: run.line, points: offsetPoints(ids.map((id) => positions.get(id)), d) };
  });
}

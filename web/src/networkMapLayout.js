// Spec 017 (SH-11): schematic layout of the network map. Lines, stop order and names come from the
// Core, with fixed drawing positions for the original stops.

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
// the mutable order of the route.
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
  // R1 / FR2: draw new stops in route order, using the existing schematic
  // as anchors. No geographic coordinates are needed. A shared stop gets one
  // marker and every route through it uses that position.
  let branch = 0;
  for (const line of lines) {
    const stops = line.stops;
    const anchored = stops.some(stop => positions.has(stop.id));
    if (!anchored) branch++;
    for (let start = 0; start < stops.length;) {
      if (positions.has(stops[start].id)) {
        start++;
        continue;
      }
      let end = start + 1;
      while (end < stops.length && !positions.has(stops[end].id)) end++;
      const before = positions.get(stops[start - 1]?.id);
      const after = positions.get(stops[end]?.id);
      for (let i = start; i < end; i++) {
        const stop = stops[i];
        if (positions.has(stop.id)) continue;
        const fraction = (i - start + 1) / (end - start + 1);
        let x;
        let y;
        let label = "below";
        if (before && after) {
          x = before.x + fraction * (after.x - before.x);
          y = before.y + fraction * (after.y - before.y);
          // Keep the new label clear of the existing labels along this segment.
          if (Math.abs(after.x - before.x) >= Math.abs(after.y - before.y)) {
            y += 46;
          } else {
            x -= 54;
            label = "left";
          }
        } else if (before || after) {
          const anchor = before ?? after;
          const distance = before ? i - start + 1 : i - end;
          x = anchor.x + (anchor.axis === "h" ? distance * 100 : -54);
          y = anchor.y + (anchor.axis === "v" ? distance * 56 : 46);
        } else {
          x = 80 + i * 150;
          y = H + branch * 85;
        }
        // Adjacent new occurrences or an occupied terminal extension can
        // land close together. Keep their markers distinct.
        while ([...positions.values()].some(p => Math.abs(p.x - x) < 32 && Math.abs(p.y - y) < 32)) {
          y += 54;
        }
        positions.set(stop.id, { x, y, label, axis: "h", stop, added: true });
      }
      start = end;
    }
  }
  return positions;
}

export function schematicViewBox(positions) {
  let left = 0, top = 0, right = W, bottom = H;
  for (const p of positions.values()) {
    if (!p.added) continue;
    // Allow room for the label when an extension goes beyond the original map.
    const labelWidth = Math.max(44, p.stop.name.length * 10);
    left = Math.min(left, p.x - (p.label === "left" ? 24 + labelWidth : labelWidth / 2));
    right = Math.max(right, p.x + labelWidth / 2);
    top = Math.min(top, p.y - 20);
    bottom = Math.max(bottom, p.y + 55);
  }
  return `${left} ${top} ${right - left} ${bottom - top}`;
}

function normal(a, b) {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const l = Math.hypot(dx, dy) || 1;
  return [-dy / l, dx / l];
}

// R2 / FR2: a straight shortcut can cross the marker of a stop removed
// from this route. Bend the segment around that marker so it reads as a bypass.
function bypassStops(ids, positions) {
  const points = [positions.get(ids[0])];
  for (let i = 1; i < ids.length; i++) {
    const a = positions.get(ids[i - 1]);
    const b = positions.get(ids[i]);
    const length = Math.hypot(b.x - a.x, b.y - a.y);
    if (length > 64) {
      const [nx, ny] = normal(a, b);
      const side = nx < 0 || (nx === 0 && ny > 0) ? 1 : -1;
      const bypasses = [];
      for (const p of positions.values()) {
        const along = (p.x - a.x) * ny - (p.y - a.y) * nx;
        const across = (p.x - a.x) * nx + (p.y - a.y) * ny;
        if (along > 28 && along < length - 28 && Math.abs(across) < 14) {
          bypasses.push({ along, x: p.x + 36 * side * nx, y: p.y + 36 * side * ny });
        }
      }
      bypasses.sort((p, q) => p.along - q.along);
      points.push(...bypasses);
    }
    points.push(b);
  }
  return points;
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
    return { line: run.line, points: offsetPoints(bypassStops(ids, positions), d) };
  });
}

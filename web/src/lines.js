// English line names used across the WebApp (design/README.md); the Core seed names are Portuguese.
const LINE_TITLES = { L1: "Blue Line", L2: "Red Line", L3: "Green Line", L4: "Hospital Line" };

export function lineTitle(line) {
  return LINE_TITLES[line?.code] ?? line?.name ?? "";
}

// Line colours come from the design tokens (--L1..--L4), only for lines and symbols.
export function lineColour(code) {
  return /^L[1-4]$/.test(code) ? `var(--${code})` : "var(--k)";
}

export function zoneLabel(zone) {
  const match = /^Z(\d+)$/.exec(zone ?? "");
  return match ? `Zone ${match[1]}` : zone ?? "";
}

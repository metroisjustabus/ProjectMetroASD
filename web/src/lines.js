// English line names used across the WebApp (design/README.md); the Core seed names are Portuguese.
const LINE_TITLES = { L1: "Blue Line", L2: "Red Line", L3: "Green Line", L4: "Hospital Line" };

const SEED_TITLES = { L1: "Linha Azul", L2: "Linha Vermelha", L3: "Linha Verde", L4: "Linha do Hospital" };
export function lineTitle(line) {
  if (line?.name && line.name !== SEED_TITLES[line.code]) return line.name;
  return LINE_TITLES[line?.code] ?? line?.name ?? line?.code ?? "";
}

// Line colours come from the design tokens (--L1..--L4), only for lines and symbols.
export function lineColour(code, color) {
  if (/^#[0-9a-f]{6}$/i.test(color ?? "")) return color;
  return /^L[1-4]$/.test(code) ? `var(--${code})` : "var(--k)";
}

export function zoneLabel(zone) {
  const match = /^Z(\d+)$/.exec(zone ?? "");
  return match ? `Zone ${match[1]}` : zone ?? "";
}

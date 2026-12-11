// Line symbol (design/index.html `.bul`): line colours only on lines and symbols (AGENTS.md 9.6).
export default function LineSymbol({ code, color, small = false }) {
  return <span className={`bul ${code}${small ? " s" : ""}`} style={/^#[0-9a-f]{6}$/i.test(color ?? "") ? { backgroundColor: color } : undefined} aria-hidden="true">{code}</span>;
}

// Line symbol (design/index.html `.bul`): line colours only on lines and symbols (AGENTS.md 9.6).
export default function LineSymbol({ code, small = false }) {
  return <span className={`bul ${code}${small ? " s" : ""}`} aria-hidden="true">{code}</span>;
}

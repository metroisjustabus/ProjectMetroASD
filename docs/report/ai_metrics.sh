#!/usr/bin/env bash
# Spec 007 (MX-01..MX-03): reproducible extraction of AI-usage metrics from docs/AI_LOGS.md.
# Reads the summary table, checks every referenced commit (git) and PR (gh), collects CI runs
# (gh) and writes two Markdown files next to this script:
#   ai-log-gaps.md      entries with missing fields or evidence that does not exist (MX-01)
#   ai-metrics-data.md  counts, autonomy and human minutes per member / phase / tool, CI (MX-03)
# Only bash, awk, git and gh (no new language, AGENTS.md section 2). No value is invented:
# anything that cannot be read is reported as missing.
# Usage: bash docs/report/ai_metrics.sh   (from anywhere inside the repository)
set -euo pipefail

ROOT="$(git rev-parse --show-toplevel)"
LOG="$ROOT/docs/AI_LOGS.md"
OUT="$ROOT/docs/report"
GAPS="$OUT/ai-log-gaps.md"
DATA="$OUT/ai-metrics-data.md"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

# 1. Summary rows -> TSV: id, date, member, phase, task, tool, autonomy, minutes, evidence.
awk -F'|' '
  /^\| \[LOG-[0-9]+\]/ {
    id = $2; gsub(/.*\[|\].*/, "", id)
    out = id
    for (i = 3; i <= 10; i++) { f = $i; gsub(/^ +| +$/, "", f); gsub(/\t/, " ", f); out = out "\t" f }
    print out
  }' "$LOG" | sort -t$'\t' -k1,1 > "$TMP/rows.tsv"

# 2. Evidence checks: commits with git, PRs with gh (when available).
GH_OK=0
if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then GH_OK=1; fi
: > "$TMP/evidence.tsv"
while IFS=$'\t' read -r id _date _member _phase _task _tool _aut _min evidence; do
  for sha in $(printf '%s' "$evidence" | grep -oE '`[0-9a-f]{7,40}`' | tr -d '`' || true); do
    if git -C "$ROOT" cat-file -e "${sha}^{commit}" 2>/dev/null; then st="existe"; else st="NÃO EXISTE no repositório local"; fi
    printf '%s\tcommit %s\t%s\n' "$id" "$sha" "$st" >> "$TMP/evidence.tsv"
  done
  for pr in $(printf '%s' "$evidence" | grep -oE 'PR #[0-9]+' | grep -oE '[0-9]+' || true); do
    if [ "$GH_OK" = 1 ]; then
      st="$(gh pr view "$pr" --json state --jq .state 2>/dev/null || echo "NÃO EXISTE")"
    else
      st="não verificado (gh indisponível)"
    fi
    printf '%s\tPR #%s\t%s\n' "$id" "$pr" "$st" >> "$TMP/evidence.tsv"
  done
done < "$TMP/rows.tsv"

# 3. ai-log-gaps.md (MX-01).
{
  echo "# Lacunas no registo de uso de IA"
  echo
  echo "Gerado por \`bash docs/report/ai_metrics.sh\` a partir de \`docs/AI_LOGS.md\` (spec 007, MX-01)."
  echo "Não editar à mão: corrigir o registo e voltar a correr o script."
  echo
  echo "## Campos por preencher"
  echo
  echo "| Registo | Membro | Campos em falta |"
  echo "|---|---|---|"
  awk -F'\t' '{
    miss = ""
    if ($6 ~ /POR COMPLETAR/ || $6 == "") miss = miss "Ferramenta; "
    if ($7 ~ /POR COMPLETAR/ || $7 == "") miss = miss "Autonomia; "
    if ($8 ~ /POR COMPLETAR/ || $8 == "") miss = miss "Tempo humano; "
    if ($9 ~ /pendente|POR COMPLETAR/ || $9 == "") miss = miss "Evidência; "
    if (miss != "") { sub(/; $/, "", miss); printf "| %s | %s | %s |\n", $1, $3, miss }
  }' "$TMP/rows.tsv"
  echo
  echo "## Evidência referida"
  echo
  echo "| Registo | Evidência | Estado |"
  echo "|---|---|---|"
  if [ -s "$TMP/evidence.tsv" ]; then
    awk -F'\t' '{ printf "| %s | %s | %s |\n", $1, $2, $3 }' "$TMP/evidence.tsv"
  fi
  echo
  echo "Commits que não existem no repositório indicam registos a confirmar com o autor (MX-01, D18)."
} > "$GAPS"

# 4. ai-metrics-data.md (MX-03).
# Entries whose referenced commit or PR does not exist are kept apart (to confirm with the
# author, D18); the second set of tables leaves them out.
awk -F'\t' '$3 ~ /NÃO EXISTE/ { print $1 }' "$TMP/evidence.tsv" | sort -u > "$TMP/unverified.txt"
awk -F'\t' 'NR == FNR { bad[$1] = 1; next } !($1 in bad)' "$TMP/unverified.txt" "$TMP/rows.tsv" > "$TMP/rows-verified.tsv"

group_table() { # $1 = column number, $2 = title, $3 = rows file
  echo "### Por $2"
  echo
  echo "| $2 | Registos | Com autonomia | Autonomia média | Com tempo | Tempo humano total (min) |"
  echo "|---|---:|---:|---:|---:|---:|"
  awk -F'\t' -v col="$1" '
    {
      k = $col; n[k]++
      a = $7; if (a ~ /^[0-9]+ ?%$/) { gsub(/[^0-9]/, "", a); an[k]++; as[k] += a }
      m = $8; if (m ~ /^[0-9]+ ?min$/) { gsub(/[^0-9]/, "", m); mn[k]++; ms[k] += m }
    }
    END {
      for (k in n) {
        avg = an[k] ? sprintf("%.0f%%", as[k] / an[k]) : "—"
        printf "| %s | %d | %d | %s | %d | %d |\n", k, n[k], an[k] + 0, avg, mn[k] + 0, ms[k] + 0
      }
    }' "$3" | sort
  echo
}
{
  echo "# Dados das métricas de uso de IA"
  echo
  echo "Gerado por \`bash docs/report/ai_metrics.sh\` (spec 007, MX-03). Só entram na média os"
  echo "registos com valores numéricos; \"POR COMPLETAR\" conta como em falta."
  echo
  total=$(wc -l < "$TMP/rows.tsv" | tr -d ' ')
  echo "Registos no resumo: **$total**."
  echo
  echo "## Todos os registos"
  echo
  group_table 3 "Membro" "$TMP/rows.tsv"
  group_table 4 "Fase" "$TMP/rows.tsv"
  group_table 6 "Ferramenta" "$TMP/rows.tsv"
  unverified=$(paste -sd, "$TMP/unverified.txt" | sed 's/,/, /g')
  echo "## Só registos com evidência verificada"
  echo
  echo "Excluídos por referirem commits ou PRs que não existem: ${unverified:-nenhum}."
  echo
  group_table 3 "Membro" "$TMP/rows-verified.tsv"
  group_table 6 "Ferramenta" "$TMP/rows-verified.tsv"
  echo "## CI/CD (GitHub Actions)"
  echo
  if [ "$GH_OK" = 1 ] && gh run list --limit 500 --json name,conclusion \
       --jq '.[] | [.name, (.conclusion // "em curso")] | @tsv' > "$TMP/runs.tsv" 2>/dev/null; then
    echo "Últimas $(wc -l < "$TMP/runs.tsv" | tr -d ' ') execuções (\`gh run list --limit 500\`); os números mudam com novas execuções."
    echo
    echo "| Workflow | Execuções | Sucesso | Falha | Cancelada | Outras | Taxa de sucesso |"
    echo "|---|---:|---:|---:|---:|---:|---:|"
    awk -F'\t' '
      { n[$1]++; if ($2 == "success") s[$1]++; else if ($2 == "failure") f[$1]++; else if ($2 == "cancelled") c[$1]++; else o[$1]++ }
      END { for (k in n) printf "| %s | %d | %d | %d | %d | %d | %.0f%% |\n", k, n[k], s[k] + 0, f[k] + 0, c[k] + 0, o[k] + 0, 100 * s[k] / n[k] }
    ' "$TMP/runs.tsv" | sort
  else
    echo "Dados de CI indisponíveis: \`gh\` não está instalado ou autenticado."
  fi
} > "$DATA"

echo "Escrito: ${GAPS#"$ROOT"/} e ${DATA#"$ROOT"/}"

#!/bin/bash
set -euo pipefail

evidence=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(git -C "$evidence" rev-parse --show-toplevel)
run=$(mktemp -d "${TMPDIR:-/tmp}/metro-93-reproduce.XXXXXX")
printf 'Reproduction output: %s\n' "$run"
mkdir "$run/bin"
GOBIN="$run/bin" GOCACHE=/tmp/metro-t1-go-cache go install \
  github.com/avito-tech/go-mutesting/cmd/go-mutesting@v0.0.0-20261002081621-9ce5f731e321
for scenario in original improved; do
  (
    case "$scenario" in
      original) revision=$(cat "$evidence/t3-campaign/revision.txt") ;;
      improved) revision=$(cat "$evidence/t4-post-improvement/revision.txt") ;;
    esac
    target="$run/$scenario"
    mkdir -p "$target/source" "$target/results"
    git clone --quiet --shared --no-checkout "$repo" "$target/checkout"
    git -C "$target/checkout" checkout --quiet --detach "$revision"
    test -z "$(git -C "$target/checkout" status --porcelain)"
    git -C "$target/checkout" archive HEAD | tar -xf - -C "$target/source"
    if [[ "$scenario" == improved ]]; then
      (cd "$target/source" && git apply --check "$evidence/t4-post-improvement/test-change.patch" && git apply "$evidence/t4-post-improvement/test-change.patch")
    fi
    cp "$evidence/t3-campaign/campaign-exec.sh" "$target/"
    chmod +x "$target/campaign-exec.sh"
    cd "$target/checkout"
    bash "$evidence/t3-campaign/run.sh" "$target" "$run/bin/go-mutesting"
    test -z "$(git status --porcelain)"
  ) >"$run/$scenario.log" 2>&1 &
  if [[ "$scenario" == original ]]; then original_pid=$!; else improved_pid=$!; fi
done
failed=0
wait "$original_pid" || failed=1
wait "$improved_pid" || failed=1
cat "$run"/{original,improved}.log
exit "$failed"

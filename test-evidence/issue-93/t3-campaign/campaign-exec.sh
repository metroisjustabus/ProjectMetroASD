#!/bin/bash
set -eu
pattern='^TestValidate(AcceptsAndConsumesOneJourney|SameRequestTwice|SameKeyDifferentPayloadConflicts|ConcurrentSameKey|LastJourneyRace)$'
id=${MUTATE_CHANGED##*.}
patch="$MUTATION_RESULTS/mutant-$id.patch"
log="$MUTATION_RESULTS/mutant-$id.log"
backup=$(mktemp)
original="$(realpath "$MUTATE_ORIGINAL")"
expected="$(realpath internal/store/validations.go)"
finish() { cp "$backup" "$original"; rm -f "$backup"; }
[[ "$original" == "$expected" && "$id" =~ ^[0-9]+$ ]] || exit 3
cp "$original" "$backup"
trap finish EXIT
diff -u --label original --label mutant "$original" "$MUTATE_CHANGED" >"$patch" || [[ $? -eq 1 ]]
cp "$MUTATE_CHANGED" "$original"
rc=0
timeout 90s go test -count=1 -timeout 60s ./internal/store -run "$pattern" -v >"$log" 2>&1 || rc=$?
if [[ "$rc" == 0 ]] && grep -q '^PASS$' "$log"; then
  outcome=survived; report=1
elif [[ "$rc" == 124 || "$rc" == 137 ]] || grep -q '^panic: test timed out' "$log"; then
  outcome=timeout; report=3
elif grep -Fq '[build failed]' "$log"; then
  outcome=compile_error; report=2
elif grep -q '^panic:' "$log"; then
  outcome=runtime_error; report=3
elif grep -Eq '^--- FAIL: TestValidate(AcceptsAndConsumesOneJourney|SameRequestTwice|SameKeyDifferentPayloadConflicts|ConcurrentSameKey|LastJourneyRace) ' "$log"; then
  outcome=killed; report=0
else
  outcome=infrastructure_error; report=3
fi
printf '%s\t%s\t%s\n' "$id" "$outcome" "$rc" >> "$MUTATION_RESULTS/outcomes.tsv"
exit "$report"

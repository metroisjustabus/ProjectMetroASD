#!/bin/bash
set -euo pipefail
run="$1"
binary="$2"
repo="$PWD"
go version -m "$binary" > "$run/results/tool-version.txt"
grep -Fq 'v0.0.0-20261002081621-9ce5f731e321' "$run/results/tool-version.txt"
git -C "$repo" rev-parse HEAD > "$run/results/revision.txt"
cd "$run/source/services/ticketing"
export MUTATION_RESULTS="$run/results" GOCACHE=/tmp/metro-t1-go-cache
pattern='^TestValidate(AcceptsAndConsumesOneJourney|SameRequestTwice|SameKeyDifferentPayloadConflicts|ConcurrentSameKey|LastJourneyRace)$'
go test -count=1 -timeout 60s ./internal/store -run "$pattern" -v >"$MUTATION_RESULTS/control.log" 2>&1
"$binary" --list-mutators >"$MUTATION_RESULTS/operators.txt"
"$binary" --debug --match '^(validationHash|ValidateTicket|validateOnce|lookupValidation)$' \
  --exec "$run/campaign-exec.sh" --exec-timeout 60 internal/store/validations.go >"$MUTATION_RESULTS/tool.log" 2>&1
cmp internal/store/validations.go "$repo/services/ticketing/internal/store/validations.go"
tail -3 "$MUTATION_RESULTS/tool.log"

#!/bin/bash
set -eu
pattern='^TestValidate(AcceptsAndConsumesOneJourney|SameRequestTwice|SameKeyDifferentPayloadConflicts|ConcurrentSameKey|LastJourneyRace)$'
backup=$(mktemp)
cp "$MUTATE_ORIGINAL" "$backup"
trap 'cp "$backup" "$MUTATE_ORIGINAL"; rm -f "$backup"' EXIT
diff -u --label original --label mutant "$MUTATE_ORIGINAL" "$MUTATE_CHANGED" > "$PILOT_OUTPUT/pilot.patch" || [[ $? -eq 1 ]]
grep -Eq '^\+.*left := \*t\.RemainingJourneys \+ 1$' "$PILOT_OUTPUT/pilot.patch" || exit 3
cp "$MUTATE_CHANGED" "$MUTATE_ORIGINAL"
status=0
go test -count=1 -timeout 60s ./internal/store -run "$pattern" -v >"$PILOT_OUTPUT/pilot-mutant-tests.log" 2>&1 || status=$?
cat "$PILOT_OUTPUT/pilot-mutant-tests.log"
if [[ "$status" == 0 ]]; then exit 1; fi
if grep -q '^--- FAIL: TestValidateAcceptsAndConsumesOneJourney' "$PILOT_OUTPUT/pilot-mutant-tests.log"; then exit 0; fi
exit 3

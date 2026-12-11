# T1 — Tool selection and mutation pilot

Issue #93 · M1 · NFR3. Tested revision `483323bda7d7dd3dc5abc2e0e6112944d28293bd`, Linux amd64, Go `go1.27.4-X:nodwarf5`. The branch's Ticketing module declares its own Go version. This pilot used the locally installed toolchain without modifying the module or its dependencies.

## Tool and scope

Selected **avito-tech/go-mutesting** at `v0.0.0-20261002081621-9ce5f731e321`. It supports named mutators, function matching and a custom executor. That allows the campaign to retain exact test commands, diffs and classifications. Gremlins is a viable alternative with file filtering, coverage reporting and package-local tests by default. The explicit executor and function filter made go-mutesting a better fit for this scoped pilot. The tool was installed in the temporary snapshot only. [go-mutesting upstream](https://github.com/avito-tech/go-mutesting), [pinned Go package](https://pkg.go.dev/github.com/avito-tech/go-mutesting@v0.0.0-20261002081621-9ce5f731e321), [Gremlins command reference](https://gremlins.dev/latest/usage/commands/unleash/)

The proposed campaign source is `services/ticketing/internal/store/validations.go`, focusing on `validationHash`, `ValidateTicket`, `validateOnce` and `lookupValidation`. The pilot narrowed generation to `validateOnce` and the `arithmetic/base` operator. It did not mutate the tests, SQL schema, API layer or other services. No random seed was supplied, since the selected operator enumerates AST locations.

- `validationHash` fingerprints ticket, trip and optional stop. `lookupValidation` compares the stored hash for a key, returning the original validation or a conflict.
- `ValidateTicket` retries uniqueness races. `validateOnce` reads and deducts within one transaction, inserts the original result, and recomputes occupancy before commit.
- The five store anchors check one deduction, same-request replay, conflicting key reuse, concurrent same-key requests and two callers racing for the last journey. The HTTP tests add external checks such as the replay and error response behavior. The pilot ran the five store anchors only. The full baseline and race configuration are T2.

## Executed commands

From the repository root, an isolated copy of the exact revision was exported with `git archive`. The executor in [pilot-exec.sh](pilot-exec.sh) checks the expected diff, installs the mutant only in the exported source, runs the test filter with a 60-second timeout, and restores the original file on exit. Its exit code 0 requires the expected named test failure. A passing test run returns 1, and an unexpected patch or other failure returns 3. Generator output labels a killed mutant `PASS`.

```bash
pilot=$(mktemp -d /tmp/metro-93-pilot.XXXXXX)
git archive HEAD | tar -xf - -C "$pilot"
GOBIN="$pilot/bin" GOCACHE=/tmp/metro-t1-go-cache go install \
  github.com/avito-tech/go-mutesting/cmd/go-mutesting@v0.0.0-20261002081621-9ce5f731e321
go version -m "$pilot/bin/go-mutesting"
"$pilot/bin/go-mutesting" --help
"$pilot/bin/go-mutesting" --list-mutators
cp test-evidence/issue-93/pilot-exec.sh "$pilot/"
chmod +x "$pilot/pilot-exec.sh"
repo=$PWD
cd "$pilot/services/ticketing"
export PILOT_OUTPUT="$pilot" GOCACHE=/tmp/metro-t1-go-cache
pattern='^TestValidate(AcceptsAndConsumesOneJourney|SameRequestTwice|SameKeyDifferentPayloadConflicts|ConcurrentSameKey|LastJourneyRace)$'
go test -count=1 -timeout 60s ./internal/store -run "$pattern" -v | tee "$pilot/pilot-control.log"
"$pilot/bin/go-mutesting" --match '^validateOnce$' \
  --disable 'branch/*' --disable 'expression/*' --disable 'loop/*' \
  --disable 'numbers/*' --disable 'statement/*' \
  --disable arithmetic/assign_invert --disable arithmetic/assignment --disable arithmetic/bitwise \
  --exec "$pilot/pilot-exec.sh" --exec-timeout 60 ./internal/store 2>&1 | tee "$pilot/pilot-package.log"
cmp internal/store/validations.go "$repo/services/ticketing/internal/store/validations.go"
```

The first invocation used `internal/store/validations.go` as the final target and did not pipe stderr to its saved log. It produced the same mutant and kill, with discovery-time type-loading diagnostics. The package-target rerun captured both streams and retained those diagnostics. The actual mutant test compiled the full package and reached the named assertion in both runs.

## Pilot ledger

| Mutant | Change | Control and mutated outcome |
|---|---|---|
| `203fdb044eb248441816b420ab8262cc` | `internal/store/validations.go`, `validateOnce`, change `*t.RemainingJourneys - 1` to `*t.RemainingJourneys + 1` in the post-deduction value | Unmodified: 5 passed. Mutated: `TestValidateAcceptsAndConsumesOneJourney` failed at the result assertion expecting 9. The other four anchors passed. Restored source matched byte for byte. |

This mutant affects the returned and stored post-deduction value. The SQL decrement still runs, so the pilot does not demonstrate coverage of a mutation in the SQL statement itself. Go AST operators also do not directly exercise SQLite locking or the transaction's concurrency guarantees. The tool generated and killed one mutant with no survivors or skips. Its displayed score of 1.0 is a **pilot result excluded from campaign totals**.

[Tool pin](tool-version.txt) · [Unmodified control](pilot-control.log) · [Mutant patch](pilot.patch) · [Mutated tests](pilot-mutant-tests.log) · [File-target tool output](pilot-tool.log) · [Package-target tool output and diagnostics](pilot-package.log)

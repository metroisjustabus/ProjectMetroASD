# T4 — Validation mutation effectiveness

Issue #93 · M3 · FR13, NFR3, AM-05. Rerun based on `ee7a70883b13d9051a7af5b99a301d14f87a0fac` plus the [focused test change](t4-post-improvement/test-change.patch). The application source was unchanged. Mutant IDs below are the stable IDs in the [T3 ledger](t3-campaign/mutant-ledger.tsv) and the [comparison ledger](t4-post-improvement/mutant-ledger.tsv).

| Invariant | Mutant evidence | Interpretation |
|---|---|---|
| Single journey deduction | [14](t3-campaign/mutant-14.patch), [38](t3-campaign/mutant-38.patch) and [41](t3-campaign/mutant-41.patch) changed the computed post-deduction value from `-1` to `+1`, `-0`, and `-2`. [43](t3-campaign/mutant-43.patch) dropped the assignment of that value. `TestValidateAcceptsAndConsumesOneJourney` killed all four by expecting 9 in the response. [40](t3-campaign/mutant-40.patch) treated one affected SQL row as failure and was also killed by the last-journey test. | The original test checks the wallet on a successful run. These edits are caught at the response or decision assertions. They do not prove that the SQL decrement itself would be caught if mutated. Survivors [34](t3-campaign/mutant-34.patch), [35](t3-campaign/mutant-35.patch) and [39](t3-campaign/mutant-39.patch) bypass the accepted-status guard, remove the finite-ticket guard, or raise the duplicate threshold. The five selected tests do not cover a new key on the same trip with a positive balance or an accepted unlimited ticket. The existing `TestValidateDuplicateOnSameTrip` is outside the selector. |
| Identical-key replay | [17](t3-campaign/mutant-17.patch) removed the early replay/conflict return and [33](t3-campaign/mutant-33.patch) ignored the found flag. `TestValidateSameRequestTwice` and `TestValidateConcurrentSameKey` killed both. [23](t3-campaign/mutant-23.patch) omitted the stored stop and [24](t3-campaign/mutant-24.patch) omitted the stored post-validation journey count. | The original replay anchor checked ID, status and persisted wallet balance, but did not check the replayed stop or post-validation value. The new `with_a_stop` subtest checks both fields, killing [23](t4-post-improvement/mutant-23.log) and [24](t4-post-improvement/mutant-24.log). |
| Conflicting key reuse | [32](t3-campaign/mutant-32.patch) ignored lookup errors at the early return and [49](t3-campaign/mutant-49.patch) removed `ErrConflict` on a hash mismatch. `TestValidateSameKeyDifferentPayloadConflicts` killed both using a different trip. [4](t3-campaign/mutant-4.patch) dropped the stop from the payload hash and survived the trip-only conflict check. | The new subtest changes only the stop and requires `ErrConflict`. It also verifies one stored row and a balance of 9 after replay and conflict. The new assertion killed [4](t4-post-improvement/mutant-4.log). |
| Concurrent validation | [17](t3-campaign/mutant-17.patch) and [33](t3-campaign/mutant-33.patch) broke the common replay path and were caught by the 20-caller same-key test. [31](t3-campaign/mutant-31.patch) classified even zero accepted rows as a duplicate, and [40](t3-campaign/mutant-40.patch) treated a successful decrement as failure. The two-caller last-journey test killed both. | These are transaction-path and decision mutations caught by concurrent tests. They do not directly mutate lock semantics. Retry-limit survivors 7 and 9–12 alter the loop bound or starting counter. All five tests pass without proving a forced uniqueness violation through the retry limit. No evidence makes those mutants equivalent. |

The generator did not change the arithmetic inside SQL, the `WHERE remaining_journeys > 0` predicate, the schema's UNIQUE constraint, SQLite transaction locking, or goroutine scheduling. Mutant 20 tried to delete the whole deduction branch but did not compile. The other compilation errors likewise give no executable evidence. The race run on unmodified production code exercises the existing concurrent paths and the new subtest. It does not substitute for a runnable lock or SQL mutant.

## Verification and comparable repeat

The full default Ticketing suite and focused `-race` checks passed. The original source also passed the same five-anchor command with the new subtest before mutation. The rerun kept the executable pin, source filter, all 15 operators, test selector, executor, and timeouts from T3. All 46 unique patches and checksums and all four duplicate IDs matched T3. Only 4, 23 and 24 changed outcomes.

```bash
cd services/ticketing
export GOCACHE=/tmp/metro-t1-go-cache
go test -count=1 ./...
go test -count=1 -race -v ./internal/store -run '^TestValidate(SameRequestTwice|ConcurrentSameKey|LastJourneyRace)$'
```

From the repository root, the campaign repeated the [T3 runner](t3-campaign/run.sh), with the changed test overlaid onto a clean revision export:

```bash
run=$(mktemp -d /tmp/metro-93-t4.XXXXXX)
mkdir "$run/source" "$run/results"
git archive HEAD | tar -xf - -C "$run/source"
cp services/ticketing/internal/store/validations_test.go "$run/source/services/ticketing/internal/store/"
git diff HEAD -- services/ticketing/internal/store/validations_test.go > "$run/results/test-change.patch"
cp test-evidence/issue-93/t3-campaign/campaign-exec.sh "$run/"
chmod +x "$run/campaign-exec.sh"
bash test-evidence/issue-93/t3-campaign/run.sh "$run" "$binary"
```

`binary` was the pinned T1 executable. The runner verified its module metadata, used the original test command, captured per-mutant patches and logs, and verified production source restoration. [Control](t4-post-improvement/control.log) · [Full suite](t4-post-improvement/normal.log) · [Race checks](t4-post-improvement/race.log) · [Raw generator output](t4-post-improvement/tool.log) · [Upstream JSON report](t4-post-improvement/tool-report.json.gz)

| Campaign | Generated | Killed | Survived | Compile errors | Duplicates | Conclusive score |
|---|---:|---:|---:|---:|---:|---:|
| Original T3 | 50 | 15 | 23 | 8 | 4 | 15/38 = 39.47% |
| T4 with focused test | 50 | 18 | 20 | 8 | 4 | 18/38 = 47.37% |

The conclusive score rose by 7.89 percentage points. The tool displayed 56.52% after the change because its metric counts the eight compilation skips in the numerator. No timeouts, runtime errors or infrastructure failures occurred. The T1 pilot remains outside both totals.

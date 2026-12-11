# T3 — Existing validation tests mutation campaign

Issue #93 · M2 · NFR3. Revision `b283d8c5e19ea86637144c646ed49a2429885632`, Linux amd64, Go `go1.27.4-X:nodwarf5`. The branch's Ticketing source and tests matched HEAD before and after the campaign. Mutations ran on a temporary `git archive` snapshot. The T1 pilot is excluded.

## Scope and commands

Used the [T1 pin](T1-tool-pilot.md), go-mutesting `v0.0.0-20261002081621-9ce5f731e321`. The tool loaded only `internal/store/validations.go` as a mutation target. Function matching limited generation to `validationHash`, `ValidateTicket`, `validateOnce` and `lookupValidation`. All 15 [registered operators](t3-campaign/operators.txt) were enabled. No random seed was supplied. The executor ran the exact five-test command from [T2](T2-baseline.md) in `./internal/store`; that ran against the full package, including helper files excluded from mutation scope.

The actual runner arguments are shown below. `binary` pointed to the T1 executable, installed using `go install github.com/avito-tech/go-mutesting/cmd/go-mutesting@v0.0.0-20261002081621-9ce5f731e321`; the [runner](t3-campaign/run.sh) verified its module metadata before running.

```bash
run=$(mktemp -d /tmp/metro-93-t3.XXXXXX)
mkdir "$run/source" "$run/results"
git archive HEAD | tar -xf - -C "$run/source"
cp test-evidence/issue-93/t3-campaign/{run.sh,campaign-exec.sh} "$run/"
chmod +x "$run/campaign-exec.sh"
bash "$run/run.sh" "$run" "$binary"
```

The runner used `--debug --match '^(validationHash|ValidateTicket|validateOnce|lookupValidation)$'`, `--exec "$run/campaign-exec.sh" --exec-timeout 60`, and the target `internal/store/validations.go`. The [executor](t3-campaign/campaign-exec.sh) backed up and restored the source for each mutant. It used the Go test's 60-second timeout and a 90-second outer wall-clock limit, since the tool's external executor does not itself enforce the configured timeout. The source matched byte for byte after the run. The [unmodified control](t3-campaign/control.log) passed all five tests.

## Reconciled results

| Outcome | Count | Classification |
|---|---:|---|
| Killed | 15 | Built and failed at least one of the selected validation tests. |
| Survived | 23 | Built and passed all five selected tests. |
| Compilation error | 8 | Tool labeled these `SKIP`. None reached the test assertions. |
| Duplicate | 4 | Tool suppressed these by checksum before calling the executor. |
| Timeout, runtime error, infrastructure error | 0 | Separate executor classifications. |
| **Generated** | **50** | **46 unique attempts + 4 duplicates**. |

The tool displayed **0.500000**, from `(15 killed + 8 compile skips) / 46 unique attempts`. Under the spec's runnable and conclusive definition, the score is **15 / (15 + 23) = 39.47%**. The eight compile errors and four duplicates are outside that denominator.

The [ledger](t3-campaign/mutant-ledger.tsv) has 50 data rows, keyed by mutant ID. Executed entries include operator, checksum, original line and function, patch, outcome, and test log. Duplicate entries lack a patch and source location because the tool suppressed them before execution. [Raw generator output](t3-campaign/tool.log), [executor classifications](t3-campaign/outcomes.tsv), and [upstream JSON report](t3-campaign/tool-report.json.gz) are preserved.

Generator discovery again emitted type-loading diagnostics for the file target. The separate `go test` run for each candidate determined whether it compiled or reached the tests. This campaign measures only the selected store tests against generated Go AST mutations. It provides no score for other packages, SQL statements, SQLite lock semantics, or a race-detector mutation run. Survivor analysis and changes to tests belong to T4.

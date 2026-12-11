# Issue #93 — Ticket validation mutation evidence for issue #34

Both campaigns were reproduced from clean Git checkouts on Linux amd64 with Go `go1.27.4-X:nodwarf5`. The improved run applies only the [focused replay test patch](t4-post-improvement/test-change.patch) to an exported snapshot. The application source did not change.

| Run | Tested source | Generated | Killed | Survived | Compile errors | Duplicates | Conclusive score |
|---|---|---:|---:|---:|---:|---:|---:|
| Original | `b283d8c5e19ea86637144c646ed49a2429885632` | 50 | 15 | 23 | 8 | 4 | 15/38 = **39.47%** |
| Post-improvement | `ee7a70883b13d9051a7af5b99a301d14f87a0fac` plus the test patch | 50 | 18 | 20 | 8 | 4 | 18/38 = **47.37%** |

The conclusive score is `killed / (killed + survived)`. Both runs had 38 runnable, conclusive mutants. Eight compile errors and four duplicates were excluded. No timeout, runtime or infrastructure failures occurred. The tool displayed 50.00% and 56.52% because it includes compile skips in its numerator and unique attempts in its denominator. The single T1 pilot is excluded from both campaigns. There is no score threshold or new CI gate.

## Scope and findings

Tool: `github.com/avito-tech/go-mutesting/cmd/go-mutesting@v0.0.0-20261002081621-9ce5f731e321`. Mutation target: `services/ticketing/internal/store/validations.go`; functions `validationHash`, `ValidateTicket`, `validateOnce` and `lookupValidation`; all 15 registered operators. The executor ran the same five selected store anchors in both runs. The post-improvement run added one subtest inside an existing anchor.

| Required behaviour | Finding |
|---|---|
| Single deduction | Mutants 14, 38, 41 and 43 changed or discarded the computed post-deduction value. The original deduction test killed them. These kills check the result calculation and do not establish coverage of a mutated SQL decrement. |
| Identical-key replay | Mutants 17 and 33 broke the early replay path and were already caught. The new stop-aware replay subtest caught mutants 23 and 24, which lost the stored stop and post-validation journey count. |
| Conflicting key reuse | Mutants 32 and 49 broke the conflict result and were caught by a different-trip request. Mutant 4 removed the stop from the payload hash and survived that check. The new changed-stop assertion caught it. |
| Concurrent validation | Same-key concurrency caught broken replay in mutants 17 and 33. The last-journey test caught decision mutations 31 and 40. Variations in the uniqueness retry bound survived. The focused race checks on original production code passed. |

The generator did not mutate SQL expressions, the database uniqueness constraint, SQLite locking or goroutine scheduling. Generated branch changes that failed compilation are not evidence of behavioural coverage. The complete [effectiveness analysis](T4-effectiveness.md) identifies relevant survivors, tests outside the selector and remaining gaps. Clean reproduction retained the generator's type-loading diagnostics separately from the tests that actually compiled or failed.

## Reproduce

The pinned mutation tool was tested on **Linux amd64**. The reviewer reproduced both scores from a clean clone in Docker using `--platform linux/amd64`. Their Linux arm64 build failed with `undefined: syscall.Dup2`. On an arm64 host, select `--platform linux/amd64` when starting the Docker container. Native macOS support is outside scope. [Independent PR #120 review](https://github.com/metroisjustabus/ProjectMetroASD/pull/120#pullrequestreview-6300066028)

From the repository root, with Git, Bash, Go and the pinned module available through the module proxy, run:

```bash
bash test-evidence/issue-93/reproduce.sh
```

The launcher installs the pin in a temporary directory, creates two detached clean checkouts, exports both revisions, applies the recorded test patch to the improved export, and invokes the same [campaign runner](t3-campaign/run.sh) and [executor](t3-campaign/campaign-exec.sh). It prints the output directory and leaves the working branch untouched. The first sandbox attempt failed to reach the Go module proxy. The retry with network access verified both checkouts. Each run reproduced all 46 unique mutant checksums, byte-identical patches, classifications, and four duplicate IDs. [Reproduction console](t5-reproduction/console.log) · [Original reproduced raw output](t5-reproduction/original-tool.log) · [Improved reproduced raw output](t5-reproduction/improved-tool.log)

On the restored improved snapshot, `go test -count=1 ./...` and `go test -count=1 -race -v ./internal/store -run '^TestValidate(SameRequestTwice|ConcurrentSameKey|LastJourneyRace)$'` passed. The full suite uses loopback for HTTP fixtures. [Suite log](t5-reproduction/t5-normal.log) · [Race log](t5-reproduction/t5-race.log)

## M1–M4 evidence

| Requirement | Status and artifacts |
|---|---|
| M1 · Tool and scope | Satisfied. [Pin, tool comparison and isolated pilot](T1-tool-pilot.md). Pilot excluded from totals. |
| M2 · Baseline and campaign | Satisfied. [Normal and race baseline](T2-baseline.md), [original campaign](T3-campaign.md), [raw output](t3-campaign/tool.log), [ledger](t3-campaign/mutant-ledger.tsv), [upstream JSON report](t3-campaign/tool-report.json.gz). |
| M3 · Analysis and focused improvement | Satisfied. [Invariant analysis](T4-effectiveness.md), [test patch](t4-post-improvement/test-change.patch), [post-improvement raw output](t4-post-improvement/tool.log), [comparison ledger](t4-post-improvement/mutant-ledger.tsv), [upstream JSON report](t4-post-improvement/tool-report.json.gz). |
| M4 · Reproduction and handoff | Satisfied. [Repository-relative launcher](reproduce.sh), [original reproduced outcomes](t5-reproduction/original-outcomes.tsv), [improved reproduced outcomes](t5-reproduction/improved-outcomes.tsv), [checklist and status](../../.ai/sdd/specs/032-ticket-validation-mutation/tasks.md). Human review remains pending. |

## Merge and review handoff

Use **Create a merge commit** when merging PR #120 into develop so that the two revisions used by the launcher remain reachable. [Review handoff and identifier map](pr-120-review.md)

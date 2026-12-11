# T2 — Unmodified Ticketing baseline

Issue #93 · M2 · NFR3. Revision `b283d8c5e19ea86637144c646ed49a2429885632`. Commands ran from `services/ticketing` on Linux amd64, using `go1.27.4-X:nodwarf5`, module directive `go 1.23`, CGO enabled, `GOTOOLCHAIN=auto`, and empty `GOFLAGS`. The workspace's Ticketing source matched HEAD before and after the checks. The command runner allowed loopback for the existing HTTP tests. [Environment](t2-baseline/environment.log)

## Exact test commands

```bash
cd services/ticketing
export GOCACHE=/tmp/metro-t1-go-cache
pattern='^TestValidate(AcceptsAndConsumesOneJourney|SameRequestTwice|SameKeyDifferentPayloadConflicts|ConcurrentSameKey|LastJourneyRace)$'
go test -count=1 ./...
go test -count=1 -race -v ./internal/store -run '^TestValidate(ConcurrentSameKey|LastJourneyRace)$'
go test -count=1 -timeout 60s ./internal/store -run "$pattern" -v
```

The three independent commands ran in parallel with separate logs. The last command matches [the T1 executor](pilot-exec.sh) and ran against the original source. `-count=1` forced uncached test execution.

| Check | Expected | Actual |
|---|---|---|
| Normal suite | All default Ticketing test packages pass | Exit 0. Seven packages passed. The migrations package has no test files. [Log](t2-baseline/normal.log) |
| Concurrent validation under race detection | Same-key concurrency and last-journey race both pass | Exit 0. Both named tests passed without a race report. [Log](t2-baseline/race.log) |
| Mutation command on original source | All five validation anchors pass | Exit 0. All five named tests passed. [Log](t2-baseline/mutation-control.log) |

[Exit statuses](t2-baseline/status.log). The default suite did not use the broker integration build tag. No mutation campaign was run in T2.

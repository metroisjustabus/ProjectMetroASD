# Measurement design

Run from an isolated checkout of the issue revision. Record the Go and tool
versions, OS/architecture, working directory, install command, test command,
scope filters, operators, timeouts and any seed. Keep mutants out of the
working branch.

Start with services/ticketing/internal/store/validations.go. Inspect
validationHash, ValidateTicket, validateOnce and lookupValidation. Follow the
actual deduction and transaction paths; justify any additional files.
Distinguish files mutated from packages whose tests are run. If the tool can
only target a whole file or package, disclose the wider scope and label any
filtered score separately.

Use the existing store tests as anchors: TestValidateAcceptsAndConsumesOneJourney,
TestValidateSameRequestTwice, TestValidateSameKeyDifferentPayloadConflicts,
TestValidateConcurrentSameKey and TestValidateLastJourneyRace. Check persisted
state as well as returned results. Repeated validation must preserve the original
result and deduct once; concurrent callers must not consume the last journey twice.

Keep a mutant ledger with tool ID or stable source location and change, invariant,
outcome and explanation. Separate assertion failures from compilation errors,
timeouts, skipped mutants and infrastructure failures. Report the tool's score
definition. If deriving a score, use killed / (killed + survived) for runnable,
conclusive mutants and state the exclusions; use N/A for a zero denominator.
Preserve the original outcome for suspected equivalent mutants. An operator that
cannot mutate a SQL statement or concurrency mechanism leaves a coverage limitation.

Keep the original campaign and any post-improvement run separate. Store sanitized
commands, raw results, ledger and summary under test-evidence/issue-93/.
Reference evidence from the SDD and AI logs.

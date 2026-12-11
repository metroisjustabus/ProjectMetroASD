# Execution plan

1. Map validation invariants to source and tests. Select and justify a Go mutation
   tool, pin its version and prove it can mutate the intended source and run the
   relevant tests.
2. Run the normal Ticketing tests on unmodified code. Establish a green baseline
   and record the exact revision and environment.
3. Run the scoped mutation campaign with the existing tests. Preserve the tool
   output and calculate the baseline score before changing tests.
4. Analyse single deduction, key replay and concurrency. Where a survivor exposes
   a meaningful gap, add a focused test or document the gap. If tests change,
   rerun with the same scope and settings.
5. Verify the reproduction instructions and publish an evidence index for #34.

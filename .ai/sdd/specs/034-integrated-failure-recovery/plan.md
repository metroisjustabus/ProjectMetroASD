# Verification plan

1. Inspect the checked-out revision, existing tests, API contracts, seed data and
   docs/failure-simulation.md. Establish a healthy local baseline.
2. Stop Notification while RabbitMQ remains available. Verify unaffected reads,
   visible degradation, queued delivery and recovery.
3. Restore the baseline. Stop Ticketing independently and verify unaffected
   reads, visible degradation and recovery.
4. Replay purchases and validations. Compare responses and persisted effects
   before and after each request.
5. Exercise exact event redelivery and equivalent events that share the same
   notification deduplication key.
6. Repeat the documented procedure and map the results to issue #91 for the
   handoff to #34.

Reuse existing tests or scripts where they demonstrate the required behaviour.
Extend docs/failure-simulation.md or link a focused companion from it. Record
the revision, commands, fixture identifiers and expected versus actual results.

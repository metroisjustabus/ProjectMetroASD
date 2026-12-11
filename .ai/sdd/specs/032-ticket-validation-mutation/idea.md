# Ticket validation mutation testing

Issue #93 asks how effectively the existing Ticketing tests detect small changes
that break idempotent validation. Measure the current suite locally, explain
what it catches and identify gaps affecting a passenger's remaining journeys.

NFR3 covers idempotency. NFR8 covers verification. Issue #29 and PR #51 provide
the implementation and concurrency tests. PR #55 was a closed, unmerged Core
experiment. Deliver evidence for issue #34. The team has not set a minimum score.

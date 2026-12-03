# Plan - Idempotent Ticket Validation

## Objective

Implement FR13 with atomic, idempotent validation (NFR3, AM-04, AM-05) on top of spec 003.

## Proposed Decisions

| ID | Question | Where it is open | Recommendation |
|---|---|---|---|
| D8 | Who may call the validation endpoint? | Not documented | Role `STAFF` (the simulated validator / inspector). Passengers cannot validate their own tickets. |
| D9 | Store failed validations? | `Dados_Seed.md` enum has `REJECTED` | Yes: store `REJECTED` rows (with idempotency) so staff can see them (FR14). Add a `reason TEXT` column? Needs approval because it is not in `Dados_Seed.md`; alternative: return the reason only in the response. Recommended: response only, no new column. |
| D10 | Accept validation on a `FULL` trip? | `docs/seed/README.md` "Por decidir" #3 | Accept (occupancy is an upper-bound estimate, AM-06); the response flags `trip_full: true`. |
| D11 | Core is not ready to answer "does this trip exist?" (task 20, Rafa). What if Core is down? | `docs/requirements.md` §6, NFR2 | Write the call against the contract in `contracts/openapi/core.yaml` agreed with Rafa. Fallback when Core is unreachable after retries: accept the validation if the trip id was seen before (cache), otherwise `503`. Tests use a fake Core. |
| D12 | Is `stop_id` mandatory? | `Dados_Seed.md` has it, AM-04 does not | Optional (nullable), stored when sent. |

## Work Sequence

1. Human approves D8–D12 → `plan:approved` (requires spec 003 `plan:approved` first).
2. `requirements.md` → `design.md` → `tasks.md`, each approved by a human.
3. Implement on `feature/M3-ticketing-validation` (issue #29) after spec 003 is merged.
4. PR to `develop`, AI log entry, `.status` → `implementation:done`.

## Validation Plan

- Same request twice → one `ACCEPTED` row, `remaining_journeys` decremented once.
- 20 concurrent requests with the same key → one effect.
- Two validators racing for the last journey with different keys → one `ACCEPTED`, one `REJECTED`.
- Same ticket, same trip, new key → `DUPLICATE`, no journey consumed.
- Core down → bounded retries then fallback (test with a fake Core that times out).
- Deliberate failure: split the transaction and show the race test fails.

## Evidence To Retain

As in spec 003, with `Issue #29` / `Fixes #29`.

## Risks And Mitigations

| Risk | Mitigation |
|---|---|
| Race on the last journey | Single `BEGIN IMMEDIATE` transaction; conditional `UPDATE ... WHERE remaining_journeys > 0` |
| Core contract changes | Contract agreed in `contracts/` before coding; fake Core in tests |

## Exit Criteria

All validation tests (duplicate, concurrent, race, Core down) pass in CI; PR approved by a
human; AI log recorded.

## Approval

Approved by João Canais on 2026-12-03: all proposed decisions accepted as recommended.

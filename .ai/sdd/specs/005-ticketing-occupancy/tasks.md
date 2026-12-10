# Tasks - Dynamic Trip Occupancy

Branch: `feature/M3-ticketing-occupancy` (after spec 004) · Issue #33

## Task Checklist

- [x] **T1 - Migration 0003** (`trip_occupancy`) (TO-01)
- [x] **T2 - Domain `Occupancy`** (TO-01, TO-02) — thresholds 39/40/71/72/80, clamping.
- [x] **T3 - Store** — recompute inside the validation transaction; manual adjustment (TO-03, TO-05).
- [x] **T4 - API** — public reads, STAFF adjustment (TO-04, TO-05).
- [x] **T5 - Tests through validations** — ACCEPTED counts once, DUPLICATE/REJECTED/replay do not.
- [x] **T6 - Contract** — `ticketing.yaml` occupancy endpoints.

## Issue #33 acceptance evidence (2026-12-09)

Implemented in PR #52 (merged into `develop`). The issue stayed open because a merge into `develop`
does not close issues. Re-checked on `develop` @ `cc4f9aa`: `gofmt`, `go vet` and `go test ./...` for
`services/ticketing` pass (58 tests).

| Acceptance criterion | Tests |
|---|---|
| As validações alteram a ocupação da viagem correta. | `store` TestOccupancyFollowsValidations (só ACCEPTED conta, na viagem validada), TestReplayKeepsOriginalTripFull; verificado também no Chrome no PR #103 (39 → 40/80 na L1 09:00) |
| Os thresholds de ocupação são aplicados de forma consistente. | `domain` TestOccupancyThresholds (39/40/71/72/80), TestThresholdsCheck; `store` TestOccupancyConfigAndBatch; `main` TestOccupancyConfig |
| O cálculo não produz valores negativos nem superiores à lotação sem tratamento. | `domain` TestOccupancyThresholds (90 → 80 FULL, −10 → 0 LOW); `store` TestManualAdjustmentAndFullTrip, TestUnknownTripHasZeroOccupancy |
| Existem testes para diferentes níveis de ocupação. | Os anteriores, mais `api` TestOccupancyEndpoints e TestGetTripOccupancyLiveTrackingContract (LOW/MEDIUM/FULL) |

DUPLICATE, REJECTED e replays não contam para a ocupação (AGENTS.md §4.3).

## Completion Criteria

Tests passing locally and in CI; PR with `Closes #33`; AI log; `.status` → `implementation:done`.

## Approval

Approved by João Canais on 2026-12-03 ("Aprovo as 5").

# T2 Core regression evidence

Verified against revision `6a5f9b7a365114d633dd140ba7545cab1f6f7060` with the added [Go regression](../../../../../services/core/internal/api/network_propagation_test.go). The test seeds isolated SQLite databases, writes through the same Core store methods as Staff, and uses anonymous HTTP requests through the public Gin router. It rolls the service window forward by one day in each database without a restart or reseed. There are no production Core changes.

The public endpoints use the current Lisbon date. On 2026-12-11, the day-before fixture saved versions effective 2026-12-12 and the effective-day fixture saved equivalent versions effective 2026-12-11. In each fixture the preceding day was the last published service date at save time. This covers both sides of the boundary through the real HTTP handlers with independent databases and no clock patch. [T1](T1-reproduction.md) records the same-stack transition across a single effective date.

| Scope | Verified result |
|---|---|
| R1 | Public L3 line stops had all nine original occurrences the day before. On the effective date the response had ten ordered occurrences, including two distinct positions for the newly coded `T2NEW035` stop with its updated name. |
| R2 | A second pending save removed Loja do Cidadão and one of three occurrences of the new stop. The effective public route and dated schedules used only the final version. Before effectiveness, Loja do Cidadão belonged to L2 and L3 and the new stop had no line membership. On the effective date Loja do Cidadão belonged only to L2, while the repeated new stop showed one L3 membership. Core rejected deactivation of the shared stop because L2 still serves it. |
| R3 | Both L3 directions used the final sequence with distinct occurrence IDs and the expected scheduled times at every stop. On L2 outbound the segment ending at Aeminium changed from two to five minutes. Its offset moved from 8 to 11 minutes, with every earlier offset fixed and every later offset three minutes greater. Inbound, Aeminium stayed at 69 minutes and the three-minute shift started at the following stop. |
| R4 | Dated trip lists and the selected published L2/L3 schedules in both directions were byte-for-byte identical after the edit and window refresh. This covers trip IDs, stop occurrence IDs and sequences, scheduled and estimated times, and the active L2 outbound cancellation. Its public disruption history was also unchanged. New trips were absent before the refresh and available afterwards. |

The focused output records the observed dates, trip IDs and cancellation IDs. Browser rendering and notification content are outside T2.

- `go test -count=1 -v ./internal/api -run '^TestStaffRoutePropagation$'` ([focused output](t2-core-focused.log))
- `go test -count=1 ./...` ([Core suite output](t2-core-suite.log))

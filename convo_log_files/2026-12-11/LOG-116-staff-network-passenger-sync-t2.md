# LOG-116 — Staff network passenger sync, T2

- **UTC:** 2026-12-11T17:09:10Z
- **Member:** JLDuni
- **Tool:** ChatGPT Work / Codex
- **Scope:** Spec 035, T2. Verify public route reads and dated trips for R1–R4. Preserve published trips and stop after T2.

Public route responses and dated trips matched R1–R4 for Core. L3 switched versions at the Lisbon date boundary and preserved shared-stop membership on L2. Both trip directions used the final occurrence order and timings. L2 outbound shifted by three minutes from Aeminium, and inbound shifted after it. Published schedules and the active cancellation were unchanged. Focused and full Core tests passed. No production changes. T2 complete and status implementation:in-progress.

The initial full Go run could not bind a loopback socket in the sandbox. The same full suite passed with loopback access.

[Exact prompt and outcome](../../.ai/sdd/specs/035-staff-network-passenger-sync/prompt-log.md) · [Test evidence](../../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T2-core-propagation.md)

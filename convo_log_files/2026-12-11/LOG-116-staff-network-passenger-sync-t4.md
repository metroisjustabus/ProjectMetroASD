# LOG-116 — Staff network passenger sync, T4

- **UTC:** 2026-12-11T17:26:44Z
- **Member:** JLDuni
- **Tool:** ChatGPT Work / Codex
- **Scope:** Spec 035, T4. Identify the cancelled line in the passenger notice and preserve compatibility and deduplication.

Core includes the authoritative line code on new TripCancelled events. A fresh local stack delivered distinct L2 and L3 notices for the same 08:00 departure and kept the date and reason. Broker replay produced no duplicate notices. Legacy payloads remained consumable and a labeled fixture without a reason passed. Notification formats without a Core lookup. Contract validation and relevant Go tests passed. T4 complete and status implementation:in-progress.

[Exact prompt and outcome](../../.ai/sdd/specs/035-staff-network-passenger-sync/prompt-log.md) · [Broker, passenger and test evidence](../../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T4-cancellation-line.md)

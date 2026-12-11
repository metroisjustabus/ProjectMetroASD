## 2026-12-11T17:04:08Z — T1 reproduction (LOG-113)

### Exact prompt

```text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/idea.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/.status)Execute only T1 in .ai/sdd/specs/035-staff-network-passenger-sync/tasks.md. Follow the shared logging instructions. On the local stack, use separate Staff and passenger sessions. Reproduce stop removal, adding a stop with a new code, the Aeminium 2→5 minute edit and the cancellation notice. Record the saved response, effective date, public API response, trip ID/date/direction and rendered result. Compare an already-published trip with an eligible newly generated trip. Identify the first point where data diverges for each symptom. Record any behaviour that already satisfies spec 020. Stop before T2. Do not commit or push write commit message in chat.
```

### Outcome

T1 verified in fresh local Compose using separate Staff and passenger sessions. Controlled service date 2026-12-19 exposed expected published-trip preservation and effective route generation. Shared stop removal propagated correctly. The new stop reached the API, line diagram and dated trip but lacked a network schematic marker and connection. L2 outbound offsets increased by three minutes from Aeminium, with the reverse change appearing after Aeminium inbound. The delivered cancellation gave date, departure and reason without a line label. Focused Core regression passed. Isolated resources removed. T1 complete and status implementation:in-progress.

[Evidence](../../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T1-reproduction.md)

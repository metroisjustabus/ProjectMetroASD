## 2026-12-11T17:04:08Z — T1 reproduction (LOG-115)

### Exact prompt

```text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/idea.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/.status)Execute only T1 in .ai/sdd/specs/035-staff-network-passenger-sync/tasks.md. Follow the shared logging instructions. On the local stack, use separate Staff and passenger sessions. Reproduce stop removal, adding a stop with a new code, the Aeminium 2→5 minute edit and the cancellation notice. Record the saved response, effective date, public API response, trip ID/date/direction and rendered result. Compare an already-published trip with an eligible newly generated trip. Identify the first point where data diverges for each symptom. Record any behaviour that already satisfies spec 020. Stop before T2. Do not commit or push write commit message in chat.
```

### Outcome

T1 verified in fresh local Compose using separate Staff and passenger sessions. Controlled service date 2026-12-19 exposed expected published-trip preservation and effective route generation. Shared stop removal propagated correctly. The new stop reached the API, line diagram and dated trip but lacked a network schematic marker and connection. L2 outbound offsets increased by three minutes from Aeminium, with the reverse change appearing after Aeminium inbound. The delivered cancellation gave date, departure and reason without a line label. Focused Core regression passed. Isolated resources removed. T1 complete and status implementation:in-progress.

[Evidence](evidence/T1-reproduction.md)

## 2026-12-11T17:09:10Z — T2 Core regression (LOG-116)

### Exact prompt

```text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/requirements.md)[@saved-map.png](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/saved-map.png)[@core-test.log](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/core-test.log)[@before-line.png](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/before-line.png)[@scenario.py](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/scenario.py)[@cleanup.log](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/cleanup.log)[@t1-api.jsonl](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/t1-api.jsonl)[@effective-L2-tracking.png](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/effective-L2-tracking.png)[@cancel-notice.png](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/cancel-notice.png)[@t1-browser.jsonl](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/t1-browser.jsonl)[@before-L2-tracking.png](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/before-L2-tracking.png)[@before-map.png](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/before-map.png)[@service-clock.patch](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/service-clock.patch)[@T1-reproduction.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T1-reproduction.md)[@browser.mjs](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/browser.mjs)[@effective-map.png](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/effective-map.png)[@effective-line.png](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/evidence/effective-line.png)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/.status)Execute only T2 in the Staff network passenger-sync spec. Use the T1 findings to verify and fix the public route reads and dated-trip generation for R1–R4. Test before and on the effective date, adding and removing stop occurrences, both directions, and the Aeminium +3-minute downstream change. Verify an existing published trip retains its ID, stop sequence, scheduled times and disruption state. If Core already returns the correct data, record that evidence and leave it intact. Run the relevant Go tests, update the logs and checklist, then stop. Do not commit or push.
```

### Outcome

Public route responses and dated trips matched R1–R4 for Core. L3 switched versions at the Lisbon date boundary and preserved shared-stop membership on L2. Both trip directions used the final occurrence order and timings. L2 outbound shifted by three minutes from Aeminium, and inbound shifted after it. Published schedules and the active cancellation were unchanged. Focused and full Core tests passed. No production changes. T2 complete and status implementation:in-progress.

[Evidence](evidence/T2-core-propagation.md)

## 2026-12-11T17:19:43Z — T3 passenger maps and Staff feedback (LOG-117)

### Exact prompt

```text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/requirements.md)Execute only T3. Make the network map and the line detail/map independently reflect the effective public route after a fresh read. Cover a newly created stop with no predefined schematic position, removal from one of two lines serving a shared stop, and an edited stop label. Verify actual markers, labels and connecting segments as well as the accessible list. Preserve the existing schematic for known stops. Make the effective date clear after a Staff save. Run focused WebApp tests and lint, collect visual evidence and stop. Do not commit or push but write commit message.
```

### Outcome

Both passenger views and their accessible lists reflected the effective route after fresh reads. Mondego Gate gained a marker, label and route connections. L3 visibly bypassed Loja do Cidadão while L2 retained it. Casa do Sal Norte appeared in both views, and Staff saw the date returned by the saved route. The isolated Chromium walkthrough passed, as did 13 focused tests and WebApp lint. T3 complete and status implementation:in-progress.

[Evidence](evidence/T3-passenger-maps.md)

## 2026-12-11T17:26:44Z — T4 cancellation notifications (LOG-118)

### Exact prompt

```text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/requirements.md)Execute only T4. Trace a cancellation from its real producer to the passenger-visible notification. Add the actual human-readable line code or name to the message, preserving the departure time, date and optional reason. Test two different lines cancelled at the same time and confirm the messages distinguish them. Keep older event payloads consumable, preserve deduplication and avoid introducing a mandatory live lookup to Core. If a contract change is needed, follow the repository's compatibility rules. Run the relevant tests, record evidence and stop. Do not commit or push but write commit message.
```

### Outcome

Core includes the authoritative line code on new TripCancelled events. A fresh local stack delivered distinct L2 and L3 notices for the same 08:00 departure and kept the date and reason. Broker replay produced no duplicate notices. Legacy payloads remained consumable and a labeled fixture without a reason passed. Notification formats without a Core lookup. Contract validation and relevant Go tests passed. T4 complete and status implementation:in-progress.

[Evidence](evidence/T4-cancellation-line.md)

## 2026-12-11T19:12:28Z — T5 integrated verification (LOG-119)

### Exact prompt

```text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/035-staff-network-passenger-sync/requirements.md)Execute only T5. On an isolated local stack, use one Staff session and one passenger session. Save a route edit, record its effective date, and verify the resulting network map, line map and newly generated trip timeline. Compare against a previously published trip. Trigger a cancellation and capture the message received by the subscribed passenger. Run the relevant Go tests and the WebApp lint, tests and build. Put sanitized before/after evidence under the spec's evidence/ directory and link each requirement to an observed result. Mark implementation:done only when R1–R6 are verified. Report remaining limitations and a suggested commit message. Do not commit or push.
```

### Outcome

The isolated Staff and passenger walkthrough confirmed the effective network, stop membership, generated timings, preservation of published trips and delivery of distinct cancellation notices. The passenger tracking timeline omitted the service date, so R4 remains open and the T5 checklist and implementation:in-progress status remain pending. The Core, Notification and Ticketing suites and WebApp lint, 187 tests and build passed.

[Evidence](evidence/T5-integrated-verification.md)

## 2026-12-11T20:30:00Z — T5 R4 follow-up and integration (LOG-120)

### Exact prompt

```text
podes ir ao branch fix/stops-not-updating-maps-tracking e acabar a T5 mete agora para develop, esse branch da fix aquele bug que eu mandei dos stops nao atualizarem no mapa, nas linhas e no live tracking de viagem quando sao removidos ou a hora de chegada muda e assim. mas isto agora para a develop
```

### Outcome

The trip tracking page now shows the trip's service date, and a stop after midnight carries its own
day. Merged `develop` into the branch and renumbered this spec's AI logs to LOG-115–LOG-119, because
LOG-113 and LOG-114 were already used there. Go tests, WebApp lint, 188 tests and build passed, and the
date was checked in Chromium on the local stack. R1–R6 pass; status `implementation:done`. Final review
is left to a human.

[Evidence](evidence/T5-integrated-verification.md#r4-follow-up-2026-12-11)


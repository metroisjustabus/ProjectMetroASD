# Prompt Log — 003-m3-live-tracking-ui (FR5 & FR16)

Agent Rule: Always log every prompt executed for feature `003-m3-live-tracking-ui` (`FR5`, `FR16`) inside `.ai/003-m3-live-tracking-ui/prompt-log.md` before completing each task.

## Entry Template

```markdown
### [YYYY-MM-DD HH:MM UTC] — Task T#
- **Prompt:** "<exact or verbatim user prompt>"
- **Summary of Action:** <brief description of what was implemented>
- **Files Modified:** `<file1>`, `<file2>`
```

---

### [2026-12-03 20:06 UTC] — Task T1
- **Prompt:** "Execute only task 1 from tasks.md" (clarified with: "1. .status should indeed follow what is in agagents.md and 2. The path is .ai/003-m3-live-tracking-ui/prompt-log.md")
- **Summary of Action:** Initialized `.ai/003-m3-live-tracking-ui/prompt-log.md` with header, agent logging rule, entry template, and T1 prompt entry; checked off T1 in `tasks.md`; aligned `.status` to the `AGENTS.md` single-line SDD state (`implementation:in-progress`); added `LOG-020` to `docs/AI_LOGS.md`.
- **Files Modified:** `.ai/003-m3-live-tracking-ui/prompt-log.md`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `.ai/sdd/specs/003-m3-live-tracking-ui/.status`, `docs/AI_LOGS.md`

### [2026-12-03 20:22 UTC] — Task T2
- **Prompt:** "Proceed under implementation:in-progress. Execute Task T2 from tasks.md following design.md and AGENTS.md. Run the relevant tests/linters after implementing, update tasks.md, and log this prompt in .ai/003-m3-live-tracking-ui/prompt-log.md."
- **Summary of Action:** Implemented configurable capacity status calculation (`LOW`, `MEDIUM`, `FULL`, `UNAVAILABLE`) with `OCCUPANCY_MEDIUM_THRESHOLD` (default `50`) and `OCCUPANCY_FULL_THRESHOLD` (default `90`), validation, and zero-capacity guard in `services/ticketing/internal/domain/occupancy.go`; added boundary and environment configuration unit tests in `services/ticketing/internal/domain/occupancy_test.go`; verified `gofmt`, `go vet ./...`, and `go test -v ./...` pass; checked off T2 in `tasks.md` and recorded `LOG-021` in `docs/AI_LOGS.md`.
- **Files Modified:** `services/ticketing/internal/domain/occupancy.go`, `services/ticketing/internal/domain/occupancy_test.go`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`, `docs/AI_LOGS.md`

### [2026-12-03 20:42 UTC] — Task T3
- **Prompt:** "Proceed under implementation:in-progress. Execute only Task T3 from .ai/sdd/specs/003-m3-live-tracking-ui/tasks.md following design.md and AGENTS.md. Run the relevant tests and linters after implementing, check off T3 in tasks.md, update docs/AI_LOGS.md, and append the T3 entry at the very end of .ai/003-m3-live-tracking-ui/prompt-log.md without altering previous entries. Do not commit."
- **Summary of Action:** Added `github.com/gin-gonic/gin v1.10.0` to `services/ticketing/go.mod`, created `OccupancyReader` and `MemoryOccupancyStore` in `services/ticketing/internal/store/occupancy.go`, implemented `GET /api/occupancy/:tripInstanceId` and `GET /health` in `services/ticketing/internal/api/occupancy.go` and `router.go` returning `currentOccupancy`, `maxCapacity`, `occupancyPercentage`, and `capacityStatus` (`404` when missing), wired `services/ticketing/main.go` with `slog` structured logging and env-configured thresholds, added store and HTTP handler tests, verified `gofmt`, `go vet ./...`, and `go test -v -race ./...`, checked off T3 in `tasks.md`, and logged `LOG-022` in `docs/AI_LOGS.md`.
- **Files Modified:** `services/ticketing/go.mod`, `services/ticketing/go.sum`, `services/ticketing/main.go`, `services/ticketing/internal/store/occupancy.go`, `services/ticketing/internal/store/occupancy_test.go`, `services/ticketing/internal/api/occupancy.go`, `services/ticketing/internal/api/router.go`, `services/ticketing/internal/api/occupancy_test.go`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `docs/AI_LOGS.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`

### [2026-12-05 22:07 UTC] — Task T4
- **Prompt:** "Proceed under implementation:in-progress. Execute only Task T4 from .ai/sdd/specs/003-m3-live-tracking-ui/tasks.md following design.md and AGENTS.md. Run the relevant tests and linters after implementing, check off T4 in tasks.md, update docs/AI_LOGS.md, and append the T4 entry at the very end of .ai/003-m3-live-tracking-ui/prompt-log.md without altering previous entries. Do not commit."
- **Summary of Action:** Implemented trip disruption projection logic (`ON_TIME`, `DELAYED`, `CANCELLED`, `DIVERTED`, UTC normalization, delay offset and per-stop override, cancellation marking, diversion `NOT_SERVED` / `DIVERTED_FROM_LINE` / `divertedToLine`, scope matching, `RESOLVED` filtering, and precedence) in `services/core/internal/domain/trip_projection.go`, wrote unit tests for all 4 trip states and precedence in `services/core/internal/domain/trip_projection_test.go`, verified `gofmt`, `go vet ./...`, and `go test -v -race ./...` in `services/core`, checked off T4 in `tasks.md`, and added `LOG-023` to `docs/AI_LOGS.md`.
- **Files Modified:** `services/core/internal/domain/trip_projection.go`, `services/core/internal/domain/trip_projection_test.go`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `docs/AI_LOGS.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`

### [2026-12-05 22:16 UTC] — Task T5
- **Prompt:** "Proceed under implementation:in-progress. Execute only Task T5 from .ai/sdd/specs/003-m3-live-tracking-ui/tasks.md following design.md and AGENTS.md. Run the relevant tests and linters after implementing, check off T5 in tasks.md, update docs/AI_LOGS.md, and append the T5 entry at the very end of .ai/003-m3-live-tracking-ui/prompt-log.md without altering previous entries. Do not commit."
- **Summary of Action:** Implemented `TripReader` and `MemoryTripStore` in `services/core/internal/store/trip.go` with unit tests in `trip_test.go`, exposed `GET /api/trips/:tripInstanceId` and `GET /health` in `services/core/internal/api/trips.go` and `router.go` returning the projected UTC stop timeline matching `design.md` (`404` when missing, `400` when blank, `500` on unexpected store error), wired `services/core/main.go` preserving `/api/hello` and `TST-05` static/fallback routes, added endpoint contract tests in `services/core/internal/api/trips_test.go`, verified `gofmt`, `go vet ./...`, and `go test -v -race ./...` in `services/core`, checked off T5 in `tasks.md`, and logged `LOG-024` in `docs/AI_LOGS.md`.
- **Files Modified:** `services/core/internal/store/trip.go`, `services/core/internal/store/trip_test.go`, `services/core/internal/api/trips.go`, `services/core/internal/api/router.go`, `services/core/internal/api/trips_test.go`, `services/core/main.go`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `docs/AI_LOGS.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`

### [2026-12-05 22:25 UTC] — Task T6
- **Prompt:** "Proceed under implementation:in-progress. Execute only Task T6 from .ai/sdd/specs/003-m3-live-tracking-ui/tasks.md following design.md and AGENTS.md. Run the relevant tests and linters after implementing, check off T6 in tasks.md, update docs/AI_LOGS.md, and append the T6 entry at the very end of .ai/003-m3-live-tracking-ui/prompt-log.md without altering previous entries. Do not commit."
- **Summary of Action:** Implemented `fetchTripById` (`web/src/api/core.js`), timeout-bounded and failure-isolated `fetchTripOccupancy` (`web/src/api/ticketing.js`), UTC-to-`Europe/Lisbon` time formatting (`web/src/utils/time.js`), isolated 5-second polling hook `useTripTracking` (`web/src/hooks/useTripTracking.js`), `CapacityBadge` (`web/src/components/CapacityBadge.jsx`), and `TripTrackingPage` (`web/src/pages/passenger/TripTrackingPage.jsx`) wired in `web/src/App.jsx` and `web/src/pages/passenger/index.js`; configured Vitest + React Testing Library (`web/package.json`, `web/package-lock.json`, `web/vitest.config.js`, `web/src/test/setup.js`) and added 15 unit/UI tests covering `Europe/Lisbon` DST formatting, capacity badges, delayed/cancelled/diverted trip states, 5-second polling, and graceful degradation to `Capacity: Unavailable` on HTTP 503, network errors, and 2-second timeouts; verified `npm run lint`, `npm test`, and `npm run build` in `web/` pass, checked off T6 in `tasks.md`, and logged `LOG-025` in `docs/AI_LOGS.md`.
- **Files Modified:** `web/package.json`, `web/package-lock.json`, `web/vitest.config.js`, `web/src/test/setup.js`, `web/src/utils/time.js`, `web/src/utils/time.test.js`, `web/src/api/core.js`, `web/src/api/ticketing.js`, `web/src/hooks/useTripTracking.js`, `web/src/components/CapacityBadge.jsx`, `web/src/components/CapacityBadge.test.jsx`, `web/src/pages/passenger/TripTrackingPage.jsx`, `web/src/pages/passenger/TripTrackingPage.test.jsx`, `web/src/pages/passenger/index.js`, `web/src/App.jsx`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `docs/AI_LOGS.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`

### [2026-12-05 22:29 UTC] — Task T7
- **Prompt:** "Proceed under implementation:in-progress. Execute only the final task (Task T7) from .ai/sdd/specs/003-m3-live-tracking-ui/tasks.md following design.md and AGENTS.md. Run all relevant tests and linters across the affected services/UI, check off T7 in tasks.md, update .ai/sdd/specs/003-m3-live-tracking-ui/.status to the appropriate completed/review state defined in AGENTS.md, update docs/AI_LOGS.md, and append the T7 entry at the very end of .ai/003-m3-live-tracking-ui/prompt-log.md without altering previous entries. Do not commit."
- **Summary of Action:** Executed full uncached verification across affected services and UI (`gofmt -l .`, `go vet ./...`, `go test -count=1 -race ./...`, and `go build ./...` in `services/core` and `services/ticketing`; `npm run lint`, `npm test`, and `npm run build` in `web/`), confirmed `.ai/003-m3-live-tracking-ui/prompt-log.md` contains T1–T7, checked off T7 in `tasks.md`, updated `.ai/sdd/specs/003-m3-live-tracking-ui/.status` to `implementation:done`, and logged `LOG-026` in `docs/AI_LOGS.md`.
- **Files Modified:** `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `.ai/sdd/specs/003-m3-live-tracking-ui/.status`, `docs/AI_LOGS.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`

### [2026-12-07 17:00 UTC] — Task T8
- **Prompt:** "do task 8 from tasks.md and test like you have been testing"
- **Summary of Action:** Transitioned `.status` to `implementation:in-progress`, loaded `Parkinsans` font in `web/index.html`, applied the approved `design/README.md` / `design/index.html` visual tokens (`#FAC85A` yellow, `#191428` navy, `#F7F6F2` bg, `#FFFFFF` surface, `#625D72` muted, `#E6E3EC` rule, `#137A43`/`#9A5700`/`#B3261E` state tokens, and `--L1`–`--L4` restricted to line badges) across `web/src/App.css`, `web/src/App.jsx`, `web/src/components/CapacityBadge.jsx`, and `web/src/pages/passenger/TripTrackingPage.jsx` while preserving all existing shell routes/tabs and Vitest assertions; added design-system & tracking navigation assertions in `web/src/components/CapacityBadge.test.jsx` and `web/src/App.test.jsx`; verified `npm run lint`, `npm test`, `npm run build` in `web/` and `gofmt`/`go vet`/`go test -race` in `services/core` and `services/ticketing` pass; checked off T8 in `tasks.md`, set `.status` back to `implementation:done`, and recorded `LOG-035` in `docs/AI_LOGS.md`.
- **Files Modified:** `web/index.html`, `web/src/App.css`, `web/src/App.jsx`, `web/src/App.test.jsx`, `web/src/components/CapacityBadge.jsx`, `web/src/components/CapacityBadge.test.jsx`, `web/src/pages/passenger/TripTrackingPage.jsx`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `.ai/sdd/specs/003-m3-live-tracking-ui/.status`, `.ai/sdd/specs/003-m3-live-tracking-ui/prompt-log.md`, `docs/AI_LOGS.md`

### [2026-12-08 16:13 UTC] — PR #63 review (FR5, FR16)

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/003-m3-live-tracking-ui/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/003-m3-live-tracking-ui/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/003-m3-live-tracking-ui/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/003-m3-live-tracking-ui/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/003-m3-live-tracking-ui/plan.md)[@implementation_summary_003_m3_live_tracking_ui.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/003-m3-live-tracking-ui/implementation_summary_003_m3_live_tracking_ui.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/003-m3-live-tracking-ui/.status)Fix the review findings on PR #63 for FR5 and FR16. Work on feature/create-live-tracking-UI. Read AGENTS.md, the live-tracking spec, the spec 005 occupancy implementation, the OpenAPI contracts and the project seed definitions before editing.

1. Make trip tracking work against a running Core. Trace how main.go constructs the trip store and how GET /api/trips/{trip_instance_id} reads it. Wire the endpoint to the project’s existing trip data source. If Core still uses memory, initialise it from the approved seed data so a known dated trip is available after normal startup. Use its actual UUID, line and stops. Replace the invalid L12 placeholder in the WebApp with a valid example from that data. Keep 404 for an unknown trip UUID. If the seed lacks data required for a real timeline, identify the exact gap instead of inventing records or declaring FR5 complete.

2. Align the API contracts, implementations and consumers. Inspect contracts/openapi/core.yaml and ticketing.yaml alongside the handlers and WebApp clients. Use one canonical snake_case wire format consistent with the existing APIs. Preserve existing documented fields such as the Core trip’s `id` where applicable. Remove duplicate wire fields such as `currentOccupancy` and `capacityStatus` after updating every affected consumer. Check both the single-trip and batch occupancy endpoints. React may use camelCase internally.

3. Reuse the occupancy calculation from spec 005. Trace both calculation paths and consolidate them so the response has one authoritative status. Preserve the approved LOW, MEDIUM and FULL semantics. Handle an unavailable occupancy request in the WebApp with “Capacity: Unavailable”. Check the existing contract for zero capacity and missing observations before changing either case. Preserve the documented behaviour of each endpoint.

4. Verify the fix through the normal entry points. Start Core through its normal startup path and show the actual requests and responses for a seeded UUID (200 with its stop timeline) and an unknown UUID (404). Open the tracking page for the seeded trip against the running Core and confirm the stops render. Then make Ticketing unavailable and confirm the timeline remains visible. Add a regression test that exercises real startup or seed wiring so injecting a populated test store cannot hide this bug again. Verify both occupancy response shapes and run the affected Go tests, WebApp tests, lint, build and any existing contract checks.

5. Update the live-tracking spec and project logs according to AGENTS.md. Append this exact prompt and its outcome to the feature’s prompt-log.md. Report each review finding, the fix, the verification result and any remaining limitation. Include a short reply I can paste into PR #63 with the verified trip UUID and test results. Do not commit, push or post the reply.
~~~~

**Outcome:** Fixed startup seed wiring and the WebApp example, made the Core and both Ticketing responses canonical, and removed the duplicate occupancy calculation. Verified the seeded 200, unknown 404, both occupancy endpoints, and Chromium with Ticketing running and stopped. Core and Ticketing race tests and vet, 40 WebApp tests, lint, build and YAML checks passed. Recorded the PR #56 integration limitation and LOG-036. No commit, push or PR reply was posted.

**Files modified:** Live-tracking spec records, `docs/AI_LOGS.md`, Core startup/store/API and tests, Ticketing occupancy domain/store/API and tests, the Core and Ticketing OpenAPI files, and WebApp clients and tracking fixtures.

### [2026-12-08 16:33 UTC] — Merge de develop (FR5, FR16)

**Prompt**

~~~~text
[@AI_LOGS.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/docs/AI_LOGS.md)Resolve the current merge conflicts on feature/create-live-tracking-UI. Inspect each conflict and preserve the intended behavior from both branches. If develop now includes the SQLite trip-detail route, integrate the tracking timeline into that handler so GET /api/trips/{id} is registered once. Preserve the canonical snake_case contracts, spec 005 occupancy calculation, and existing routes from develop.

Run the affected Go tests and the WebApp tests, lint and build. Verify that a known trip returns 200 with its timeline and an unknown UUID returns 404. Stage the resolved files and report the checks and any remaining conflicts. Leave the merge commit and push to me.
~~~~

**Outcome:** Resolved both AI log conflict hunks, retaining develop's published IDs and moving the four colliding tracking entries from LOG-033–036 to LOG-038–041. The merge target `388cea1` has no SQLite trip-detail route. Confirmed one route in normal Core startup, a 200 with nine L3 stops for `4ea49409-ffbb-5ba8-a1e5-8473809e35ee`, and 404 for an unknown UUID. Go race tests for all three services, 40 WebApp tests, lint and build passed. LOG-042 records the resolution. Merge commit and push left to the requester.

### [2026-12-08 21:29 UTC] — Consulta de partida (FR5, FR16)

- **Pedido** — Retomar o Live Tracking e permitir que um passageiro encontre uma viagem pela linha, data e partida.
- **Resultado** — O seletor usa as listas do Core, distingue sentidos e mantém os filtros ao voltar. O detalhe preserva o URL partilhável e mostra os estados sem os códigos internos.
- **Verificação** — Lint, build e 78 testes da WebApp. Chromium com Core e Ticketing locais validou seleção sem sessão, cancelamento e retoma, desvio, indisponibilidade da ocupação e leitura a 390 px.
- **Ficheiros** — `web/src/App.jsx`, `web/src/App.css`, `web/src/App.test.jsx`, `web/src/api/network.js`, `web/src/pages/passenger/TripFinder.jsx`, `web/src/pages/passenger/TripTrackingPage.jsx`, `web/src/pages/passenger/TripTrackingPage.test.jsx` e registos.

### [2026-12-08] — Pesquisa por origem e destino (FR5)

- **Pedido** — Escolher uma paragem de origem, um destino e a data sem precisar de conhecer a linha.
- **Resultado** — O horário da paragem aceita o destino e devolve partidas da mesma viagem que o serve depois da origem. A pesquisa mantém a data pedida e mostra a hora planeada na origem. O detalhe corresponde à viagem devolvida pelo Core.
- **Verificação** — A API foi testada para destinos anteriores, datas de serviço distintas e paragens inexistentes. O ensaio Chromium mostrou Casa do Sal → Açude às 08:02 e confirmou um resultado vazio no sentido inverso na demonstração.
- **Ficheiros** — Cliente e interface de consulta, contrato OpenAPI, consulta de horários no Core e testes de integração.

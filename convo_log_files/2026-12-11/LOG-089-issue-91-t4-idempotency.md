# LOG-089 — Issue #91, T4 purchase and validation idempotency

## 2026-12-11T01:35:09Z — T4 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T4 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Test purchase and validation separately. For each, send a valid request, replay it with the same Idempotency-Key and payload, then reuse the key with a different valid payload. Verify the replay returns the original result, the changed payload returns HTTP 409, and exactly one business effect persists. Record before-and-after evidence and stop after T4.
~~~~

**Outcome:** Purchase and validation independently returned 201, 200 with the original result, then 409 with `idempotency_conflict`. Fresh reads after every request confirmed one purchased ticket, one accepted validation, one journey consumed, and one occupancy increment on the original trip. T4 is complete. T5 did not start.

**Evidence:** `convo_log_files/2026-12-11/LOG-089-issue-91-t4-idempotency.md`

## Execution

Revision `ff215a7`, branch `test/failure-validation-recovery-idempotency`, service date 2026-12-11 Europe/Lisbon. The retained project `metro-91-t1-updated` was healthy. The runtime sources in `web`, `services` and `deploy` match build revision `a064267`. The driver used Core HTTPS for Staff login and two fresh passenger signups. It signed short-lived JWTs for those local identities and exercised Ticketing directly over its local port. No service responses were mocked.

```bash
run=$(cat /tmp/metro-91-updated-active)
docker compose --env-file "$run/local.env" -p metro-91-t1-updated -f deploy/docker-compose.local.yml ps --format '{{.Service}} {{.State}} {{.Health}}'
PYTHONDONTWRITEBYTECODE=1 python3 /tmp/metro-91-t4.py "$run/local.env" | tee "$run/t4-checks.jsonl"
```

[Driver](LOG-089-t4-driver.py) and [full request bodies, response bodies and state snapshots](LOG-089-ticketing-responses.jsonl). To reproduce from the repository root, substitute the checked-in evidence driver path for `/tmp/metro-91-t4.py` and supply the isolated project's local env file. The driver uses fresh users and idempotency keys and compares trip occupancy against its observed starting value. Credentials and JWTs are excluded from evidence.

## Purchase — `POST /api/tickets`

The first body used valid type T1 and the changed body used valid type T2. GET `/api/tickets/me` was performed before and after each request.

| Step | HTTP | Persisted wallet |
|---|---:|---|
| Before | — | 0 tickets |
| First, T1 | 201 | One T1 ticket, `20bbd588-3f15-4439-b9bf-b31e782e9805` |
| Same key and T1 body | 200 | Same single ticket and response body |
| Same key, changed body to T2 | 409 | `idempotency_conflict`; same single T1 ticket |

All purchase result fields matched in the observed run, including `remaining_seconds`. This field is time-derived, so the driver compares the persisted business fields independently of the countdown.

## Validation — `POST /api/validations`

A separate passenger and purchase key created the finite T2 fixture `4f2818c4-fe8f-4e21-af3c-31e9932e66ad`. For validation, trip A `087d7e5a-1df7-5265-ac0a-ddf02d44b493` and alternate trip B `e6a42adf-ff34-5bc1-87ab-d6e41c4e4f26` were both confirmed with live Core GET requests. The driver read Ticketing's wallet, Staff history by ticket, and occupancy for both trips after each request.

| Step | HTTP | Validation history | Journeys left | Trip A | Trip B |
|---|---:|---|---:|---:|---:|
| Before | — | Empty | 10 | 0/80 | 0/80 |
| First, trip A | 201 | One ACCEPTED, `f46f872a-88cb-42b2-aad4-7b4089752bf9` | 9 | 1/80 | 0/80 |
| Same key and trip A body | 200 | Same row and identical response body | 9 | 1/80 | 0/80 |
| Same key, changed body to trip B | 409 | `idempotency_conflict`; same one ACCEPTED row | 9 | 1/80 | 0/80 |

The successful validation also reduced free places from 80 to 79 on trip A. The replay and conflict left both full occupancy objects, including timestamps, unchanged. Wallet, history and occupancy were checked through the services' normal persisted read endpoints. No notification replay or outage was attempted. The isolated local stack remains running with the test fixtures retained.
